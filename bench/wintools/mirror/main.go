//go:build windows

// mirror: a window that shows a part of the screen again, at half its size, twenty times a second - as the preview of
// a recording program does, or a screen that is being shared. Whatever is on the screen there is in it, whoever put it
// there. It stands above the other windows and never takes the keyboard; resting the pointer on it brings nothing up.
//
//	mirror.exe from=x,y,w,h at=x,y     the part of the screen to show, and where the window stands
package main

import (
	"os"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

var (
	user32    = syscall.NewLazyDLL("user32.dll")
	gdi32     = syscall.NewLazyDLL("gdi32.dll")
	kernel32  = syscall.NewLazyDLL("kernel32.dll")
	regClass  = user32.NewProc("RegisterClassExW")
	create    = user32.NewProc("CreateWindowExW")
	defProc   = user32.NewProc("DefWindowProcW")
	getMsg    = user32.NewProc("GetMessageW")
	dispatch  = user32.NewProc("DispatchMessageW")
	translate = user32.NewProc("TranslateMessage")
	postQuit  = user32.NewProc("PostQuitMessage")
	loadCur   = user32.NewProc("LoadCursorW")
	setTimer  = user32.NewProc("SetTimer")
	getDC     = user32.NewProc("GetDC")
	releaseDC = user32.NewProc("ReleaseDC")
	stretch   = gdi32.NewProc("StretchBlt")
	setMode   = gdi32.NewProc("SetStretchBltMode")
	setOrg    = gdi32.NewProc("SetBrushOrgEx")
	stock     = gdi32.NewProc("GetStockObject")
	modH      = kernel32.NewProc("GetModuleHandleW")
)

var from = [4]int{0, 0, 400, 200} // the part of the screen that is shown: x, y, wide, high

func u(s string) uintptr { p, _ := syscall.UTF16PtrFromString(s); return uintptr(unsafe.Pointer(p)) }

func proc(hwnd, msg, wp, lp uintptr) uintptr {
	switch msg {
	case 0x0113: // WM_TIMER: the screen as it is now, made smaller the way a preview makes it - every dot of the picture a mean of four
		scr, _, _ := getDC.Call(0)
		dc, _, _ := getDC.Call(hwnd)
		setMode.Call(dc, 4) // HALFTONE
		setOrg.Call(dc, 0, 0, 0)
		stretch.Call(dc, 0, 0, uintptr(from[2]/2), uintptr(from[3]/2), scr, uintptr(from[0]), uintptr(from[1]), uintptr(from[2]), uintptr(from[3]), 0x40CC0020) // SRCCOPY | CAPTUREBLT
		releaseDC.Call(hwnd, dc)
		releaseDC.Call(0, scr)
		return 0
	case 0x0002: // WM_DESTROY
		postQuit.Call(0)
	}
	r, _, _ := defProc.Call(hwnd, msg, wp, lp)
	return r
}

func main() {
	runtime.LockOSThread()
	x, y := 100, 100
	for _, a := range os.Args[1:] {
		if v := strings.Split(strings.TrimPrefix(a, "from="), ","); strings.HasPrefix(a, "from=") && len(v) == 4 {
			for i := range v {
				from[i], _ = strconv.Atoi(v[i])
			}
		} else if v := strings.Split(strings.TrimPrefix(a, "at="), ","); strings.HasPrefix(a, "at=") && len(v) == 2 {
			x, _ = strconv.Atoi(v[0])
			y, _ = strconv.Atoi(v[1])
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
	*(*uintptr)(unsafe.Pointer(&wc[64])) = u("HuellaMirror")
	regClass.Call(uintptr(unsafe.Pointer(&wc[0])))
	// WS_POPUP | WS_VISIBLE, and no border: the window is the picture; WS_EX_TOPMOST | WS_EX_TOOLWINDOW | WS_EX_NOACTIVATE
	w, _, _ := create.Call(0x00000008|0x00000080|0x08000000, u("HuellaMirror"), u("mirror"), 0x80000000|0x10000000, uintptr(x), uintptr(y), uintptr(from[2]/2), uintptr(from[3]/2), 0, 0, inst, 0)
	setTimer.Call(w, 1, 50, 0)
	var m [48]byte
	for {
		if r, _, _ := getMsg.Call(uintptr(unsafe.Pointer(&m[0])), 0, 0, 0); int32(r) <= 0 {
			return
		}
		translate.Call(uintptr(unsafe.Pointer(&m[0])))
		dispatch.Call(uintptr(unsafe.Pointer(&m[0])))
	}
}
