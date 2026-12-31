//go:build windows

// palette: a small window of things that have a name and do not print it - three tools drawn as pictures and four
// squares of colour, each a button of its own that Windows can be asked the name of - and one button that prints its
// name on itself. It stands above the other windows and never takes the keyboard.
//
//	palette.exe                 at 760,540
//	palette.exe at=x,y          somewhere else
//	palette.exe deaf at=x,y     the same window - which, once it has drawn itself, answers nothing more: a program that
//	                            has stopped. Whoever asks it what its parts are called waits for good.
//	palette.exe mute at=x,y     the same window, and its pictures and colours have no name Windows could be asked for.
//	palette.exe print=n         the labels in print of n pixels to the em (12)
//	palette.exe log=file        every press of one of its buttons is written down there, whoever made it: one name a line
//
// Each button has a label of Windows' own that comes up when the pointer rests on it - "Lavender ink" - whatever else
// is asked for: in a mute palette that label is the only word there is for what a button is.
package main

import (
	"os"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var (
	user32     = syscall.NewLazyDLL("user32.dll")
	gdi32      = syscall.NewLazyDLL("gdi32.dll")
	kernel32   = syscall.NewLazyDLL("kernel32.dll")
	comctl32   = syscall.NewLazyDLL("comctl32.dll")
	initCC     = comctl32.NewProc("InitCommonControlsEx")
	createFont = gdi32.NewProc("CreateFontW")
	sendMsg    = user32.NewProc("SendMessageW")
	regClass   = user32.NewProc("RegisterClassExW")
	create     = user32.NewProc("CreateWindowExW")
	defProc    = user32.NewProc("DefWindowProcW")
	getMsg     = user32.NewProc("GetMessageW")
	peekMsg    = user32.NewProc("PeekMessageW")
	dispatch   = user32.NewProc("DispatchMessageW")
	translate  = user32.NewProc("TranslateMessage")
	fillRect   = user32.NewProc("FillRect")
	postQuit   = user32.NewProc("PostQuitMessage")
	loadCur    = user32.NewProc("LoadCursorW")
	brush      = gdi32.NewProc("CreateSolidBrush")
	stock      = gdi32.NewProc("GetStockObject")
	modH       = kernel32.NewProc("GetModuleHandleW")
)

type thing struct {
	name       string
	x, y, w, h int
	rgb        uint32 // 0x00BBGGRR; a tool is drawn in it, a colour is all of it
	tool       int    // 0 a square of colour; 1, 2, 3 a picture of a tool; 4 a button that prints its own name
	tip        string // what comes up when the pointer rests on it
}

var things = []thing{
	{"Pencil", 20, 20, 40, 40, 0x00205080, 1, "Pencil tool"}, {"Fill", 80, 20, 40, 40, 0x00A06020, 2, "Fill tool"}, {"Text", 140, 20, 40, 40, 0x00303030, 3, "Text tool"},
	{"Black", 20, 84, 28, 28, 0x00000000, 0, "Black ink"}, {"Red", 60, 84, 28, 28, 0x001C24ED, 0, "Red ink"}, {"Lavender", 100, 84, 28, 28, 0x00E7BFC8, 0, "Lavender ink"}, {"Gold", 140, 84, 28, 28, 0x000EC9FF, 0, "Gold ink"},
	{"Apply", 230, 26, 110, 30, 0, 4, "Apply the change"},
}

type rect struct{ l, t, r, b int32 }

type drawItem struct {
	ctlType, ctlID, itemID, action, state uint32
	hwnd, dc                              uintptr
	rc                                    rect
	data                                  uintptr
}

func u(s string) uintptr { p, _ := syscall.UTF16PtrFromString(s); return uintptr(unsafe.Pointer(p)) }

func box(dc uintptr, b uintptr, l, t, r, bt int32) {
	rc := rect{l, t, r, bt}
	fillRect.Call(dc, uintptr(unsafe.Pointer(&rc)), b)
}

var pressed string // the file the presses are written to, if any

func proc(hwnd, msg, wp, lp uintptr) uintptr {
	switch msg {
	case 0x0111: // WM_COMMAND: a button says it has been pressed - by a hand or by a program, it cannot tell and need not
		if id := int(wp&0xFFFF) - 100; wp>>16&0xFFFF == 0 && id >= 0 && id < len(things) && pressed != "" {
			if f, err := os.OpenFile(pressed, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644); err == nil {
				f.WriteString(things[id].name + "\n")
				f.Close()
			}
		}
	case 0x002B: // WM_DRAWITEM: a button asks to be drawn
		d := (*drawItem)(unsafe.Add(unsafe.Pointer(nil), lp)) // the address Windows sent, as a pointer
		id := int(d.ctlID) - 100
		if id < 0 || id >= len(things) {
			break
		}
		th := things[id]
		white, _, _ := stock.Call(0) // WHITE_BRUSH
		ink, _, _ := brush.Call(uintptr(th.rgb))
		box(d.dc, white, d.rc.l, d.rc.t, d.rc.r, d.rc.b)
		switch th.tool {
		case 0:
			box(d.dc, ink, d.rc.l, d.rc.t, d.rc.r, d.rc.b)
		case 1: // a pencil: a slanting bar, thick, with a point to it
			for i := int32(0); i < 22; i++ {
				box(d.dc, ink, d.rc.l+8+i, d.rc.b-14-i, d.rc.l+14+i, d.rc.b-8-i)
			}
		case 2: // a bucket: a pot, and a drop beside it
			box(d.dc, ink, d.rc.l+8, d.rc.t+14, d.rc.l+26, d.rc.t+32)
			box(d.dc, ink, d.rc.l+12, d.rc.t+8, d.rc.l+22, d.rc.t+14)
			box(d.dc, ink, d.rc.l+29, d.rc.t+22, d.rc.l+33, d.rc.t+30)
		case 3: // the letter T
			box(d.dc, ink, d.rc.l+8, d.rc.t+8, d.rc.l+32, d.rc.t+13)
			box(d.dc, ink, d.rc.l+17, d.rc.t+13, d.rc.l+23, d.rc.t+33)
		}
		return 1
	case 0x0002: // WM_DESTROY
		postQuit.Call(0)
	}
	r, _, _ := defProc.Call(hwnd, msg, wp, lp)
	return r
}

func main() {
	runtime.LockOSThread()
	x, y, deaf, mute, size := 760, 540, false, false, 12
	for _, a := range os.Args[1:] {
		if a == "deaf" {
			deaf = true
		} else if a == "mute" {
			mute = true
		} else if strings.HasPrefix(a, "log=") {
			pressed = strings.TrimPrefix(a, "log=")
		} else if n, err := strconv.Atoi(strings.TrimPrefix(a, "print=")); strings.HasPrefix(a, "print=") && err == nil {
			size = n
		} else if xy := strings.Split(strings.TrimPrefix(a, "at="), ","); strings.HasPrefix(a, "at=") && len(xy) == 2 {
			x, _ = strconv.Atoi(xy[0])
			y, _ = strconv.Atoi(xy[1])
		}
	}
	inst, _, _ := modH.Call(0)
	cur, _, _ := loadCur.Call(0, 32512)
	white, _, _ := stock.Call(0)
	var wc [80]byte
	*(*uint32)(unsafe.Pointer(&wc[0])) = 80
	*(*uintptr)(unsafe.Pointer(&wc[8])) = syscall.NewCallback(proc)
	*(*uintptr)(unsafe.Pointer(&wc[24])) = inst
	*(*uintptr)(unsafe.Pointer(&wc[40])) = cur
	*(*uintptr)(unsafe.Pointer(&wc[48])) = white
	*(*uintptr)(unsafe.Pointer(&wc[64])) = u("HuellaPalette")
	regClass.Call(uintptr(unsafe.Pointer(&wc[0])))
	// WS_POPUP | WS_VISIBLE | WS_BORDER; WS_EX_TOPMOST | WS_EX_TOOLWINDOW | WS_EX_NOACTIVATE
	w, _, _ := create.Call(0x00000008|0x00000080|0x08000000, u("HuellaPalette"), u("palette"), 0x80000000|0x10000000|0x00800000, uintptr(x), uintptr(y), 380, 140, 0, 0, inst, 0)
	// the labels: one window of Windows' own, told of every button, that shows itself by a pointer at rest - also over a
	// window that is not the one in front
	icc := [2]uint32{8, 0xFF}
	initCC.Call(uintptr(unsafe.Pointer(&icc)))
	tips, _, _ := create.Call(0x00000008, u("tooltips_class32"), 0, 0x80000000|0x01|0x02, 0x80000000, 0x80000000, 0x80000000, 0x80000000, w, 0, inst, 0)
	// In the print a label has on a real Windows - twelve pixels to the em at 100% - and not the few that Wine, left to
	// itself, gives it: print=n says otherwise.
	if font, _, _ := createFont.Call(uintptr(-size), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 0, 0, u("DejaVu Sans")); font != 0 {
		sendMsg.Call(tips, 0x0030, font, 1) // WM_SETFONT
	}
	for i, th := range things {
		style := uintptr(0x40000000 | 0x10000000 | 0x0B) // WS_CHILD | WS_VISIBLE | BS_OWNERDRAW
		name := th.name
		if th.tool == 4 {
			style = 0x40000000 | 0x10000000 // an ordinary push button
		} else if mute {
			name = "" // drawn, and called nothing
		}
		b, _, _ := create.Call(0, u("BUTTON"), u(name), style, uintptr(th.x), uintptr(th.y), uintptr(th.w), uintptr(th.h), w, uintptr(100+i), inst, 0)
		var ti [64]byte // TOOLINFOW: its size; that the tool is a window, and its messages are to be listened in on; whose; which; the words
		*(*uint32)(unsafe.Pointer(&ti[0])) = 64
		*(*uint32)(unsafe.Pointer(&ti[4])) = 0x0001 | 0x0010
		*(*uintptr)(unsafe.Pointer(&ti[8])) = w
		*(*uintptr)(unsafe.Pointer(&ti[16])) = b
		*(*uintptr)(unsafe.Pointer(&ti[48])) = u(th.tip)
		sendMsg.Call(tips, 0x0432, 0, uintptr(unsafe.Pointer(&ti[0]))) // TTM_ADDTOOLW
	}
	var m [48]byte
	began := time.Now()
	for {
		if deaf && time.Since(began) > 3*time.Second {
			time.Sleep(time.Hour) // drawn, and from here on a program that has stopped answering
			continue
		}
		if deaf {
			if r, _, _ := peekMsg.Call(uintptr(unsafe.Pointer(&m[0])), 0, 0, 0, 1); r == 0 { // PM_REMOVE: nothing waiting
				time.Sleep(10 * time.Millisecond)
				continue
			}
		} else if r, _, _ := getMsg.Call(uintptr(unsafe.Pointer(&m[0])), 0, 0, 0); int32(r) <= 0 {
			return
		}
		translate.Call(uintptr(unsafe.Pointer(&m[0])))
		dispatch.Call(uintptr(unsafe.Pointer(&m[0])))
	}
}
