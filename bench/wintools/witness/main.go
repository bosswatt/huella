//go:build windows

// witness: a second program with a hook of its own on the mouse. It writes down every press of a mouse button and every
// turn of the wheel that Windows tells it of - where, how far, and whether a program made it (injected) or a hand did.
// A test reads the file: what HUELLA's hands did, and that HUELLA's own hook let everything through.
package main

import (
	"fmt"
	"os"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	setHook  = user32.NewProc("SetWindowsHookExW")
	nextHook = user32.NewProc("CallNextHookEx")
	getMsg   = user32.NewProc("GetMessageW")
	modH     = kernel32.NewProc("GetModuleHandleW")
	out      *os.File
	t0       = time.Now()
)

type llMouse struct {
	X, Y  int32
	Data  uint32
	Flags uint32
	Time  uint32
	_     uint32
	Extra uintptr
}

var names = map[uintptr]string{0x0201: "ldown", 0x0202: "lup", 0x0204: "rdown", 0x0205: "rup", 0x0207: "mdown", 0x0208: "mup", 0x020A: "wheel", 0x020E: "hwheel"}

func hook(code, wp uintptr, lp *llMouse) uintptr {
	if int32(code) == 0 && lp != nil {
		if n, ok := names[wp]; ok {
			fmt.Fprintf(out, "%s %d %d %d %d %d\n", n, lp.X, lp.Y, int16(lp.Data>>16), lp.Flags&1, time.Since(t0).Milliseconds())
		}
	}
	r, _, _ := nextHook.Call(0, code, wp, uintptr(unsafe.Pointer(lp)))
	return r
}

func main() {
	runtime.LockOSThread()
	var err error
	if out, err = os.OpenFile(os.Args[1], os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644); err != nil {
		panic(err)
	}
	inst, _, _ := modH.Call(0)
	h, _, e := setHook.Call(14, syscall.NewCallback(hook), inst, 0)
	if h == 0 {
		fmt.Fprintf(out, "nohook %v\n", e)
		return
	}
	fmt.Fprintf(out, "ready 0 0 0 0 0\n")
	var msg [48]byte
	for {
		if r, _, _ := getMsg.Call(uintptr(unsafe.Pointer(&msg[0])), 0, 0, 0); int32(r) <= 0 {
			return
		}
	}
}
