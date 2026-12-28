//go:build windows

// names_windows.go - asking Windows what stands at a point of the screen.
//
// Windows keeps, for anything that reads the screen aloud, what every program says its parts are called: that is where
// the names come from (Active Accessibility - oleacc.dll - which on a current Windows also answers for the programs
// that speak the newer UI Automation). The asking goes into the other program and back, and a program that has stopped
// answering would hold up whoever asks. So it is not HUELLA that asks, but a second copy of this same exe, started
// with -names, that does nothing else: it is handed points on its input and answers on its output, a line for a line.
// Should it not answer in time it is stopped, and the program it was asking about is left alone for a while: its
// things keep their numbers and get no names, and the next thing asked after has a new helper. Should nothing answer
// at all, HUELLA leaves the names be for a minute, says so on the page, and goes on without them. HUELLA itself never
// waits on another program.
//
// The helper has no window, takes no input of the user's and sends none: it asks what a thing is called, where it
// lies, and which keys work it. It ends when HUELLA does.
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

var (
	ole32    = syscall.NewLazyDLL("ole32.dll")
	oleaut32 = syscall.NewLazyDLL("oleaut32.dll")
	oleacc   = syscall.NewLazyDLL("oleacc.dll")

	pCoInitializeEx       = ole32.NewProc("CoInitializeEx")
	pSysFreeString        = oleaut32.NewProc("SysFreeString")
	pSysStringLen         = oleaut32.NewProc("SysStringLen")
	pVariantClear         = oleaut32.NewProc("VariantClear")
	pAccessibleFromPoint  = oleacc.NewProc("AccessibleObjectFromPoint")
	pGetLastInputInfo     = user32.NewProc("GetLastInputInfo")
	pGetWindowThreadProcI = user32.NewProc("GetWindowThreadProcessId")
)

// a count that goes up whenever anything is pressed, typed, turned or moved: Windows' own time of the last of them
func lastInput() uint32 {
	var li struct{ size, tick uint32 }
	li.size = uint32(unsafe.Sizeof(li))
	pGetLastInputInfo.Call(uintptr(unsafe.Pointer(&li)))
	return li.tick
}

/* ---------------------------------------------------------------- HUELLA's side: the helper, and what is asked of it ---------------------------------------------------------------- */

const (
	nameStrikes = 3                // this many askings in a row that came to nothing, and the names are left be
	nameRest    = 60 * time.Second // for this long: then it is tried again
	nameDeaf    = 30 * time.Second // a program that did not answer is not asked again for this long
)

var namer struct {
	sync.Mutex
	cmd     *exec.Cmd
	in      io.WriteCloser
	lines   chan string // what the helper answers, a line at a time; closed when it has ended
	fresh   bool        // just started: its first answer is given longer
	strikes int
	until   time.Time            // not to be asked before then
	why     string               // and why not
	deaf    map[uint32]time.Time // the programs that did not answer, by the number Windows knows each by, and until when each is left alone
}

// whose window is at a point: the number of its program - 0 where there is no saying
func pidAt(x, y int) uint32 {
	hwnd, _, _ := pWindowFromPoint.Call(uintptr(uint32(x)) | uintptr(uint32(y))<<32)
	if hwnd == 0 {
		return 0
	}
	var pid uint32
	pGetWindowThreadProcI.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	return pid
}

func namerStop() {
	if namer.cmd != nil {
		namer.in.Close()
		namer.cmd.Process.Kill()
		go namer.cmd.Wait()
		namer.cmd, namer.in, namer.lines = nil, nil, nil
	}
}

func namerStart() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, "-names", strconv.Itoa(os.Getpid()))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	lines := make(chan string, 4)
	go func() {
		rd := bufio.NewReader(out)
		for {
			s, err := rd.ReadString('\n')
			if err != nil {
				close(lines)
				return
			}
			lines <- strings.TrimRight(s, "\r\n")
		}
	}()
	namer.cmd, namer.in, namer.lines, namer.fresh = cmd, in, lines, true
	return nil
}

// What stands at a point of the screen, as the program it belongs to tells Windows. An error only where the asking
// itself came to nothing; a thing with no name is no error.
func nameAt(x, y int) (named, error) {
	namer.Lock()
	defer namer.Unlock()
	now := time.Now()
	if now.Before(namer.until) {
		return named{}, errors.New(namer.why)
	}
	pid := pidAt(x, y)
	if pid == uint32(os.Getpid()) {
		return named{}, nil // one of HUELLA's own windows
	}
	if until, ok := namer.deaf[pid]; ok {
		if now.Before(until) {
			return named{}, nil // a program that did not answer a moment ago: it is not asked, and its things go without names
		}
		delete(namer.deaf, pid)
	}
	fail := func(why string) (named, error) {
		namerStop()
		if namer.strikes++; namer.strikes >= nameStrikes {
			namer.strikes, namer.until, namer.why = 0, now.Add(nameRest), why
		}
		return named{}, errors.New(why)
	}
	if namer.cmd == nil {
		if err := namerStart(); err != nil {
			return fail("the helper that asks Windows could not be started (" + err.Error() + ")")
		}
	}
	if _, err := fmt.Fprintf(namer.in, "%d %d\n", x, y); err != nil {
		return fail("the helper that asks Windows has stopped")
	}
	wait := nameWait
	if namer.fresh {
		wait, namer.fresh = 4*nameWait, false // a program takes a moment to start
	}
	select {
	case line, ok := <-namer.lines:
		if !ok {
			return fail("the helper that asks Windows has stopped")
		}
		f := strings.SplitN(line, "\t", 8)
		if f[0] == "bad" && len(f) > 1 {
			return fail(f[1])
		}
		namer.strikes = 0
		if f[0] != "ok" || len(f) < 8 {
			return named{}, nil // nothing there that has a name
		}
		var n named
		for i := range n.Rect {
			n.Rect[i], _ = strconv.Atoi(f[1+i])
		}
		n.Role, _ = strconv.Atoi(f[5])
		n.Keys, n.Name = f[6], f[7]
		return n, nil
	case <-time.After(wait):
		// Whatever was asked has not answered: a program that has stopped, most likely. The helper is waiting on it
		// and will wait for good, so the helper goes. The program is left alone for a while - a thing of its has no
		// name, that is all - and only if this happens whatever is asked is it Windows that is not answering.
		if namer.strikes+1 >= nameStrikes || pid == 0 {
			return fail("Windows did not say in time what stands on the screen")
		}
		namerStop()
		namer.strikes++
		if namer.deaf == nil {
			namer.deaf = map[uint32]time.Time{}
		}
		namer.deaf[pid] = time.Now().Add(nameDeaf)
		log.Printf("  overlay: a program on the screen did not say in time what its parts are called     it is not asked again for %d seconds, and its things keep their numbers", nameDeaf/time.Second)
		return named{}, nil
	}
}

/* ---------------------------------------------------------------- the helper's side ---------------------------------------------------------------- */

type comObject struct{ vt *[32]uintptr }

//go:uintptrescapes
func (c *comObject) call(i int, a ...uintptr) uintptr {
	r, _, _ := syscall.SyscallN(c.vt[i], append([]uintptr{uintptr(unsafe.Pointer(c))}, a...)...)
	return r
}

type comVariant struct {
	vt  uint16
	_   [3]uint16
	val uint64
	_   uint64
}

type comGUID struct {
	a    uint32
	b, c uint16
	d    [8]byte
}

var iidAccessible = comGUID{0x618736e0, 0x3c3d, 0x11cf, [8]byte{0x81, 0x0c, 0x00, 0xaa, 0x00, 0x38, 0x9b, 0x71}}

// IAccessible, by the place of each call in its table
const (
	accRelease  = 2
	accParent   = 7
	accName     = 10
	accDescribe = 12
	accRole     = 13
	accKeys     = 17
	accLocation = 22
)

// one of the things an accessible object says of itself, or of one of its parts, in words
func accText(acc *comObject, i int, child comVariant) string {
	var b *uint16
	v := child
	if hr := acc.call(i, uintptr(unsafe.Pointer(&v)), uintptr(unsafe.Pointer(&b))); int32(hr) < 0 || b == nil {
		return ""
	}
	n, _, _ := pSysStringLen.Call(uintptr(unsafe.Pointer(b)))
	s := syscall.UTF16ToString(unsafe.Slice(b, min(n, 4096)))
	pSysFreeString.Call(uintptr(unsafe.Pointer(b)))
	return strings.Join(strings.Fields(s), " ") // one line, whatever it was
}

// What stands at a point: the thing itself or, where that has no name, the nearest thing it is part of that has one -
// the picture on a button has none; the button has.
func accAt(x, y int, self uint32) string {
	if hwnd, _, _ := pWindowFromPoint.Call(uintptr(uint32(x)) | uintptr(uint32(y))<<32); hwnd != 0 {
		var pid uint32
		pGetWindowThreadProcI.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
		if pid == self || pid == uint32(os.Getpid()) {
			return "no" // one of HUELLA's own windows: it is not asked what it is
		}
	}
	var acc *comObject
	var child comVariant
	if hr, _, _ := pAccessibleFromPoint.Call(uintptr(uint32(x))|uintptr(uint32(y))<<32, uintptr(unsafe.Pointer(&acc)), uintptr(unsafe.Pointer(&child))); int32(hr) < 0 || acc == nil {
		return "no"
	}
	if child.vt != 3 { // not a plain number: nothing this knows how to ask about
		pVariantClear.Call(uintptr(unsafe.Pointer(&child)))
		child = comVariant{vt: 3}
	}
	out := "no"
	for depth := 0; acc != nil && depth < 4; depth++ {
		name := accText(acc, accName, child)
		if name == "" {
			name = accText(acc, accDescribe, child)
		}
		if name != "" {
			var l, t, w, h int32
			v := child
			hr := acc.call(accLocation, uintptr(unsafe.Pointer(&l)), uintptr(unsafe.Pointer(&t)), uintptr(unsafe.Pointer(&w)), uintptr(unsafe.Pointer(&h)), uintptr(unsafe.Pointer(&v)))
			var role comVariant
			v = child
			acc.call(accRole, uintptr(unsafe.Pointer(&v)), uintptr(unsafe.Pointer(&role)))
			kind := 0
			if role.vt == 3 {
				kind = int(int32(role.val))
			}
			pVariantClear.Call(uintptr(unsafe.Pointer(&role)))
			if int32(hr) >= 0 && w > 0 && h > 0 {
				out = fmt.Sprintf("ok\t%d\t%d\t%d\t%d\t%d\t%s\t%s", l, t, w, h, kind, accText(acc, accKeys, child), name)
			}
			break
		}
		var up *comObject
		if int32(child.val) != 0 { // one of its parts was asked about: the thing itself is next
			up, acc = acc, nil
		} else {
			var disp *comObject
			if hr := acc.call(accParent, uintptr(unsafe.Pointer(&disp))); int32(hr) >= 0 && disp != nil {
				disp.call(0, uintptr(unsafe.Pointer(&iidAccessible)), uintptr(unsafe.Pointer(&up)))
				disp.call(accRelease)
			}
		}
		if acc != nil {
			acc.call(accRelease)
		}
		acc, child = up, comVariant{vt: 3}
	}
	if acc != nil {
		acc.call(accRelease)
	}
	return out
}

// The helper: this exe, started by HUELLA with -names and HUELLA's own number. Points come in on its input, "x y" to
// the line; for each it answers a line. It ends when its input does - when HUELLA has gone, or has done with it.
func nameServe() {
	runtime.LockOSThread()
	self := uint64(0)
	if len(os.Args) > 2 {
		self, _ = strconv.ParseUint(os.Args[2], 10, 32)
	}
	asks := make(chan [2]int, 16)
	go func() { // the reading is apart from the asking: when the input ends, the helper ends, whatever it is waiting on
		in := bufio.NewReader(os.Stdin)
		for {
			s, err := in.ReadString('\n')
			if err != nil {
				os.Exit(0)
			}
			var x, y int
			if n, _ := fmt.Sscanf(strings.TrimSpace(s), "%d %d", &x, &y); n == 2 {
				asks <- [2]int{x, y}
			} else {
				asks <- [2]int{-1 << 30, 0}
			}
		}
	}()
	out := bufio.NewWriter(os.Stdout)
	why := ""
	if hr, _, _ := pCoInitializeEx.Call(0, 0); int32(hr) < 0 { // COINIT_MULTITHREADED: nothing here has a window to keep answering for
		why = fmt.Sprintf("this Windows would not let the helper ask (CoInitializeEx %#x)", uint32(hr))
	} else if err := pAccessibleFromPoint.Find(); err != nil {
		why = "this Windows has no way of asking a program what its parts are called (" + err.Error() + ")"
	}
	for a := range asks {
		switch {
		case why != "":
			fmt.Fprintf(out, "bad\t%s\n", why)
		case a[0] == -1<<30:
			fmt.Fprintln(out, "no")
		default:
			fmt.Fprintln(out, accAt(a[0], a[1], uint32(self)))
		}
		out.Flush()
	}
}
