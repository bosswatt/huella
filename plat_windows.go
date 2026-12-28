//go:build windows

// The Windows side: user32.dll and gdi32.dll called directly. No CGo, nothing to install.
// Built for amd64 (a POINT passed by value is packed into one 64-bit argument below).
package main

import (
	"encoding/binary"
	"log"
	"net/http"
	"os/exec"
	"runtime"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	ntdll    = syscall.NewLazyDLL("ntdll.dll")

	pSendInput             = user32.NewProc("SendInput")
	pGetCursorPos          = user32.NewProc("GetCursorPos")
	pGetSystemMetrics      = user32.NewProc("GetSystemMetrics")
	pGetAsyncKeyState      = user32.NewProc("GetAsyncKeyState")
	pGetDC                 = user32.NewProc("GetDC")
	pReleaseDC             = user32.NewProc("ReleaseDC")
	pWindowFromPoint       = user32.NewProc("WindowFromPoint")
	pGetAncestor           = user32.NewProc("GetAncestor")
	pGetWindowRect         = user32.NewProc("GetWindowRect")
	pGetWindowTextW        = user32.NewProc("GetWindowTextW")
	pGetFgWindow           = user32.NewProc("GetForegroundWindow")
	pMapVirtualKeyW        = user32.NewProc("MapVirtualKeyW")
	pRegisterHotKey        = user32.NewProc("RegisterHotKey")
	pUnregisterHotKey      = user32.NewProc("UnregisterHotKey")
	pPeekMessageW          = user32.NewProc("PeekMessageW")
	pTranslateMessage      = user32.NewProc("TranslateMessage")
	pDispatchMessageW      = user32.NewProc("DispatchMessageW")
	pDefWindowProcW        = user32.NewProc("DefWindowProcW")
	pRegisterClassExW      = user32.NewProc("RegisterClassExW")
	pLoadCursorW           = user32.NewProc("LoadCursorW")
	pCreateWindowExW       = user32.NewProc("CreateWindowExW")
	pIsWindow              = user32.NewProc("IsWindow")
	pSetWindowPos          = user32.NewProc("SetWindowPos")
	pShowWindow            = user32.NewProc("ShowWindow")
	pSetFgWindow           = user32.NewProc("SetForegroundWindow")
	pSetDisplayAffinity    = user32.NewProc("SetWindowDisplayAffinity")
	pGetDpiForSystem       = user32.NewProc("GetDpiForSystem")
	pInvalidateRect        = user32.NewProc("InvalidateRect")
	pFillRect              = user32.NewProc("FillRect")
	pDrawTextW             = user32.NewProc("DrawTextW")
	pSetCapture            = user32.NewProc("SetCapture")
	pGetCapture            = user32.NewProc("GetCapture")
	pReleaseCapture        = user32.NewProc("ReleaseCapture")
	pSystemParametersInfoW = user32.NewProc("SystemParametersInfoW")
	pSetDpiContext         = user32.NewProc("SetProcessDpiAwarenessContext")
	pSetDpiAware           = user32.NewProc("SetProcessDPIAware")
	pSetWindowsHookExW     = user32.NewProc("SetWindowsHookExW")
	pUnhookWindowsHookEx   = user32.NewProc("UnhookWindowsHookEx")
	pCallNextHookEx        = user32.NewProc("CallNextHookEx")
	pGetMessageW           = user32.NewProc("GetMessageW")
	pPostThreadMessageW    = user32.NewProc("PostThreadMessageW")
	pSetWindowRgn          = user32.NewProc("SetWindowRgn")
	pDestroyWindow         = user32.NewProc("DestroyWindow")
	pSetLayeredAttributes  = user32.NewProc("SetLayeredWindowAttributes")
	pSetPropW              = user32.NewProc("SetPropW")
	pRemovePropW           = user32.NewProc("RemovePropW")
	pUpdateLayeredWindow   = user32.NewProc("UpdateLayeredWindow")
	pOpenClipboard         = user32.NewProc("OpenClipboard")
	pCloseClipboard        = user32.NewProc("CloseClipboard")
	pGetClipboardData      = user32.NewProc("GetClipboardData")
	pGetDoubleClickTime    = user32.NewProc("GetDoubleClickTime")

	pCreateCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	pCreateCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	pSelectObject           = gdi32.NewProc("SelectObject")
	pBitBlt                 = gdi32.NewProc("BitBlt")
	pGetDIBits              = gdi32.NewProc("GetDIBits")
	pDeleteObject           = gdi32.NewProc("DeleteObject")
	pDeleteDC               = gdi32.NewProc("DeleteDC")
	pCreateFontW            = gdi32.NewProc("CreateFontW")
	pCreateSolidBrush       = gdi32.NewProc("CreateSolidBrush")
	pSetBkMode              = gdi32.NewProc("SetBkMode")
	pSetTextColor           = gdi32.NewProc("SetTextColor")
	pExtCreateRegion        = gdi32.NewProc("ExtCreateRegion")
	pCreateRectRgn          = gdi32.NewProc("CreateRectRgn")
	pCombineRgn             = gdi32.NewProc("CombineRgn")
	pSetDIBitsToDevice      = gdi32.NewProc("SetDIBitsToDevice")
	pCreateDIBSection       = gdi32.NewProc("CreateDIBSection")

	pGetModuleHandleW   = kernel32.NewProc("GetModuleHandleW")
	pGetCurrentThreadId = kernel32.NewProc("GetCurrentThreadId")
	pGlobalLock         = kernel32.NewProc("GlobalLock")
	pGlobalUnlock       = kernel32.NewProc("GlobalUnlock")
	pGlobalSize         = kernel32.NewProc("GlobalSize")

	pRtlGetVersion = ntdll.NewProc("RtlGetVersion")
)

// Before anything else: say this process counts in real pixels. Without it, on a display scaled to 150% or 200%,
// the screen size, the cursor position and the capture would all be in scaled-down pixels that match nothing.
func platInit() {
	if pSetDpiContext.Find() == nil {
		if r, _, _ := pSetDpiContext.Call(^uintptr(3)); r != 0 { // DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 (-4)
			return
		}
	}
	if pSetDpiAware.Find() == nil {
		pSetDpiAware.Call()
	}
}

func metric(i int) int {
	r, _, _ := pGetSystemMetrics.Call(uintptr(i))
	return int(int32(r))
}

// the primary screen, in real pixels
func screenSize() (int, int) { return metric(0), metric(1) }

// dots to the inch of the display: 96 at 100%, 144 at 150%. A Windows that cannot say is taken to be at 100%.
func screenDPI() int {
	if pGetDpiForSystem.Find() == nil {
		if d, _, _ := pGetDpiForSystem.Call(); d >= 96 && d <= 960 {
			return int(d)
		}
	}
	return 96
}

func cursorPos() (int, int) {
	var p [2]int32
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&p)))
	return int(p[0]), int(p[1])
}

// Two things about a key: it is down now; it went down since the last look. The second is how a very short tap is not
// missed, and how a key held until the keyboard repeats it is heard going down again.
func keyPoll(vk int) (down, hit bool) {
	r, _, _ := pGetAsyncKeyState.Call(uintptr(vk))
	return uint16(r)&0x8000 != 0, uint16(r)&0x0001 != 0
}

// the title of the top-level window under a point
func windowTitleAt(x, y int) string {
	pt := uintptr(uint32(int32(x))) | uintptr(uint32(int32(y)))<<32
	h, _, _ := pWindowFromPoint.Call(pt)
	if h == 0 {
		return ""
	}
	if root, _, _ := pGetAncestor.Call(h, 2); root != 0 { // GA_ROOT
		h = root
	}
	return windowText(h)
}

// the window a point of the screen is in, the whole of it: x, y, wide, high - all zero where there is no saying
func windowBox(x, y int) [4]int {
	h, _, _ := pWindowFromPoint.Call(uintptr(uint32(int32(x))) | uintptr(uint32(int32(y)))<<32)
	if h == 0 {
		return [4]int{}
	}
	if root, _, _ := pGetAncestor.Call(h, 2); root != 0 { // GA_ROOT
		h = root
	}
	var r [4]int32
	if ok, _, _ := pGetWindowRect.Call(h, uintptr(unsafe.Pointer(&r))); ok == 0 || r[2] <= r[0] || r[3] <= r[1] {
		return [4]int{}
	}
	return [4]int{int(r[0]), int(r[1]), int(r[2] - r[0]), int(r[3] - r[1])}
}

// the window that is in front, the whole of it: x, y, wide, high - all zero where there is no saying
func frontBox() [4]int {
	h, _, _ := pGetFgWindow.Call()
	var r [4]int32
	if h == 0 {
		return [4]int{}
	}
	if ok, _, _ := pGetWindowRect.Call(h, uintptr(unsafe.Pointer(&r))); ok == 0 || r[2] <= r[0] || r[3] <= r[1] {
		return [4]int{}
	}
	return [4]int{int(r[0]), int(r[1]), int(r[2] - r[0]), int(r[3] - r[1])}
}

// how soon after a press a second press on the same spot is a double click to Windows
func doubleClickTime() time.Duration {
	if ms, _, _ := pGetDoubleClickTime.Call(); ms > 0 && ms < 5000 {
		return time.Duration(ms) * time.Millisecond
	}
	return 500 * time.Millisecond
}

// What print is on the clipboard: "" where there is none, or it cannot be had just now - another program has the
// clipboard open - after a few tries.
func clipText() string {
	for try := 0; try < 6; try++ {
		if ok, _, _ := pOpenClipboard.Call(0); ok == 0 {
			time.Sleep(15 * time.Millisecond)
			continue
		}
		s := ""
		if h, _, _ := pGetClipboardData.Call(13); h != 0 { // CF_UNICODETEXT
			if p, _, _ := pGlobalLock.Call(h); p != 0 {
				size, _, _ := pGlobalSize.Call(h)
				n := int(min(size, 1<<21)) / 2
				u := unsafe.Slice((*uint16)(*(*unsafe.Pointer)(unsafe.Pointer(&p))), n) // the address Windows gave, read as one
				for i, c := range u {
					if c == 0 {
						u = u[:i]
						break
					}
				}
				s = string(utf16.Decode(u))
				pGlobalUnlock.Call(h)
			}
		}
		pCloseClipboard.Call()
		return s
	}
	return ""
}

// One letter, typed: not as the key that makes it on this keyboard - which the program does not know - but as the
// letter itself, which Windows hands to the program in front as if a key had made it.
func injectChar(r rune) {
	if !pressOK() {
		return
	}
	for _, u := range utf16.Encode([]rune{r}) {
		for _, flags := range [2]uint32{0x0004, 0x0004 | 0x0002} { // KEYEVENTF_UNICODE, and with KEYEVENTF_KEYUP
			var b [40]byte
			binary.LittleEndian.PutUint32(b[0:], 1) // INPUT_KEYBOARD
			binary.LittleEndian.PutUint16(b[10:], u)
			binary.LittleEndian.PutUint32(b[12:], flags)
			pSendInput.Call(1, uintptr(unsafe.Pointer(&b[0])), 40)
		}
	}
}

// the title of the window that has the keyboard
func focusTitle() string {
	h, _, _ := pGetFgWindow.Call()
	if h == 0 {
		return ""
	}
	return windowText(h)
}

func windowText(h uintptr) string {
	if h != 0 && h == barFrame.Load() {
		return pageMark + " run" // the bar: its title is known, and asking the window itself would mean waiting on its thread
	}
	if h != 0 && h == overlayFrame.Load() {
		return pageMark + " overlay" // and so is the overlay's
	}
	if h != 0 && (h == haloFrames[0].Load() || h == haloFrames[1].Load() || h == haloFrames[2].Load()) {
		return pageMark + " halo" // and the halo's
	}
	var buf [256]uint16
	n, _, _ := pGetWindowTextW.Call(h, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n > uintptr(len(buf)) {
		n = uintptr(len(buf))
	}
	return syscall.UTF16ToString(buf[:n])
}

/* ---- camera: BitBlt the screen into a bitmap, GetDIBits it out as 32-bit rows, top row first ---- */

var cam struct {
	screen, mem, bmp uintptr
	w, h             int
}

func camFree() {
	if cam.bmp != 0 {
		pDeleteObject.Call(cam.bmp)
	}
	if cam.mem != 0 {
		pDeleteDC.Call(cam.mem)
	}
	if cam.screen != 0 {
		pReleaseDC.Call(0, cam.screen)
	}
	cam.screen, cam.mem, cam.bmp, cam.w, cam.h = 0, 0, 0, 0, 0
}

// Called from the camera's own thread only. buf is w*h*4 bytes and comes back as BGRA.
func captureInto(buf []byte, w, h int) bool {
	if cam.mem == 0 || cam.w != w || cam.h != h {
		camFree()
		cam.screen, _, _ = pGetDC.Call(0)
		if cam.screen == 0 {
			return false
		}
		cam.mem, _, _ = pCreateCompatibleDC.Call(cam.screen)
		cam.bmp, _, _ = pCreateCompatibleBitmap.Call(cam.screen, uintptr(w), uintptr(h))
		if cam.mem == 0 || cam.bmp == 0 {
			camFree()
			return false
		}
		cam.w, cam.h = w, h
	}
	old, _, _ := pSelectObject.Call(cam.mem, cam.bmp)
	ok, _, _ := pBitBlt.Call(cam.mem, 0, 0, uintptr(w), uintptr(h), cam.screen, 0, 0, 0x00CC0020|0x40000000) // SRCCOPY | CAPTUREBLT
	pSelectObject.Call(cam.mem, old)                                                                         // GetDIBits wants the bitmap out of every DC
	if ok == 0 {
		camFree()
		return false
	}
	var bi [40]byte // BITMAPINFOHEADER
	binary.LittleEndian.PutUint32(bi[0:], 40)
	binary.LittleEndian.PutUint32(bi[4:], uint32(int32(w)))
	binary.LittleEndian.PutUint32(bi[8:], uint32(int32(-h))) // a negative height asks for the top row first
	binary.LittleEndian.PutUint16(bi[12:], 1)                // planes
	binary.LittleEndian.PutUint16(bi[14:], 32)               // bits per pixel; compression stays 0 = BI_RGB
	n, _, _ := pGetDIBits.Call(cam.screen, cam.bmp, 0, uintptr(h), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&bi[0])), 0)
	return n != 0
}

/* ---- hands: SendInput. The INPUT struct is 40 bytes on x64 (4 type + 4 pad + 32 union), written byte by byte so
   no struct layout can go wrong: dx at 8, dy at 12, dwFlags at 20. ---- */

const (
	mfMove        = 0x0001
	mfLeftDown    = 0x0002
	mfLeftUp      = 0x0004
	mfRightDown   = 0x0008
	mfRightUp     = 0x0010
	mfMiddleDown  = 0x0020
	mfMiddleUp    = 0x0040
	mfWheel       = 0x0800 // the wheel turned: how far is in the event's data, 120 to a notch
	mfHWheel      = 0x1000 // the wheel tilted, or turned sideways
	mfVirtualDesk = 0x4000
	mfAbsolute    = 0x8000
)

// data is what a turn of the wheel carries - how far - and nothing for any other move of the mouse: mouseData, at 16.
func sendMouse(dx, dy, data int32, flags uint32) {
	var b [40]byte
	binary.LittleEndian.PutUint32(b[8:], uint32(dx))
	binary.LittleEndian.PutUint32(b[12:], uint32(dy))
	binary.LittleEndian.PutUint32(b[16:], uint32(data))
	binary.LittleEndian.PutUint32(b[20:], flags)
	pSendInput.Call(1, uintptr(unsafe.Pointer(&b[0])), 40)
}

// Move to a real pixel, then press and let go. The press and the release carry that pixel themselves, as a selection's
// do: the click lands where it was aimed even if the user's own hand moves the mouse in the moment between - likely
// enough just after the user has answered a held run with it.
func injectClick(x, y int, button string, count int) {
	if !pressOK() {
		return
	}
	injectMove(x, y)
	time.Sleep(60 * time.Millisecond)
	count = max(1, min(count, 2))
	for i := 0; i < count; i++ {
		if i > 0 {
			time.Sleep(90 * time.Millisecond)
		}
		injectButton(button, true, x, y)
		time.Sleep(50 * time.Millisecond)
		injectButton(button, false, x, y)
	}
}

// The moves a click and a selection are made of: the cursor goes to a real pixel; a button goes down or comes up at
// one. Absolute moves count 0..65535 across the whole desktop. A press and a release carry their point in the same
// event, rather than counting on the cursor still being where the move before them put it.
func deskPoint(x, y int) (int32, int32) {
	vx, vy, vw, vh := metric(76), metric(77), metric(78), metric(79) // the virtual desktop: origin and size
	if vw <= 0 || vh <= 0 {
		vx, vy = 0, 0
		vw, vh = screenSize()
	}
	return int32((x-vx)*65536/vw + 1), int32((y-vy)*65536/vh + 1)
}

func injectMove(x, y int) {
	nx, ny := deskPoint(x, y)
	sendMouse(nx, ny, 0, mfMove|mfAbsolute|mfVirtualDesk)
}

func injectButton(button string, down bool, x, y int) {
	if down && !pressOK() {
		return
	}
	flags := uint32(mfLeftUp)
	switch {
	case button == "right" && down:
		flags = mfRightDown
	case button == "right":
		flags = mfRightUp
	case button == "middle" && down:
		flags = mfMiddleDown
	case button == "middle":
		flags = mfMiddleUp
	case down:
		flags = mfLeftDown
	}
	nx, ny := deskPoint(x, y)
	sendMouse(nx, ny, 0, flags|mfMove|mfAbsolute|mfVirtualDesk)
}

// One move of the wheel, where the cursor stands: by so much, 120 to a notch - minus toward the user. Windows hands it
// to the window under the cursor, as it does a turn of the real wheel.
func injectWheel(by int, sideways bool) {
	if !pressOK() {
		return
	}
	flags := uint32(mfWheel)
	if sideways {
		flags = mfHWheel
	}
	sendMouse(0, 0, int32(by), flags)
}

// One key going down or coming up. The same 40 bytes as the mouse, read as a keyboard: type 1 at 0, wVk at 8,
// wScan at 10, dwFlags at 12. The scan code goes along with the virtual key, as a real keyboard would send it.
func injectKey(vk int, down bool) {
	if down && !pressOK() {
		return
	}
	var b [40]byte
	binary.LittleEndian.PutUint32(b[0:], 1) // INPUT_KEYBOARD
	binary.LittleEndian.PutUint16(b[8:], uint16(vk))
	sc, _, _ := pMapVirtualKeyW.Call(uintptr(vk), 0) // MAPVK_VK_TO_VSC
	binary.LittleEndian.PutUint16(b[10:], uint16(sc&0xFF))
	var flags uint32
	if extendedKey(vk) {
		flags |= 0x0001 // KEYEVENTF_EXTENDEDKEY
	}
	if !down {
		flags |= 0x0002 // KEYEVENTF_KEYUP
	}
	binary.LittleEndian.PutUint32(b[12:], flags)
	pSendInput.Call(1, uintptr(unsafe.Pointer(&b[0])), 40)
}

// The keys Windows tells from a twin by the "extended" mark: the arrows from the number pad's, right Ctrl from left.
// Without it an arrow sent under Shift is taken for the number pad's, and Windows lets go of Shift: nothing is selected.
func extendedKey(vk int) bool {
	switch vk {
	case 0x21, 0x22, 0x23, 0x24, 0x25, 0x26, 0x27, 0x28, // PgUp PgDn End Home and the four arrows
		0x2C, 0x2D, 0x2E, // PrtSc Ins Del
		0x5B, 0x5C, 0x5D, // Win Win Menu
		0x6F, 0x90, // the number pad's / and Num Lock
		0xA3, 0xA5: // right Ctrl, right Alt
		return true
	}
	return vk >= 0xA6 && vk <= 0xB7 // the browser and media keys
}

/* ---- the row: hot keys. RegisterHotKey makes a key this program's own: while it is registered, Windows posts each
   press to the thread that registered it and hands the key to no other program. Each of F1..F11 is registered alone
   and under every mix of Shift, Ctrl and Alt, so that a modifier that happens to be down - the hands hold them in the
   middle of a run - cannot let a press slip past this program and into the window in front. ---- */

const (
	wmHotkey    = 0x0312
	modNoRepeat = 0x4000 // a key held down is one press
)

func rowID(m, vk int) uintptr { return uintptr(m<<8 | vk) }

// The keeper: one thread, for the life of the program, that owns what Windows ties to a thread - the hot keys of the
// row, the bar, the overlay, and the halo with the keys it takes. It takes no orders: many times a second it asks
// main what is wanted, and sees to it.
func keeper() {
	runtime.LockOSThread() // a hot key and a window belong to the thread that made them, and their messages arrive there
	have := false
	var msg [48]byte // MSG on x64: hwnd at 0, message at 8, wParam at 16, lParam at 24
	for {
		time.Sleep(8 * time.Millisecond)
		switch want := rowWanted(); {
		case want && !have:
			var missed []string
			for m := 0; m < 8; m++ { // 1 Alt, 2 Ctrl, 4 Shift
				for vk := vkRowLo; vk <= vkRowHi; vk++ {
					if r, _, _ := pRegisterHotKey.Call(0, rowID(m, vk), uintptr(m|modNoRepeat), uintptr(vk)); r == 0 {
						missed = append(missed, rowName(m, vk)) // another program has it
					}
				}
			}
			have = true
			rowClaimed(true, missed)
		case !want && have:
			if rowDown() { // the press that ended it is still down: the rest of it must not reach the window in front
				break
			}
			for m := 0; m < 8; m++ {
				for vk := vkRowLo; vk <= vkRowHi; vk++ {
					pUnregisterHotKey.Call(0, rowID(m, vk))
				}
			}
			have = false
			rowClaimed(false, nil)
		}
		barRound()
		overlayRound()
		haloRound()
		for {
			r, _, _ := pPeekMessageW.Call(uintptr(unsafe.Pointer(&msg[0])), 0, 0, 0, 1) // PM_REMOVE
			if r == 0 {
				break
			}
			hwnd, m := uintptr(binary.LittleEndian.Uint64(msg[0:])), binary.LittleEndian.Uint32(msg[8:])
			lp := binary.LittleEndian.Uint64(msg[24:])
			switch {
			case m == wmHotkey && binary.LittleEndian.Uint64(msg[16:]) >= haloHot:
				haloOwnKey(int(lp>>16&0xFFFF), lp&4 != 0) // a key Windows has kept from every other program for the halo: the key is in the high word, and in the low one whether Shift was held
			case m == wmHotkey:
				rowPressed(int(lp >> 16 & 0xFFFF)) // the key is in the high word
			case barTakes(hwnd, m, lp):
				// a press of the mouse on the bar: this program reads it for itself
			default:
				pTranslateMessage.Call(uintptr(unsafe.Pointer(&msg[0])))
				pDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg[0])))
				barDrawn(hwnd, m)
				overlayDrawn(hwnd, m)
			}
		}
	}
}

// a key of the row is down right now
func rowDown() bool {
	for vk := vkRowLo; vk <= vkRowHi; vk++ {
		if keyIsDown(vk) {
			return true
		}
	}
	return false
}

func keyIsDown(vk int) bool {
	r, _, _ := pGetAsyncKeyState.Call(uintptr(vk))
	return uint16(r)&0x8000 != 0
}

/* ---- the wheel: a hook on the mouse. A turn of the wheel cannot be asked after the way a key can: Windows tells of it
   only as it happens, and only to a program that has put a hook on the mouse. The hook is on while a recording is on
   and at no other time. It has a thread to itself that does nothing but wait on Windows: Windows holds every move of
   the mouse back until the hook has answered, so the answer has to come at once, and the thread never waits on anything
   of this program's. The hook picks out two kinds of message - the wheel turned, the wheel tilted - hands each to main
   through a queue, and passes everything on untouched: it changes nothing and keeps nothing from the window it was
   meant for. ---- */

const (
	whMouseLL     = 14
	wmMouseWheel  = 0x020A
	wmMouseHWheel = 0x020E
	wmRButtonDown = 0x0204
	wmRButtonUp   = 0x0205
	wmMButtonDown = 0x0207
	wmMButtonUp   = 0x0208
	wmWheelWant   = 0x8000 + 1 // WM_APP + 1, posted to the ear's own thread: the wheel is to be listened to (1) or left alone (0)
)

// MSLLHOOKSTRUCT on x64: the cursor at 0, mouseData at 8 - the turn is its high word - flags at 12, time at 16
type llMouse struct {
	X, Y  int32
	Data  uint32
	Flags uint32
	Time  uint32
	_     uint32
	Extra uintptr
}

// a move of the wheel on its way from the hook to main
type wheelMove struct {
	x, y, dy, dx int
	at           time.Time
}

var wheelQ = make(chan wheelMove, 1024)

const smSwapButton = 23 // SM_SWAPBUTTON: the two buttons of the mouse have been made to change places

// Where each button of the mouse last went down and last came up, as the hook heard it, and when: written by the hook's
// thread, read - once each - by the ears'. A place is two numbers in one word and a moment is another word, so neither
// side ever waits for the other.
var spots [6]struct {
	xy atomic.Uint64
	at atomic.Int64
}

// which of the six a message of the mouse is, or -1
func spotOf(wp uintptr) int {
	switch wp {
	case wmLButtonDown:
		return 0
	case wmLButtonUp:
		return 1
	case wmRButtonDown:
		return 2
	case wmRButtonUp:
		return 3
	case wmMButtonDown:
		return 4
	case wmMButtonUp:
		return 5
	}
	return -1
}

// Where the hook heard that button go down, or come up, and when - if it did, a moment ago, and nobody has asked since.
// The hook is on while a recording is; a press it did not hear, or heard too long ago to be this one, has no place here.
func buttonSpot(button string, down bool) (int, int, time.Time, bool) {
	// The ears go by Windows' table of keys, which has the two buttons as they are on the mouse. The hook is told of
	// them as they are meant: where they have been made to change places, for the left hand, the left of the one is
	// the right of the other.
	if metric(smSwapButton) != 0 {
		switch button {
		case "left":
			button = "right"
		case "right":
			button = "left"
		}
	}
	i, ok := spotIndex(button, down)
	if !ok {
		return 0, 0, time.Time{}, false
	}
	ns := spots[i].at.Swap(0)
	if ns == 0 {
		return 0, 0, time.Time{}, false
	}
	at := time.Unix(0, ns)
	if d := time.Since(at); d < 0 || d > spotFresh {
		return 0, 0, time.Time{}, false
	}
	xy := spots[i].xy.Load()
	return int(int32(uint32(xy >> 32))), int(int32(uint32(xy))), at, true
}

// Windows calls this for every move of the mouse while the hook is on. It must not wait for anything.
func wheelHook(code, wp uintptr, lp *llMouse) uintptr {
	if int32(code) == 0 && lp != nil {
		if i := spotOf(wp); i >= 0 { // a button went down, or came up: the place first, then the moment that says it is there
			spots[i].xy.Store(uint64(uint32(lp.X))<<32 | uint64(uint32(lp.Y)))
			spots[i].at.Store(time.Now().UnixNano())
		}
	}
	if int32(code) == 0 && lp != nil && (wp == wmMouseWheel || wp == wmMouseHWheel) {
		m := wheelMove{x: int(lp.X), y: int(lp.Y), at: time.Now()}
		if by := int(int16(lp.Data >> 16)); wp == wmMouseWheel {
			m.dy = by
		} else {
			m.dx = by
		}
		select {
		case wheelQ <- m:
		default: // main is not keeping up: the move is let go, the mouse is not held up
		}
	}
	r, _, _ := pCallNextHookEx.Call(0, code, wp, uintptr(unsafe.Pointer(lp)))
	return r
}

// The wheel's ear: one thread, for the life of the program, asleep inside Windows until Windows has something for it.
// A call on the hook is answered there and then. Whether the wheel is to be listened to is asked of main elsewhere,
// many times a second, and posted to this thread when the answer changes: it puts the hook on, or takes it off. What it
// has to tell main - the hook is on, is off, could not be put on - goes through a queue too, so that it never waits.
func wheelEar() {
	go func() { // what the hook hears reaches main here, off the hook's own thread
		for m := range wheelQ {
			wheelTurned(m.x, m.y, m.dy, m.dx, m.at)
		}
	}()
	type word struct {
		on  bool
		why string
	}
	say := make(chan word, 16)
	go func() {
		for w := range say {
			wheelHeard(w.on, w.why)
		}
	}()
	tell := func(on bool, why string) {
		select {
		case say <- word{on, why}:
		default:
		}
	}
	runtime.LockOSThread() // a hook belongs to the thread that put it on, and is called on that thread
	call := syscall.NewCallback(wheelHook)
	inst, _, _ := pGetModuleHandleW.Call(0)
	var msg [48]byte                                                 // MSG on x64: hwnd at 0, message at 8, wParam at 16
	pPeekMessageW.Call(uintptr(unsafe.Pointer(&msg[0])), 0, 0, 0, 0) // one look, nothing taken: from here on this thread can be posted to
	tid, _, _ := pGetCurrentThreadId.Call()
	go func() {
		have := false
		for {
			time.Sleep(20 * time.Millisecond)
			if want := wheelWanted(); want != have {
				have = want
				var w uintptr
				if want {
					w = 1
				}
				pPostThreadMessageW.Call(tid, wmWheelWant, w, 0)
			}
		}
	}()
	var hook uintptr
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&msg[0])), 0, 0, 0) // asleep until Windows has something; the hook is called from inside it
		if int32(r) <= 0 {
			if hook != 0 {
				pUnhookWindowsHookEx.Call(hook)
			}
			tell(false, "its thread was told to stop")
			return
		}
		hwnd, m, wp := binary.LittleEndian.Uint64(msg[0:]), binary.LittleEndian.Uint32(msg[8:]), binary.LittleEndian.Uint64(msg[16:])
		if hwnd != 0 || m != wmWheelWant {
			pTranslateMessage.Call(uintptr(unsafe.Pointer(&msg[0])))
			pDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg[0])))
			continue
		}
		switch want := wp != 0; {
		case want && hook == 0:
			h, _, err := pSetWindowsHookExW.Call(whMouseLL, call, inst, 0)
			if h == 0 {
				tell(false, "Windows would not let this program listen to the mouse ("+err.Error()+")")
			} else {
				hook = h
				tell(true, "")
			}
		case !want:
			if hook != 0 {
				pUnhookWindowsHookEx.Call(hook)
				hook = 0
			}
			tell(false, "")
		}
	}
}

/* ---- this program's own windows. There are two: the bar and the overlay. Each is a frame whose every message Windows
   answers itself, so Windows never calls into this program for them. ---- */

func utf16p(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

var ownClass *uint16 // the name the frame's kind of window is registered under

// The kind of window this program's own window is: one whose every message Windows answers itself. Registered the
// first time one is made.
func frameClass(inst uintptr) *uint16 {
	if ownClass == nil {
		ownClass = utf16p("#32770") // Windows' own dialog frame, where a frame of this program's own cannot be had
		if name := utf16p("HuellaFrame"); pDefWindowProcW.Find() == nil {
			// WNDCLASSEXW on x64, 80 bytes: cbSize at 0, lpfnWndProc at 8, hInstance at 24, hCursor at 40, hbrBackground at 48, lpszClassName at 64
			var wc [80]byte
			binary.LittleEndian.PutUint32(wc[0:], 80)
			binary.LittleEndian.PutUint64(wc[8:], uint64(pDefWindowProcW.Addr()))
			binary.LittleEndian.PutUint64(wc[24:], uint64(inst))
			cursor, _, _ := pLoadCursorW.Call(0, 32512) // IDC_ARROW
			binary.LittleEndian.PutUint64(wc[40:], uint64(cursor))
			binary.LittleEndian.PutUint64(wc[48:], 16) // COLOR_BTNFACE + 1: the light grey of a dialog
			binary.LittleEndian.PutUint64(wc[64:], uint64(uintptr(unsafe.Pointer(name))))
			if atom, _, _ := pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc[0]))); atom != 0 {
				ownClass = name
			}
			runtime.KeepAlive(name)
		}
	}
	return ownClass
}

/* ---- the bar: a strip of this program's own along the bottom of the screen (or the top, or where the user has put
   it) while a run is on. It says where the run is and, when a step cannot be done, asks what to do about it.

   It never takes the keyboard: Windows is told not to bring it to the front when it is pressed on (WS_EX_NOACTIVATE),
   so the window the run is working in stays the one in front. It is a frame whose every message Windows answers
   itself, with nothing inside it. This program draws it - each time Windows
   says it wants drawing, right after Windows' own empty answer - and reads the presses of the mouse on it, all in the
   keeper's round. A press that goes down and comes up on the same one of the boxes drawn on it is a press of that
   button. ---- */

const (
	wmPaint         = 0x000F
	wmLButtonDown   = 0x0201
	wmLButtonUp     = 0x0202
	wmLButtonDblClk = 0x0203 // the second of two quick presses, where the frame is of a kind that tells them apart

	barGrip = 3 * time.Second // a press on a button that has not come up after this long is let go of

	colGround = 0x00F0F5F5 // the colours of the page, as Windows writes a colour: blue, green, red
	colInk    = 0x001A1A1A
	colSoft   = 0x00555555
	colWhite  = 0x00FFFFFF
)

// the colour of the tag, by what the run is doing: waiting to start, at a step, held, done, stopped
var toneCol = [...]uint32{toneWait: 0x00D84E1D, toneRun: 0x00337A1F, toneAsk: 0x001E26B3, toneDone: 0x00337A1F, toneOff: 0x00555555}

var barFrame atomic.Uintptr // the bar, for whoever asks a window its title from another thread

var bar struct {
	frame uintptr
	dead  string             // why it could not be made: it is not tried twice,
	told  bool               // and main has been told so
	dpi   int                // dots to the inch of this display: 96 at 100%
	fonts [4]uintptr         // for its tag, its line, its hint and its buttons
	brush map[uint32]uintptr // one brush to a colour, made when first wanted and kept
	seen  bool               // this Windows cannot keep it out of the camera's picture
	up    bool               // it is on the screen,
	view  barView            // showing this,
	keys  []barKey           // with these buttons,
	x, y  int                // here,
	w, h  int                // this big
	held  string             // the button the mouse has gone down on and not yet come up from,
	since time.Time          // and when it went down
	prev  uintptr            // the window that was in front when last looked
}

// The bar is made once, the first time a run wants it, and hidden and shown from then on. Says why not, if not.
func barMake() string {
	bar.dpi = 96
	if pGetDpiForSystem.Find() == nil {
		if d, _, _ := pGetDpiForSystem.Call(); d >= 96 && d <= 960 {
			bar.dpi = int(d)
		}
	}
	px := func(v int) int { return v * bar.dpi / 96 }
	inst, _, _ := pGetModuleHandleW.Call(0)
	class, title := frameClass(inst), utf16p(pageMark+" run")
	const style, ex = 0x80000000, 0x00000008 | 0x00000080 | 0x08000000 // WS_POPUP;  WS_EX_TOPMOST | WS_EX_TOOLWINDOW | WS_EX_NOACTIVATE
	frame, _, _ := pCreateWindowExW.Call(ex, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)), style, 0, 0, uintptr(px(600)), uintptr(px(84)), 0, 0, inst, 0)
	if frame == 0 {
		return "Windows would not make its window"
	}
	face := utf16p("Segoe UI")
	for i, f := range [4][2]int{{18, 700}, {20, 700}, {14, 400}, {15, 700}} { // how tall, how heavy: the tag, the line, the hint, a button
		bar.fonts[i], _, _ = pCreateFontW.Call(uintptr(uint32(int32(-px(f[0])))), 0, 0, 0, uintptr(f[1]), 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(face))) // DEFAULT_CHARSET, CLEARTYPE_QUALITY
	}
	bar.brush = map[uint32]uintptr{}
	// WDA_EXCLUDEFROMCAPTURE: the camera does not see the bar. A Windows older than 10 version 2004 says no; there the
	// page is told where the bar stands and takes nothing it reads there for part of the screen.
	bar.seen = true
	if pSetDisplayAffinity.Find() == nil {
		if r, _, _ := pSetDisplayAffinity.Call(frame, 0x11); r != 0 {
			bar.seen = false
		}
	}
	if bar.seen {
		log.Printf("  the bar: this Windows cannot keep it out of the camera's picture")
	}
	bar.frame = frame
	barFrame.Store(frame)
	return ""
}

// One look at the bar, every round of the keeper: is it wanted, and does it show what it should?
func barRound() {
	v := barWanted()
	if bar.frame != 0 {
		if r, _, _ := pIsWindow.Call(bar.frame); r == 0 { // gone behind this program's back: made again when next wanted
			bar.frame, bar.up, bar.held = 0, false, ""
			barFrame.Store(0)
		}
	}
	if !v.On {
		if bar.up {
			pShowWindow.Call(bar.frame, 0) // SW_HIDE
			bar.up, bar.held = false, ""
			barShown([4]int{}, nil, bar.seen, "")
		}
		return
	}
	if bar.frame == 0 && bar.dead == "" {
		bar.dead = barMake()
	}
	if bar.frame == 0 {
		if !bar.told {
			bar.told = true
			barShown([4]int{}, nil, false, bar.dead)
		}
		return
	}
	if front, _, _ := pGetFgWindow.Call(); front == bar.frame { // it is never to be the window in front: should it be all the same, the keyboard goes back
		if bar.prev != 0 {
			pSetFgWindow.Call(bar.prev)
		}
	} else if front != 0 {
		bar.prev = front
	}
	if bar.held != "" && time.Since(bar.since) > barGrip { // a press whose way up never reached this window: forgotten
		bar.held = ""
		if c, _, _ := pGetCapture.Call(); c == bar.frame {
			pReleaseCapture.Call()
		}
		pInvalidateRect.Call(bar.frame, 0, 0)
	}
	px := func(n int) int { return n * bar.dpi / 96 }
	sw, sh := screenSize()
	free := [4]int32{0, 0, int32(sw), int32(sh)}
	pSystemParametersInfoW.Call(0x0030, 0, uintptr(unsafe.Pointer(&free[0])), 0) // SPI_GETWORKAREA: the screen less the taskbar
	room := [4]int{int(free[0]), int(free[1]), int(free[2]), int(free[3])}
	if room[2] <= room[0] || room[3] <= room[1] { // no answer worth having: the whole screen
		room = [4]int{0, 0, sw, sh}
	}
	w, h := barSize(room[2]-room[0], px)
	x, y := barPlace(v, room, w, h, px(12))
	if bar.up && v == bar.view && x == bar.x && y == bar.y && w == bar.w && h == bar.h {
		return
	}
	if !bar.up || x != bar.x || y != bar.y || w != bar.w || h != bar.h {
		pSetWindowPos.Call(bar.frame, ^uintptr(0), uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0x0010|0x0040) // above all others (HWND_TOPMOST); SWP_NOACTIVATE | SWP_SHOWWINDOW
	}
	bar.up, bar.view, bar.keys, bar.x, bar.y, bar.w, bar.h = true, v, barKeys(v, w, h, px), x, y, w, h
	pInvalidateRect.Call(bar.frame, 0, 0) // to be drawn again, whole; no need for Windows to wipe it first
	keys := map[string][4]int{}
	for _, k := range bar.keys {
		keys[k.Name] = [4]int{x + k.X, y + k.Y, k.W, k.H}
	}
	barShown([4]int{x, y, w, h}, keys, bar.seen, "")
}

func barFill(dc uintptr, x0, y0, x1, y1 int, col uint32) {
	b := bar.brush[col]
	if b == 0 {
		b, _, _ = pCreateSolidBrush.Call(uintptr(col))
		bar.brush[col] = b
	}
	rc := [4]int32{int32(x0), int32(y0), int32(x1), int32(y1)}
	pFillRect.Call(dc, uintptr(unsafe.Pointer(&rc[0])), b)
}

// one line of print inside a box, cut short with three dots where it does not fit. how: 1 centred, 4 in the middle
// from top to bottom, 8 down at the bottom
func barSay(dc uintptr, font int, col uint32, s string, x0, y0, x1, y1 int, how uintptr) {
	if s == "" || x1 <= x0 || y1 <= y0 {
		return
	}
	if bar.fonts[font] != 0 {
		pSelectObject.Call(dc, bar.fonts[font])
	}
	pSetTextColor.Call(dc, uintptr(col))
	rc, t := [4]int32{int32(x0), int32(y0), int32(x1), int32(y1)}, utf16p(s)
	pDrawTextW.Call(dc, uintptr(unsafe.Pointer(t)), ^uintptr(0), uintptr(unsafe.Pointer(&rc[0])), how|0x0020|0x0800|0x8000) // DT_SINGLELINE | DT_NOPREFIX | DT_END_ELLIPSIS
}

// Windows has asked for the bar to be drawn, and its own answer - which draws nothing - has been given: now it is drawn.
func barDrawn(hwnd uintptr, m uint32) {
	if m != wmPaint || hwnd == 0 || hwnd != bar.frame || !bar.up {
		return
	}
	dc, _, _ := pGetDC.Call(bar.frame)
	if dc == 0 {
		return
	}
	px := func(n int) int { return n * bar.dpi / 96 }
	v, w, h, e := bar.view, bar.w, bar.h, px(2)
	was, _, _ := pSelectObject.Call(dc, bar.fonts[0])
	pSetBkMode.Call(dc, 1)                 // TRANSPARENT: print goes on the ground as it is
	barFill(dc, 0, 0, w, h, colInk)        // its edge,
	barFill(dc, e, e, w-e, h-e, colGround) // its ground,
	tag := px(178)
	barFill(dc, e, e, tag, h-e, toneCol[v.Tone]) // and its tag: where the run is
	if l1, l2, two := strings.Cut(v.Tag, "\n"); two {
		barSay(dc, 0, colWhite, l1, e, e, tag, h/2-px(1), 1|8)
		barSay(dc, 0, colWhite, l2, e, h/2+px(1), tag, h-e, 1)
	} else {
		barSay(dc, 0, colWhite, v.Tag, e, e, tag, h-e, 1|4)
	}
	left, right := tag+px(14), w-px(12)
	for _, k := range bar.keys {
		right = min(right, k.X-px(14))
		edge, ground, ink := uint32(colInk), uint32(colWhite), uint32(colInk)
		if k.Name == "stop" {
			edge, ink = toneCol[toneAsk], toneCol[toneAsk]
		}
		if k.Name == bar.held { // pressed: turned inside out
			ground, ink = edge, colWhite
		}
		barFill(dc, k.X, k.Y, k.X+k.W, k.Y+k.H, edge)
		barFill(dc, k.X+e, k.Y+e, k.X+k.W-e, k.Y+k.H-e, ground)
		barSay(dc, 3, ink, k.Label, k.X, k.Y, k.X+k.W, k.Y+k.H, 1|4)
	}
	if v.Hint == "" {
		barSay(dc, 1, colInk, v.Line, left, e, right, h-e, 4)
	} else {
		barSay(dc, 1, colInk, v.Line, left, px(12), right, px(46), 4)
		barSay(dc, 2, colSoft, v.Hint, left, px(46), right, px(74), 4)
	}
	if was != 0 {
		pSelectObject.Call(dc, was)
	}
	pReleaseDC.Call(bar.frame, dc)
}

// A press of the mouse on the bar, on its way down or on its way up. This program reads it for itself: the bar has no
// buttons of Windows' making.
func barTakes(hwnd uintptr, m uint32, lp uint64) bool {
	if hwnd == 0 || hwnd != bar.frame || m != wmLButtonDown && m != wmLButtonDblClk && m != wmLButtonUp {
		return false
	}
	x, y, on, was := int(int16(lp)), int(int16(lp>>16)), "", bar.held
	for _, k := range bar.keys {
		if x >= k.X && x < k.X+k.W && y >= k.Y && y < k.Y+k.H {
			on = k.Name
		}
	}
	if m != wmLButtonUp {
		bar.held, bar.since = on, time.Now()
		pSetCapture.Call(bar.frame) // the way up is this window's to hear, wherever the mouse has got to by then
	} else {
		bar.held = ""
		pReleaseCapture.Call()
	}
	if bar.held != was {
		pInvalidateRect.Call(bar.frame, 0, 0)
	}
	if m == wmLButtonUp && on != "" && on == was {
		barPressed(on)
	}
	return true
}

/* ---- the overlay: a window of this program's own, the size of the screen but for a row at its foot, and cut down to
   the shape of its marks - the rings and the numbers, and not a pixel besides. Where there is no mark there is no
   window: the screen shows through, and the mouse goes through. Like the bar it stands above the other windows and is
   never the one in front.

   It is told nothing about cameras: the bar's way of hiding from this program's own camera would hide it from
   everyone's, and being in other programs' pictures is what it is for. So this program's camera sees it too, and main
   puts right what the camera sees: overlay.go.

   It is one of two kinds of window, as main says. One lets every click and every turn of the wheel through to what is
   under it, marks and all - a layered window, which a plain copy of the screen (BitBlt without CAPTUREBLT) can leave
   out: on Windows 10 it does.
   The other is an ordinary window: in every picture of the screen, and in the way of a click that falls on a mark.

   A window that covers the whole screen is, to Windows, a program running full screen: the taskbar gets out of its
   way, and stays out of everybody's for as long as that window is the one on top. This one is no such program, and
   says so twice over: it carries the mark the taskbar looks for (the NonRudeHWND property), and it does not cover the
   screen - main has it stop a row of pixels short of the foot of it.

   What it shows comes from main as a list - rectangles of one colour, and the numbers as small pictures, every pixel
   of them main's own - and as the shape of all of that together. Nothing is drawn here that main does not know of to
   the pixel: no print of Windows' making, nothing smoothed. ---- */

var overlayFrame atomic.Uintptr // the overlay, for whoever asks a window its title from another thread

var lay struct {
	frame uintptr
	solid bool // the kind of window it was made as
	class *uint16
	dead  string             // why it cannot be had on this machine: it is not tried twice,
	said  string             // and what main was last told about that
	up    bool               // it is on the screen,
	gen   int                // showing this generation of main's,
	items []overlayItem      // which is this: kept for when Windows asks for the window to be drawn again
	brush map[uint32]uintptr // one brush to a colour, made when first wanted and kept
}

// The kind of window the overlay is: like the bar's, but with no ground of its own - Windows wipes nothing before this
// program draws, so a mark is never grey for a moment first.
func marksClass(inst uintptr) *uint16 {
	if lay.class == nil {
		lay.class = frameClass(inst)
		if name := utf16p("HuellaMarks"); pDefWindowProcW.Find() == nil {
			var wc [80]byte // WNDCLASSEXW, as for the bar's frame; hbrBackground, at 48, is left empty
			binary.LittleEndian.PutUint32(wc[0:], 80)
			binary.LittleEndian.PutUint64(wc[8:], uint64(pDefWindowProcW.Addr()))
			binary.LittleEndian.PutUint64(wc[24:], uint64(inst))
			cursor, _, _ := pLoadCursorW.Call(0, 32512) // IDC_ARROW
			binary.LittleEndian.PutUint64(wc[40:], uint64(cursor))
			binary.LittleEndian.PutUint64(wc[64:], uint64(uintptr(unsafe.Pointer(name))))
			if atom, _, _ := pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc[0]))); atom != 0 {
				lay.class = name
			}
			runtime.KeepAlive(name)
		}
	}
	return lay.class
}

// The overlay's window is made the first time there is a mark to show, and hidden and shown from then on - and made
// anew when the other kind is asked for. An ordinary window (solid), or one that lets every click through: layered,
// and marked as letting the mouse through (WS_EX_LAYERED | WS_EX_TRANSPARENT), drawn on in the same way and shown
// whole (SetLayeredWindowAttributes, at full strength).
func overlayMake(solid bool) string {
	inst, _, _ := pGetModuleHandleW.Call(0)
	class, title := marksClass(inst), utf16p(pageMark+" overlay")
	style, ex := uintptr(0x80000000), uintptr(0x00000008|0x00000080|0x08000000) // WS_POPUP;  WS_EX_TOPMOST | WS_EX_TOOLWINDOW | WS_EX_NOACTIVATE
	if !solid {
		ex |= 0x00080000 | 0x00000020 // WS_EX_LAYERED | WS_EX_TRANSPARENT
	}
	frame, _, _ := pCreateWindowExW.Call(ex, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)), style, 0, 0, 1, 1, 0, 0, inst, 0)
	if frame == 0 {
		return "Windows would not make its window"
	}
	if !solid {
		if r, _, _ := pSetLayeredAttributes.Call(frame, 0, 255, 2); r == 0 { // LWA_ALPHA: all of it, as it is drawn
			pDestroyWindow.Call(frame)
			return "Windows would not make it a window that lets clicks through"
		}
	}
	if pSetPropW.Find() == nil { // "not a program running full screen", said before the window is first shown: that is when the taskbar asks
		pSetPropW.Call(frame, uintptr(unsafe.Pointer(utf16p("NonRudeHWND"))), 1)
	}
	lay.frame, lay.solid = frame, solid
	if lay.brush == nil {
		lay.brush = map[uint32]uintptr{}
	}
	overlayFrame.Store(frame)
	return ""
}

// The shape of the window: rows of rectangles, handed to Windows whole. Should Windows not take them that way, the
// shape is put together one rectangle at a time.
func overlayShape(rects [][4]int) uintptr {
	if len(rects) == 0 {
		return 0
	}
	le := binary.LittleEndian
	buf := make([]byte, 32+16*len(rects)) // RGNDATA: a header of 32 bytes - its own size, the kind (rectangles), how many, how many bytes of them, the box round them all - then the rectangles
	le.PutUint32(buf[0:], 32)
	le.PutUint32(buf[4:], 1) // RDH_RECTANGLES
	le.PutUint32(buf[8:], uint32(len(rects)))
	le.PutUint32(buf[12:], uint32(16*len(rects)))
	x0, y0, x1, y1 := rects[0][0], rects[0][1], rects[0][0]+rects[0][2], rects[0][1]+rects[0][3]
	for i, r := range rects {
		x0, y0, x1, y1 = min(x0, r[0]), min(y0, r[1]), max(x1, r[0]+r[2]), max(y1, r[1]+r[3])
		for j, v := range [4]int{r[0], r[1], r[0] + r[2], r[1] + r[3]} { // left, top, and the first pixel past the right and past the bottom
			le.PutUint32(buf[32+16*i+4*j:], uint32(int32(v)))
		}
	}
	for j, v := range [4]int{x0, y0, x1, y1} {
		le.PutUint32(buf[16+4*j:], uint32(int32(v)))
	}
	if rgn, _, _ := pExtCreateRegion.Call(0, uintptr(len(buf)), uintptr(unsafe.Pointer(&buf[0]))); rgn != 0 {
		return rgn
	}
	rgn, _, _ := pCreateRectRgn.Call(0, 0, 0, 0)
	if rgn == 0 {
		return 0
	}
	for _, r := range rects {
		if one, _, _ := pCreateRectRgn.Call(uintptr(r[0]), uintptr(r[1]), uintptr(r[0]+r[2]), uintptr(r[1]+r[3])); one != 0 {
			pCombineRgn.Call(rgn, rgn, one, 2) // RGN_OR
			pDeleteObject.Call(one)
		}
	}
	return rgn
}

// One look at the overlay, every round of the keeper: is it wanted, and does it show what main has now?
func overlayRound() {
	v := overlayWanted()
	if lay.frame != 0 {
		if r, _, _ := pIsWindow.Call(lay.frame); r == 0 { // gone behind this program's back: made again when next wanted
			lay.frame, lay.up = 0, false
			overlayFrame.Store(0)
		}
	}
	said := func(why string) { // main is told which generation the screen has now - or why it has none
		if v.Gen != lay.gen || why != lay.said {
			lay.gen, lay.said = v.Gen, why
			overlayShown(v.Gen, why)
		}
	}
	if !v.Up {
		if lay.up {
			pShowWindow.Call(lay.frame, 0) // SW_HIDE
			lay.up, lay.items = false, nil
		}
		said("")
		return
	}
	if lay.frame != 0 && lay.solid != v.Solid { // the other kind is wanted: this one goes, and the next is made in its place
		if pRemovePropW.Find() == nil {
			pRemovePropW.Call(lay.frame, uintptr(unsafe.Pointer(utf16p("NonRudeHWND")))) // what was hung on a window is taken off it before it goes
		}
		pDestroyWindow.Call(lay.frame)
		lay.frame, lay.up, lay.items, lay.dead = 0, false, nil, ""
		overlayFrame.Store(0)
	}
	if lay.frame == 0 && lay.dead == "" {
		lay.dead = overlayMake(v.Solid)
	}
	if lay.dead != "" {
		said(lay.dead)
		return
	}
	if lay.up && v.Gen == lay.gen {
		return
	}
	rgn := overlayShape(v.Rects)
	if rgn != 0 {
		if r, _, _ := pSetWindowRgn.Call(lay.frame, rgn, 0); r == 0 { // not taken: the shape is still this program's, to throw away
			pDeleteObject.Call(rgn)
			rgn = 0
		}
	}
	if rgn == 0 { // a window the size of the screen and not cut to the shape of the marks would cover everything: it is not shown at all
		pShowWindow.Call(lay.frame, 0)
		lay.up, lay.items, lay.dead = false, nil, "Windows would not cut its window to the shape of the marks"
		said(lay.dead)
		return
	}
	// the shape is Windows' to keep from here on. As much of the screen as main says, above all others (HWND_TOPMOST) - above a menu that has opened since, too;  SWP_NOACTIVATE | SWP_SHOWWINDOW
	pSetWindowPos.Call(lay.frame, ^uintptr(0), 0, 0, uintptr(v.W), uintptr(v.H), 0x0010|0x0040)
	lay.up, lay.items = true, v.Items
	overlayDraw()
	said("")
}

// The marks are drawn: each rectangle filled with its colour, each number set down as the picture it is.
func overlayDraw() {
	if lay.frame == 0 || !lay.up {
		return
	}
	dc, _, _ := pGetDC.Call(lay.frame)
	if dc == 0 {
		return
	}
	var bi [40]byte // BITMAPINFOHEADER, as the camera's: 32 bits to the pixel, top row first
	binary.LittleEndian.PutUint32(bi[0:], 40)
	binary.LittleEndian.PutUint16(bi[12:], 1)
	binary.LittleEndian.PutUint16(bi[14:], 32)
	for i := range lay.items {
		it := &lay.items[i]
		if it.W <= 0 || it.H <= 0 {
			continue
		}
		if it.Pix == nil || len(it.Pix) < it.W*it.H*4 {
			col := uint32(it.Col[0]) | uint32(it.Col[1])<<8 | uint32(it.Col[2])<<16 // a colour as Windows writes one: blue, green, red
			b := lay.brush[col]
			if b == 0 {
				b, _, _ = pCreateSolidBrush.Call(uintptr(col))
				lay.brush[col] = b
			}
			rc := [4]int32{int32(it.X), int32(it.Y), int32(it.X + it.W), int32(it.Y + it.H)}
			pFillRect.Call(dc, uintptr(unsafe.Pointer(&rc[0])), b)
			continue
		}
		binary.LittleEndian.PutUint32(bi[4:], uint32(int32(it.W)))
		binary.LittleEndian.PutUint32(bi[8:], uint32(int32(-it.H)))
		pSetDIBitsToDevice.Call(dc, uintptr(it.X), uintptr(it.Y), uintptr(it.W), uintptr(it.H), 0, 0, 0, uintptr(it.H), uintptr(unsafe.Pointer(&it.Pix[0])), uintptr(unsafe.Pointer(&bi[0])), 0)
	}
	pReleaseDC.Call(lay.frame, dc)
}

// Windows has asked for the overlay to be drawn again, and its own answer - which draws nothing - has been given.
func overlayDrawn(hwnd uintptr, m uint32) {
	if m == wmPaint && hwnd != 0 && hwnd == lay.frame && lay.up {
		overlayDraw()
	}
}

/* ---- the halo: three windows of this program's own, each shown as a picture main hands over - every pixel, and how
   solid each pixel is. One is the box round the thing under the pointer; one the ring round the pointer; one its
   keys, with what it says over them. Like the overlay's window they stand above the others, are never the window in front, and let every click
   and every turn of the wheel through to what is under them (WS_EX_LAYERED | WS_EX_TRANSPARENT). Unlike the overlay
   they are set down whole, picture and place at once (UpdateLayeredWindow), so their edges can be smooth; and to move
   one is to give it a new place, with nothing drawn again.

   And unlike the overlay they are for the person at the machine and nobody else: Windows is told to leave them out of
   every picture of the screen (WDA_EXCLUDEFROMCAPTURE), this program's own camera's too - unless main says the user
   wants them in pictures. A Windows older than 10 version 2004 cannot do that - asked, it says yes and shows the
   window in every picture as a black box - so such a Windows is not asked. main is told which it is, once, before the
   halo is ever asked for: the windows are made as the program starts, and not shown.

   The keys the halo takes are taken the way the row is: as hot keys, each alone and under Shift, for as long as main
   says the keyboard is the halo's. Windows then hands each press to this thread and to no other program. ---- */

const haloHot = 0x1000 // the numbers the halo's keys go by as hot keys: clear of the row's

var haloFrames [3]atomic.Uintptr // the halo's windows, for whoever asks a window its title from another thread

// one of the halo's windows
type haloPane struct {
	frame uintptr
	up    bool // it is on the screen,
	gen   int  // showing this picture of main's,
	x, y  int  // here,
	w, h  int  // this big
	hid   int  // 1: Windows has been told to leave it out of pictures of the screen; 2: to have it in them
}

var hw struct {
	panes  [3]haloPane // one to each of main's pictures, in the same order: each stands over the one before it
	made   bool        // its windows have been asked for: once, as the program starts
	dead   string      // why they could not be had
	hides  bool        // this Windows can leave a window out of pictures of the screen
	hold   bool        // its keys are taken,
	missed int         // less this many, which another program has
	top    time.Time   // when the two were last put above everything else
}

// Which Windows this is, by the number of its build: 19041 is Windows 10 version 2004. 0 where it will not say.
func winBuild() int {
	if pRtlGetVersion.Find() != nil {
		return 0
	}
	var v [276]byte // RTL_OSVERSIONINFOW: its own size at 0, then major, minor and - at 12 - the build
	binary.LittleEndian.PutUint32(v[0:], uint32(len(v)))
	if r, _, _ := pRtlGetVersion.Call(uintptr(unsafe.Pointer(&v[0]))); r != 0 {
		return 0
	}
	return int(binary.LittleEndian.Uint32(v[12:]))
}

// The windows are made, and not shown. Says why not, if not.
func haloMake() string {
	inst, _, _ := pGetModuleHandleW.Call(0)
	class, title := marksClass(inst), utf16p(pageMark+" halo")
	const style, ex = 0x80000000, 0x00000008 | 0x00000080 | 0x08000000 | 0x00080000 | 0x00000020 // WS_POPUP;  WS_EX_TOPMOST | WS_EX_TOOLWINDOW | WS_EX_NOACTIVATE | WS_EX_LAYERED | WS_EX_TRANSPARENT
	hw.hides = pSetDisplayAffinity.Find() == nil && winBuild() >= 19041
	for i := range hw.panes {
		p := &hw.panes[i]
		frame, _, _ := pCreateWindowExW.Call(ex, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)), style, 0, 0, 1, 1, 0, 0, inst, 0)
		if frame == 0 {
			return "Windows would not make its window"
		}
		if pSetPropW.Find() == nil { // "not a program running full screen": the box round a large thing covers a good part of the screen
			pSetPropW.Call(frame, uintptr(unsafe.Pointer(utf16p("NonRudeHWND"))), 1)
		}
		if hw.hides {
			if r, _, _ := pSetDisplayAffinity.Call(frame, 0x11); r == 0 { // WDA_EXCLUDEFROMCAPTURE
				hw.hides = false
			}
		}
		p.frame, p.hid = frame, 1
		haloFrames[i].Store(frame)
	}
	runtime.KeepAlive(title)
	return ""
}

// A picture is set down in one of the windows: where, how big, and every pixel of it.
func haloSet(frame uintptr, s *haloSprite) bool {
	screen, _, _ := pGetDC.Call(0)
	if screen == 0 {
		return false
	}
	defer pReleaseDC.Call(0, screen)
	mem, _, _ := pCreateCompatibleDC.Call(screen)
	if mem == 0 {
		return false
	}
	defer pDeleteDC.Call(mem)
	var bi [40]byte // BITMAPINFOHEADER, as the camera's: 32 bits to the pixel, top row first
	binary.LittleEndian.PutUint32(bi[0:], 40)
	binary.LittleEndian.PutUint32(bi[4:], uint32(int32(s.W)))
	binary.LittleEndian.PutUint32(bi[8:], uint32(int32(-s.H)))
	binary.LittleEndian.PutUint16(bi[12:], 1)
	binary.LittleEndian.PutUint16(bi[14:], 32)
	var bits unsafe.Pointer // where Windows keeps the pixels of the bitmap it makes
	bmp, _, _ := pCreateDIBSection.Call(mem, uintptr(unsafe.Pointer(&bi[0])), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 || bits == nil {
		return false
	}
	defer pDeleteObject.Call(bmp)
	copy(unsafe.Slice((*byte)(bits), s.W*s.H*4), s.Pix)
	old, _, _ := pSelectObject.Call(mem, bmp)
	at, size, from := [2]int32{int32(s.X), int32(s.Y)}, [2]int32{int32(s.W), int32(s.H)}, [2]int32{}
	blend := [4]byte{0, 0, 255, 1}                                                                                                                                                                // BLENDFUNCTION: laid over what is there (AC_SRC_OVER), all of it, each pixel as solid as it says (AC_SRC_ALPHA)
	r, _, _ := pUpdateLayeredWindow.Call(frame, screen, uintptr(unsafe.Pointer(&at)), uintptr(unsafe.Pointer(&size)), mem, uintptr(unsafe.Pointer(&from)), 0, uintptr(unsafe.Pointer(&blend)), 2) // ULW_ALPHA
	pSelectObject.Call(mem, old)
	return r != 0
}

// One of the windows is made to show what main wants of it: hidden, drawn afresh, or only moved.
//
// Only moved, where the whole of it was on the screen. The ring goes to the edge of the screen with the pointer, and
// over it: a window that hung over the edge is set down afresh in its new place, picture and all, so that nothing
// counts on the part that was off the screen having been kept.
func haloPut(p *haloPane, s *haloSprite, hide bool) {
	if !s.Up || s.W <= 0 || s.H <= 0 || len(s.Pix) < s.W*s.H*4 {
		if p.up {
			pShowWindow.Call(p.frame, 0) // SW_HIDE
			p.up = false
		}
		return
	}
	if want := map[bool]int{true: 1, false: 2}[hide]; hw.hides && want != p.hid {
		pSetDisplayAffinity.Call(p.frame, map[bool]uintptr{true: 0x11, false: 0}[hide]) // WDA_EXCLUDEFROMCAPTURE, or WDA_NONE
		p.hid = want
	}
	sw, sh := screenSize()
	whole := p.x >= 0 && p.y >= 0 && p.x+p.w <= sw && p.y+p.h <= sh
	moved := s.X != p.x || s.Y != p.y
	switch {
	case !p.up || s.Gen != p.gen || moved && !whole:
		if !haloSet(p.frame, s) {
			if p.up {
				pShowWindow.Call(p.frame, 0)
				p.up = false
			}
			hw.dead = "Windows would not put its picture on the screen" // main takes it down, and gives the keyboard back: a halo that cannot be seen is to take no key
			return
		}
		p.gen, p.x, p.y, p.w, p.h = s.Gen, s.X, s.Y, s.W, s.H
		if !p.up {
			pSetWindowPos.Call(p.frame, ^uintptr(0), 0, 0, 0, 0, 0x0001|0x0002|0x0010|0x0040) // above all others (HWND_TOPMOST), where and as big as it was just set down;  SWP_NOSIZE | SWP_NOMOVE | SWP_NOACTIVATE | SWP_SHOWWINDOW
			p.up = true
			haloSet(p.frame, s) // and once more now that it is there to be seen: nothing counts on a picture set down in a hidden window having been kept
		}
	case moved:
		pSetWindowPos.Call(p.frame, 0, uintptr(s.X), uintptr(s.Y), 0, 0, 0x0001|0x0004|0x0010) // SWP_NOSIZE | SWP_NOZORDER | SWP_NOACTIVATE
		p.x, p.y = s.X, s.Y
	}
}

// One look at the halo, every round of the keeper: are its keys to be taken or given back, and do its windows show
// what main has now?
func haloRound() {
	v := haloWanted()
	if !hw.made {
		hw.made = true
		hw.dead = haloMake()
	}
	switch {
	case v.Hold && !hw.hold:
		hw.missed = 0
		for _, vk := range haloBoard {
			for _, m := range [2]int{0, 4} { // alone, and under Shift
				if r, _, _ := pRegisterHotKey.Call(0, uintptr(haloHot|m<<8|vk), uintptr(m|modNoRepeat), uintptr(vk)); r == 0 {
					hw.missed++ // another program has it
				}
			}
		}
		hw.hold = true
	case !v.Hold && hw.hold:
		for _, vk := range haloBoard {
			for _, m := range [2]int{0, 4} {
				pUnregisterHotKey.Call(0, uintptr(haloHot|m<<8|vk))
			}
		}
		hw.hold = false
	}
	if hw.dead == "" {
		for i := range hw.panes {
			if r, _, _ := pIsWindow.Call(hw.panes[i].frame); r == 0 { // gone behind this program's back: all are made again
				hw.made, hw.panes = false, [3]haloPane{}
				return
			}
		}
		for i := range hw.panes {
			haloPut(&hw.panes[i], &v.Pics[i], v.Hide)
		}
		if hw.panes[haloRing].up && time.Since(hw.top) > 60*time.Millisecond { // the overlay goes above everything each time it is drawn: the halo is to stand over it, and each of its windows over the one before
			hw.top = time.Now()
			for i := range hw.panes {
				if p := &hw.panes[i]; p.up {
					pSetWindowPos.Call(p.frame, ^uintptr(0), 0, 0, 0, 0, 0x0001|0x0002|0x0010) // HWND_TOPMOST;  SWP_NOSIZE | SWP_NOMOVE | SWP_NOACTIVATE
				}
			}
		}
	}
	haloShown(hw.hides, hw.dead, hw.missed, hw.hold)
}

func openBrowser(url string) { exec.Command("cmd", "/c", "start", "", url).Start() }

func platRoutes(mux *http.ServeMux) {}
