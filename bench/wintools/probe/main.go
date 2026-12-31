//go:build windows

// probe: asks Notepad where it stands - which line is at the top of its text, where its text field is on the screen -
// and writes the answer to a file. With "top" it first sends the text back to its first line. With "lines=N" it first
// sets how many lines Windows scrolls for one notch of the wheel - the setting in the mouse's control panel. With
// "at=X,Y;X,Y;..." it asks Windows something else instead: whose window is it at each of those points of the screen -
// the window a click there would go to - and writes one title to a line. With "win=TITLE" it asks after the window of
// that title: where it stands on the screen, and whether it carries the mark by which a window tells the taskbar it is
// no program running full screen.
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

var (
	user32  = syscall.NewLazyDLL("user32.dll")
	find    = user32.NewProc("FindWindowW")
	findEx  = user32.NewProc("FindWindowExW")
	send    = user32.NewProc("SendMessageW")
	getRect = user32.NewProc("GetWindowRect")
	setPos  = user32.NewProc("SetWindowPos")
	setFg   = user32.NewProc("SetForegroundWindow")
	spi     = user32.NewProc("SystemParametersInfoW")
	atPoint = user32.NewProc("WindowFromPoint")
	rootOf  = user32.NewProc("GetAncestor")
	getText = user32.NewProc("GetWindowTextW")
	getProp = user32.NewProc("GetPropW")
)

func u(s string) uintptr { p, _ := syscall.UTF16PtrFromString(s); return uintptr(unsafe.Pointer(p)) }

func main() {
	path, what := os.Args[1], ""
	if len(os.Args) > 2 {
		what = os.Args[2]
	}
	if pts, ok := strings.CutPrefix(what, "at="); ok {
		var out strings.Builder
		for _, p := range strings.Split(pts, ";") {
			xs, ys, _ := strings.Cut(p, ",")
			x, _ := strconv.Atoi(xs)
			y, _ := strconv.Atoi(ys)
			h, _, _ := atPoint.Call(uintptr(uint32(int32(x))) | uintptr(uint32(int32(y)))<<32) // a POINT by value: x in the low half, y in the high
			if root, _, _ := rootOf.Call(h, 2); root != 0 {                                    // GA_ROOT
				h = root
			}
			var buf [256]uint16
			n, _, _ := getText.Call(h, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
			fmt.Fprintf(&out, "%d,%d %s\n", x, y, syscall.UTF16ToString(buf[:min(int(n), len(buf))]))
		}
		os.WriteFile(path, []byte(out.String()), 0644)
		return
	}
	if title, ok := strings.CutPrefix(what, "win="); ok {
		h, _, _ := find.Call(0, u(title))
		var r [4]int32
		var mark uintptr
		if h != 0 {
			getRect.Call(h, uintptr(unsafe.Pointer(&r[0])))
			mark, _, _ = getProp.Call(h, u("NonRudeHWND"))
		}
		os.WriteFile(path, []byte(fmt.Sprintf("window=%d rect=%d,%d,%d,%d nonrude=%d\n", h, r[0], r[1], r[2], r[3], mark)), 0644)
		return
	}
	w, _, _ := find.Call(u("Notepad"), 0)
	var e uintptr
	if w != 0 {
		e, _, _ = findEx.Call(w, 0, u("Edit"), 0)
	}
	if e == 0 {
		os.WriteFile(path, []byte(fmt.Sprintf("none window=%d\n", w)), 0644)
		return
	}
	if n, ok := strings.CutPrefix(what, "lines="); ok {
		v, _ := strconv.Atoi(n)
		spi.Call(0x0069, uintptr(v), 0, 3) // SPI_SETWHEELSCROLLLINES, kept and told to every program
	}
	switch what {
	case "top":
		send.Call(e, 0x0115, 6, 0) // WM_VSCROLL, SB_TOP
	case "place": // the window over most of the screen, and in front
		setPos.Call(w, 0, 40, 40, 1100, 620, 0x0040) // SWP_SHOWWINDOW
		setFg.Call(w)
	}
	first, _, _ := send.Call(e, 0x00CE, 0, 0) // EM_GETFIRSTVISIBLELINE
	lines, _, _ := send.Call(e, 0x00BA, 0, 0) // EM_GETLINECOUNT
	var r [4]int32
	getRect.Call(e, uintptr(unsafe.Pointer(&r[0])))
	var notch uint32
	spi.Call(0x0068, 0, uintptr(unsafe.Pointer(&notch)), 0) // SPI_GETWHEELSCROLLLINES
	os.WriteFile(path, []byte(fmt.Sprintf("ok first=%d lines=%d rect=%d,%d,%d,%d notch=%d\n", first, lines, r[0], r[1], r[2], r[3], notch)), 0644)
}
