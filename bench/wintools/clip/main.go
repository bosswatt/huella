//go:build windows

// clip: puts the print of a file on the clipboard, as a program does when something is copied in it - and leaves it
// there. For LOAD: the halo's 3 takes a list of commands off the clipboard.
package main

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	open     = user32.NewProc("OpenClipboard")
	empty    = user32.NewProc("EmptyClipboard")
	set      = user32.NewProc("SetClipboardData")
	shut     = user32.NewProc("CloseClipboard")
	alloc    = kernel32.NewProc("GlobalAlloc")
	lock     = kernel32.NewProc("GlobalLock")
	unlock   = kernel32.NewProc("GlobalUnlock")
)

func main() {
	b, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	u, _ := syscall.UTF16FromString(string(b))       // with the 0 that ends it
	h, _, _ := alloc.Call(0x0002, uintptr(len(u)*2)) // GMEM_MOVEABLE
	p, _, _ := lock.Call(h)
	if h == 0 || p == 0 {
		fmt.Println("no memory for it")
		os.Exit(1)
	}
	copy(unsafe.Slice((*uint16)(*(*unsafe.Pointer)(unsafe.Pointer(&p))), len(u)), u)
	unlock.Call(h)
	if ok, _, _ := open.Call(0); ok == 0 {
		fmt.Println("the clipboard would not open")
		os.Exit(1)
	}
	empty.Call()
	r, _, _ := set.Call(13, h) // CF_UNICODETEXT: the clipboard has the memory from here on
	shut.Call()
	if r == 0 {
		fmt.Println("the clipboard would not take it")
		os.Exit(1)
	}
}
