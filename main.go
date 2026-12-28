// HUELLA r21 - a macro recorder that keeps WHAT each click landed on as well as WHERE, what was typed in between,
// every turn of the wheel, and - where a click travelled before it let go - what it took in. While a recording is on
// nothing the mouse or the keyboard does is left out. On a run it says where it is on a bar of its own, and when a step
// cannot be done it asks instead of stopping. And, switched on from the page, it draws what its reader makes of the
// screen on the screen itself: a box round every zone, and the x,y of its middle - for whoever, or whatever, looks at
// this screen next (overlay.go).
//
// One static program, four jobs:
//
//	camera  the primary screen, about ten times a second while recording or playing.
//	        A screen that has not changed is not a new frame, so nothing is read twice.
//	ears    the mouse buttons - left, right and the wheel pressed down - Esc and, while recording, the whole
//	        keyboard, polled; and, while recording, the wheel turning, which Windows only tells of as it happens.
//	        Each click and each turn of the wheel is tied to the last frame taken BEFORE it. What is typed between
//	        two of them is kept as one step. A left press that travels before it lets go is a selection: both of its
//	        ends are kept. Every click is a click of its own: two in quick succession are two steps.
//	hands   SendInput, mouse, wheel and keys, and only while a run is on.
//	page    http://127.0.0.1:9191 - CADENA LINCE r3 exactly as it stands, plus huella.js, which has LINCE read
//	        the frames and answer one question per click or turn of the wheel: was that a zone I recognise? For a
//	        selection it answers one more: what print lies between the two ends?
//
// A recording and a run can be started on the page, and begin at once. Up to r28 each began after a wait set on the
// page, time to put the right window in front; since r29 the halo is there to ask on, in the window that is meant,
// and nothing waits unless whoever asks says so (/api/set, or delay= on the asking). While a recording or a run is on
// - a wait before it included - the function keys F1 to F11 are this program's own: Windows hands them to it and to
// no other program, and any one of them ends the recording or stops the run. The rest of the time they are ordinary
// keys that this program does not look at.
// Nothing else on the mouse or the keyboard is ever this program's own: a click of the wheel is a click.
//
// A turn of the wheel is a step: where the cursor stood, what stood under it, which way the wheel went and how far -
// and how far that took the page, which the wheel cannot say and the camera can: when a page scrolls, what was on the
// screen is still there a whole number of pixels higher or lower, and that number is read off the frames (scroll.go).
// Moves of the wheel that follow one another closely, all one way, over one spot, are one step, and so is a move that
// comes while the page is still on its way from the last; a pause, a change of direction or a cursor that has moved
// off begins another. On a run the hands turn the wheel over the same point until the page has gone as far as it went
// in the recording: on, if a notch is worth less that day or the page was not there yet; back, if it is worth more.
// The run says what came of each turn. A turn is not aimed at a thing, and never holds a run.
//
// A note can be written on any step, on the page, once the recording is done. Nothing asks for one while it is on.
//
// A run says where it is. While one is on, a bar of this program's own stands along the bottom of the screen: the
// wait before the start, the step in hand and what it is, how the run ended. It never takes the keyboard, and it
// gets out of the way when the hands have to click where it stands. RESTART on it begins the run again at its first
// step. MOVE sends it to the other edge of the screen; two quick clicks of the right button during a run, and the
// next left click says where it is to stand instead.
//
// A step that cannot be done holds the run instead of stopping it. The bar - and the page - then ask: LOOK AGAIN
// (the step is looked for once more), NEXT STEP (the run goes on with the one after it) or STOP. Where the step is a
// click, there is a fourth answer and it needs no button: the user clicks. The next click with that step's button is
// taken for the step - nothing about the step is changed - and the run goes on. While a run is held the keyboard is
// the user's, the function keys and Esc included. Since the user's hand may still be on the mouse when the run goes
// on, the hands' press and release each carry the pixel they are meant for: a click lands where it was aimed, not
// where the cursor has been taken to in the moment between.
//
// And it has controls of its own on the screen: the halo (halo.go). The pointer put in a corner of the screen - any
// of the four - brings up a ring round the pointer with a few keys written on it, and goes where the pointer goes. Clicks go through it. While it is up the keyboard is its own: a key
// that is on it does what it says, any other key puts it away, and neither goes to the program in front or into a
// macro.
//
// Since r28 those keys are the four moves the program is worked in (kit.go): SCOPE, which looks one window over and
// leaves a legend of every thing in it that has a name; LOCK, which records one thing shown to the program as a
// routine of its own, each click held against the legend; LOAD, which takes in a list of commands a chat wrote from
// the legend and the routines; and SEND, which runs such a list with nothing read and nothing looked for. The macro,
// its recorder and its player are as they were, on the page; so is the overlay, which is there now for looking into
// what the reader makes of a screen.
//
// Build:  CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o huella-r21.exe .
// No dependencies beyond the Go standard library. Listens on 127.0.0.1 only.
package main

import (
	"bytes"
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	rev        = "r30"
	basePort   = 9191
	pageMark   = "HUELLA" // the page puts this in its window title: a click on that window is not part of the macro
	camPeriod  = 100 * time.Millisecond
	pollPeriod = 4 * time.Millisecond
	macroName  = "huella-macro.json"
	keyMin     = 10                    // ms: the hands never make two moves on the keyboard closer together than this
	idleMax    = 1500                  // ms: a pause in the typing with no key down is replayed no longer than this
	frameLead  = 30 * time.Millisecond // a frame younger than this when a press is heard may already show what the press did
	noteMax    = 2000                  // characters: a note is kept no longer than this,
	selMax     = 4000                  // nor the print a selection took in
	waitDef    = 0                     // ms: the wait between RECORD or PLAY being pressed and its start. None, since r29: the halo is there to ask on, in the window that is meant
	waitMax    = 5000                  // and the longest that whoever asks can have instead (/api/set). Nothing on the page sets one any more
	gateFind   = "NOT FOUND"           // why a run is held, as the page says it: a click or a selection that is not on the screen

	vkLButton = 0x01
	vkRButton = 0x02
	vkMButton = 0x04 // the wheel, pressed down: a click like the other two, and part of the macro like them
	vkStop    = 0x1B // Esc  stops a run, and SCOPE (while recording it is a key like any other)
	vkRowLo   = 0x70 // F1   the row: while a recording or a run is on, any one of F1 to F11 ends it,
	vkRowHi   = 0x7A // F11  and they are never part of a macro. F12 is the debugger's: nobody can take it.
)

// a key of the row
func inRow(vk int) bool { return vk >= vkRowLo && vk <= vkRowHi }

//go:embed cadena-lince-r3.html
var linceHTML []byte

//go:embed huella.js
var harnessJS []byte

// Step is one move of the macro. A click: WHERE it landed, and WHAT stood there as LINCE read it; Button is left, right
// or middle - the wheel pressed down. A selection: a left click that travelled before it let go - where it let go (To)
// and the print between its two ends (Sel). A turn of the wheel, where Wheel is set: where the cursor stood, what stood
// under it, and how far the wheel went. Or, where Keys is set, what was typed between two of those. Count is 1 for
// every click: two in quick succession are two steps. Only the right button can still count 2. Note is what the user
// wrote about the step, on the page, once the recording was done.
type Step struct {
	ID     int             `json:"id"`
	Gap    int64           `json:"gap"` // ms since the step before it (or since RECORD)
	X      int             `json:"x"`
	Y      int             `json:"y"`
	Button string          `json:"button"`
	Count  int             `json:"count"`
	Mods   []string        `json:"mods,omitempty"` // win, ctrl, alt, shift: held down for the click, or while the wheel turned
	Screen [2]int          `json:"screen"`
	Win    string          `json:"win,omitempty"`
	Read   bool            `json:"read"`            // LINCE has had its look at this click
	What   json.RawMessage `json:"what,omitempty"`  // filled in by the page
	Alt    json.RawMessage `json:"alt,omitempty"`   // a second way to find the same thing
	To     *End            `json:"to,omitempty"`    // a selection: where the button came up
	Sel    string          `json:"sel,omitempty"`   // a selection: the print between its two ends, filled in by the page
	Wheel  *Wheel          `json:"wheel,omitempty"` // a turn of the wheel: how far it went
	Note   string          `json:"note,omitempty"`  // what the user wrote about this step
	Keys   []Key           `json:"keys,omitempty"`  // a typed step: every press, in order

	t0   time.Time // a typed step being recorded: when it began
	path [][2]int  // a selection made while a routine was being locked: the way the pointer went, end to end (kit.go)
}

// Wheel is one turn of the mouse wheel: moves of it that came close together, all one way, over one spot.
type Wheel struct {
	DY int   `json:"dy"`           // how far it went in all, 120 to a notch: minus is toward the user - down the page - plus away from them
	DX int   `json:"dx,omitempty"` // the same for a wheel that tilts or turns sideways: plus is to the right
	N  int   `json:"n"`            // how many moves of the wheel it came in
	Ms int64 `json:"ms"`           // from the first of them to the last
	Px *int  `json:"px,omitempty"` // how far the page under the cursor went for it, in pixels of the screen, as the camera measured it: 0 where it stood still. Left out where that could not be measured

	blind bool // some part of the turn could not be measured: what was measured of the rest is no use
}

// End is the far end of a selection: where the button came up, and what stood there.
type End struct {
	X    int             `json:"x"`
	Y    int             `json:"y"`
	Ms   int64           `json:"ms"`             // the button was down this long
	Read bool            `json:"read"`           // LINCE has had its look at this end
	What json.RawMessage `json:"what,omitempty"` // as for a click
	Alt  json.RawMessage `json:"alt,omitempty"`
}

// Key is one press of one key.
type Key struct {
	VK int    `json:"vk"`          // the Windows virtual-key code: what the hands press
	K  string `json:"k"`           // its name, for reading
	T  int64  `json:"t"`           // went down this many ms after the step began
	Ms int64  `json:"ms"`          // and stayed down this long
	N  int    `json:"n,omitempty"` // held until the keyboard repeated it: how many times it went down

	at   time.Time // while recording: when it went down,
	open bool      // that it is still down,
	lone bool      // and, for a modifier, that no key has been pressed under it yet
}

// A typed step, a turn of the wheel and a click do not share a shape on disk: each carries only what it means.
func (s Step) MarshalJSON() ([]byte, error) {
	if s.Wheel != nil {
		return plainJSON(struct {
			ID     int             `json:"id"`
			Gap    int64           `json:"gap"`
			X      int             `json:"x"`
			Y      int             `json:"y"`
			Mods   []string        `json:"mods,omitempty"`
			Screen [2]int          `json:"screen"`
			Win    string          `json:"win,omitempty"`
			Wheel  *Wheel          `json:"wheel"`
			Read   bool            `json:"read"`
			What   json.RawMessage `json:"what,omitempty"`
			Alt    json.RawMessage `json:"alt,omitempty"`
			Note   string          `json:"note,omitempty"`
		}{s.ID, s.Gap, s.X, s.Y, s.Mods, s.Screen, s.Win, s.Wheel, s.Read, s.What, s.Alt, s.Note}, ""), nil
	}
	if s.Keys == nil {
		type plain Step // the same fields, without this method
		return plainJSON(plain(s), ""), nil
	}
	return plainJSON(struct {
		ID    int    `json:"id"`
		Gap   int64  `json:"gap"`
		Win   string `json:"win,omitempty"`
		Typed string `json:"typed"`
		Note  string `json:"note,omitempty"`
		Keys  []Key  `json:"keys"`
	}{s.ID, s.Gap, s.Win, reads(s.Keys), s.Note, s.Keys}, ""), nil
}

// JSON as a person would write it: a < > or & that was typed, or read off the screen, stays itself
func plainJSON(v any, indent string) []byte {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	e.SetIndent("", indent)
	e.Encode(v)
	return bytes.TrimRight(b.Bytes(), "\n")
}

/* ---------------------------------------------------------------- the keys by name ---------------------------------------------------------------- */

// Shift, Ctrl, Alt and Win, each by its left and right key, in the order a chord is written.
var mods = []struct {
	name string
	l, r int
}{{"win", 0x5B, 0x5C}, {"ctrl", 0xA2, 0xA3}, {"alt", 0xA4, 0xA5}, {"shift", 0xA0, 0xA1}}

func modOf(vk int) string {
	for _, p := range mods {
		if vk == p.l || vk == p.r {
			return p.name
		}
	}
	return ""
}

var keyNames = map[int]string{
	0x08: "BACKSPACE", 0x09: "TAB", 0x0C: "CLEAR", 0x0D: "ENTER", 0x13: "PAUSE", 0x14: "CAPS LOCK", 0x1B: "ESC", 0x20: "SPACE",
	0x21: "PAGE UP", 0x22: "PAGE DOWN", 0x23: "END", 0x24: "HOME", 0x25: "LEFT", 0x26: "UP", 0x27: "RIGHT", 0x28: "DOWN",
	0x2C: "PRINT SCREEN", 0x2D: "INSERT", 0x2E: "DELETE", 0x5B: "WIN", 0x5C: "WIN", 0x5D: "MENU",
	0x6A: "NUM *", 0x6B: "NUM +", 0x6D: "NUM -", 0x6E: "NUM .", 0x6F: "NUM /", 0x90: "NUM LOCK", 0x91: "SCROLL LOCK",
	0xA0: "SHIFT", 0xA1: "SHIFT", 0xA2: "CTRL", 0xA3: "CTRL", 0xA4: "ALT", 0xA5: "ALT",
	0xAD: "MUTE", 0xAE: "VOLUME DOWN", 0xAF: "VOLUME UP", 0xB0: "NEXT TRACK", 0xB1: "PREVIOUS TRACK", 0xB2: "MEDIA STOP", 0xB3: "PLAY/PAUSE",
}

// what each key prints on a US keyboard: plain, then under Shift
var usKeys = map[int]string{
	0x20: "  ", '0': "0)", '1': "1!", '2': "2@", '3': "3#", '4': "4$", '5': "5%", '6': "6^", '7': "7&", '8': "8*", '9': "9(",
	0x6A: "**", 0x6B: "++", 0x6D: "--", 0x6E: "..", 0x6F: "//",
	0xBA: ";:", 0xBB: "=+", 0xBC: ",<", 0xBD: "-_", 0xBE: ".>", 0xBF: "/?", 0xC0: "`~", 0xDB: "[{", 0xDC: "\\|", 0xDD: "]}", 0xDE: "'\"",
}

func usPrint(vk int, shift bool) string {
	switch {
	case vk >= 'A' && vk <= 'Z':
		if shift {
			return string(rune(vk))
		}
		return string(rune(vk + 32))
	case vk >= 0x60 && vk <= 0x69:
		return string(rune('0' + vk - 0x60))
	}
	if p, ok := usKeys[vk]; ok {
		if shift {
			return p[1:]
		}
		return p[:1]
	}
	return ""
}

func keyName(vk int) string {
	switch {
	case vk >= '0' && vk <= '9' || vk >= 'A' && vk <= 'Z':
		return string(rune(vk))
	case vk >= 0x60 && vk <= 0x69:
		return "NUM " + string(rune('0'+vk-0x60))
	case vk >= 0x70 && vk <= 0x87:
		return "F" + strconv.Itoa(vk-0x6F)
	}
	if n, ok := keyNames[vk]; ok {
		return n
	}
	if p, ok := usKeys[vk]; ok {
		return p[:1]
	}
	return fmt.Sprintf("VK %02X", vk)
}

// How a typed step reads: print as print, any other key by its name in brackets, a key pressed under Ctrl, Alt or Win
// as the chord. The signs are those of a US keyboard. This is for reading only: the replay goes by the keys.
func reads(keys []Key) string {
	type tok struct {
		s   string
		n   int
		key bool
	}
	var ts []tok
	put := func(s string, n int, key bool) {
		if l := len(ts) - 1; l >= 0 && ts[l].key == key && (!key || ts[l].s == s) {
			if key {
				ts[l].n += n
			} else {
				ts[l].s += strings.Repeat(s, n)
			}
			return
		}
		if !key {
			s, n = strings.Repeat(s, n), 1
		}
		ts = append(ts, tok{s, n, key})
	}
	end := func(k Key) int64 { // a key that is still down covers whatever comes
		if k.open {
			return math.MaxInt64
		}
		return k.T + k.Ms
	}
	for i, k := range keys {
		n := max(k.N, 1)
		if modOf(k.VK) != "" { // a modifier nothing was pressed under is a key in its own right
			alone := true
			for _, o := range keys {
				if modOf(o.VK) == "" && k.T <= o.T && o.T < end(k) {
					alone = false
				}
			}
			if alone {
				put(k.K, 1, true)
			}
			continue
		}
		under := map[string]bool{}
		for j, m := range keys {
			if j != i && modOf(m.VK) != "" && m.T <= k.T && k.T < end(m) {
				under[modOf(m.VK)] = true
			}
		}
		if c := usPrint(k.VK, under["shift"]); c != "" && !under["win"] && !under["ctrl"] && !under["alt"] {
			put(c, n, false)
			continue
		}
		chord := ""
		for _, p := range mods {
			if under[p.name] {
				chord += strings.ToUpper(p.name) + "+"
			}
		}
		put(chord+k.K, n, true)
	}
	var out []string
	for _, t := range ts {
		if !t.key && strings.Trim(t.s, " ") == "" { // nothing but spaces would not show
			t = tok{"SPACE", len(t.s), true}
		}
		switch {
		case !t.key:
			out = append(out, t.s)
		case t.n > 1:
			out = append(out, "["+t.s+" ×"+strconv.Itoa(t.n)+"]")
		default:
			out = append(out, "["+t.s+"]")
		}
	}
	return strings.Join(out, " ")
}

type macro struct {
	Tool  string `json:"tool"`
	Rev   string `json:"rev"`
	Note  string `json:"note"`
	Steps []Step `json:"steps"`
}

type frame struct {
	id   int64
	w, h int
	px   []byte    // BGRA, top row first, as GDI hands it over
	at   time.Time // when the camera set about taking it
}

type click struct {
	step int
	f    *frame
	to   bool // the question is about the far end of a selection, and the print between its two ends
}

// A mouse button that went down as part of the macro and has not come up yet.
type grip struct {
	step int
	x, y int
	at   time.Time
	f    *frame      // what was on the screen before it went down
	path [][2]int    // while a routine is being locked: where the pointer has been since
	seen []time.Time // and when the ears saw it at each of those places
}

// While a routine is being locked and the left button is down, the ears say where the pointer is each time they look:
// a stroke that bends is kept as it was drawn, not as the line between its two ends.
func lockTrailLocked(x, y int, at time.Time) {
	g := grips["left"]
	if g == nil || !lock.on || mode != "rec" {
		return
	}
	if n := len(g.path); n < 8000 && (n == 0 || g.path[n-1] != [2]int{x, y}) {
		g.path, g.seen = append(g.path, [2]int{x, y}), append(g.seen, at)
	}
}

// How long the platform's word on a button is good for: the ears look within thousandths of a second of it.
const spotFresh = 2 * time.Second

// The six things the platform may have heard of the buttons of the mouse: each of the three going down, and coming up.
func spotIndex(button string, down bool) (int, bool) {
	i, ok := map[string]int{"left": 0, "right": 2, "middle": 4}[button]
	if !down {
		i++
	}
	return i, ok
}

// Where a button of the mouse went down, or came up - and, where it is known, when. The ears look every few
// thousandths of a second, and at the look that finds a button changed the pointer may be somewhere else already: a
// hand that lets go at the end of a quick stroke is on its way to the next thing, and a program that was kept waiting
// a tenth of a second finds it a hand's breadth off. So where the platform has heard the button itself - on Windows
// the hook that is on for as long as a recording is - the place is the one it heard. Where it has not, the place is
// where the pointer is now, as it was for every press up to r29, and no moment is given.
func buttonAt(button string, down bool) (int, int, time.Time) {
	if x, y, at, ok := buttonSpot(button, down); ok {
		spotsHeard.Add(1)
		return x, y, at
	}
	if recOn.Load() {
		spotsLate.Add(1)
	}
	x, y := cursorPos()
	return x, y, time.Time{}
}

// How many times, since the program started, a button of the mouse was placed by what the platform heard of it - and
// how many times, with a recording on, by where the pointer had got to. The page is handed both: on a machine where
// the first stays at nought the hook says nothing of the buttons, and a recording is as exact as r29 made it.
var spotsHeard, spotsLate atomic.Int64

var (
	mu        sync.Mutex
	mode      = "idle" // idle | rec | play
	seq       int64    // counts every change the page should know about
	changed   = make(chan struct{})
	steps     []Step
	nextID    = 1
	recMark   time.Time // the last recorded click, or RECORD itself
	lastDown  time.Time
	pending   []click              // clicks whose frame the page has not answered yet
	typing    int                  // the id of the step the keyboard is writing into; 0 when the next key begins a new one
	fromPage  bool                 // Ctrl, Alt or Win went down on this program's own page and has not come up since
	ownEsc    time.Time            // until then, an Esc the ears hear is the hands' own: part of the macro, not a stop
	armUntil  time.Time            // a recording asked for with a wait begins then: nothing before it is part of the macro
	rowOn     bool                 // the row is this program's own right now,
	rowEver   bool                 // has been at least once,
	rowMissed []string             // and these of its keys could not be taken the last time: another program has them
	grips     = map[string]*grip{} // the mouse buttons the macro saw go down and has not seen come up, by name
	rolling   int                  // the wheel step that is still being added to; 0 when the next move of the wheel begins a new one
	rollFrom  time.Time            // when the first move of that step was heard,
	rollLast  time.Time            // and the latest
	rollDirty bool                 // it has grown since the page was last told,
	rollTold  time.Time            // which was then
	modsNow   []string             // while a recording is on: the modifier keys that are down, as the ears last saw them
	wheelOn   bool                 // the platform side is listening to the wheel
	wheelErr  string               // why it cannot, when it cannot
	recOn     atomic.Bool          // a recording is on - the wait before it included. Kept apart from mode so that it can be read without waiting
	latest    *frame
	before    *frame    // the frame latest took the place of
	camLooked time.Time // when the camera last looked at the screen, whether or not it had changed
	camClean  time.Time // and when it last did so with none of the overlay's marks left in its picture
	owed      struct {  // on a run: what the last turn of the wheel left the page short of, or over, where it should be
		on    bool
		x, y  int     // where that turn was made
		by    int     // pixels, minus up the screen
		worth float64 // and what one unit of the wheel was worth, in pixels of page, the last time a turn on this run could tell
	}
	frameSeq   int64
	served     []int64 // the last frames sent to the page whole: it still holds what it read off them
	active     string  // the one page that is served
	known      = map[string]bool{}
	playTok    int
	playDelay  int
	playFrom   time.Time             // a run asked for with a wait begins then
	runAt      runPlace              // where the run in hand is, as the page last said
	ansSeq     int                   // counts the answers given to a held run,
	ansWhat    string                // and this was the last of them: "again" or "skip"
	barSide    int                   // where the bar stands: 0 along the bottom of the screen, 1 along the top
	barUntil   time.Time             // after a run the bar stays up until then
	barRect    [4]int                // where the platform side has it - x, y, wide, high - and all zero while it is not up
	barKeysAt  map[string][4]int     // its buttons, the same way
	barSeen    bool                  // the camera cannot be kept from seeing it
	barErr     string                // why the platform side could not put it up, when it could not
	barPlaced  bool                  // the user has said where the bar is to stand,
	barSpot    [2]int                // and this is the point: its middle goes there, as near as the screen allows
	barWas     [4]int                // where the bar stood before it last moved or went,
	barWasTill time.Time             // and until when a press heard there is still a press on the bar
	recWait    = waitDef             // ms between RECORD being pressed and the recording's start: none, unless one is asked for (/api/set)
	playWait   = waitDef             // the same for a run, however it is asked for: PLAY on the page, RESTART on the bar
	handsOn    int                   // the hands are in the middle of a click or a selection,
	handsBtn   string                // with this button,
	handsTill  time.Time             // and until then a press of it that the ears hear is still theirs
	userDown   = map[string]*press{} // while a run is on: the mouse buttons the user has down
	rightAt    time.Time             // while a run is on: when the user last pressed the right button,
	rightXY    [2]int                // and where
	primeTill  time.Time             // until then the user's next left click places the bar
	heldAt     time.Time             // when the run in hand was last held
	heardHands int                   // presses of a mouse button the ears took for the hands' own since the run in hand began,
	heardUser  int                   // and for the user's, at work on the screen
	lastRun    = map[string]any{}
	token      string
	port       int
	indexPage  []byte
	camState   = "off" // off | ok | no picture
)

func wakeLocked()  { close(changed); changed = make(chan struct{}) }
func touchLocked() { seq++; wakeLocked() }

func setModeLocked(m, why string) {
	if mode == m {
		return
	}
	prev := mode
	mode = m
	recOn.Store(m == "rec")
	if m != "idle" {
		latest, before = nil, nil // a frame from an earlier session is not this screen
		barUntil = time.Time{}    // and the bar has said its piece about the run before
	}
	if m == "rec" {
		recMark, typing, fromPage = time.Now(), 0, false
		rolling, rollDirty, modsNow = 0, false, nil
	}
	if prev == "rec" {
		odoKeepLocked(true) // a turn the page had not finished with is kept as far as it was seen to go
		grips, rolling, rollDirty = map[string]*grip{}, 0, false
		cutLocked(time.Now())      // whatever was being typed ends with the recording
		lockLiftLocked(time.Now()) // and where the recording was a LOCK, its steps are a routine's: the macro is as it was
		saveLocked()
	}
	if prev == "play" {
		send.on = false
		odoStop()
		runAt.Gate, barUntil = "", time.Now().Add(barLinger) // the bar stays a moment longer, to say how the run ended
		userDown, rightAt, primeTill = map[string]*press{}, time.Time{}, time.Time{}
	}
	log.Printf("%s -> %s  %s", prev, m, why)
	haloModeLocked()     // the halo is not up while a run is on
	overlay.dirty = true // the overlay stands only while nothing else is on: it comes down now, or is wanted again
	overlayBuildLocked(time.Now())
	touchLocked()
}

// A recording is asked for. It begins at once, or after a wait that leaves time to put the right window in front:
// until then nothing is part of the macro, and the page is told every second how long is left.
func startRecLocked(wait int, why string) bool {
	if mode != "idle" || scope.on || scope.arming { // SCOPE has the pointer, and the screen is its to read: it is stopped first
		return false
	}
	armUntil = time.Now().Add(time.Duration(wait) * time.Millisecond)
	lastRun = map[string]any{}
	setModeLocked("rec", why)
	recMark = armUntil // the first step counts its pause from the moment the recording really begins
	if wait > 0 {
		go armTicker(armUntil)
	}
	return true
}

func armTicker(until time.Time) {
	for {
		left := time.Until(until)
		if left <= 0 {
			break
		}
		d := left % time.Second
		if d == 0 {
			d = time.Second
		}
		time.Sleep(d)
		mu.Lock()
		still := mode == "rec" && armUntil.Equal(until)
		if still {
			touchLocked()
		}
		mu.Unlock()
		if !still {
			return
		}
	}
	log.Printf("  recording")
}

// A recording ends: with a key of the row, or from the page. The page is told how.
func endRecLocked(how string) {
	if mode != "rec" {
		return
	}
	early := time.Now().Before(armUntil)
	setModeLocked("idle", how)
	n := len(steps)
	msg := fmt.Sprintf("RECORDING ENDED %s — THE MACRO HAS %d STEP", how, n)
	if n != 1 {
		msg += "S"
	}
	if early {
		msg = "RECORDING CALLED OFF " + how + " BEFORE IT BEGAN"
	}
	lastRun = map[string]any{"state": "recorded", "ok": true, "msg": msg}
	touchLocked()
}

func startPlayLocked(delay int, why string) bool {
	if mode != "idle" || len(steps) == 0 || scope.on || scope.arming {
		return false
	}
	playTok++
	owed.on, owed.worth = false, 0
	playDelay = delay
	playFrom, runAt = time.Now().Add(time.Duration(delay)*time.Millisecond), runPlace{}
	heardHands, heardUser = 0, 0
	lastRun = map[string]any{"state": "running"}
	setModeLocked("play", why)
	return true
}

func stopPlayLocked(msg string) {
	if mode != "play" {
		return
	}
	lastRun = map[string]any{"state": "stopped", "ok": false, "msg": msg}
	setModeLocked("idle", msg)
}

/* ---------------------------------------------------------------- camera ---------------------------------------------------------------- */

func camera() {
	runtime.LockOSThread() // the screen's device context stays with one thread
	var scratch []byte
	for {
		t0 := time.Now()
		mu.Lock()
		on := mode != "idle" && !send.on || overlay.on || len(overlay.cover) > 0 || haloReadsLocked() // the overlay has the camera look while nothing else is on - and until its last mark is out of the picture; and so has the halo, while it is up. A list that is sent is sent blind: the camera is off
		if !on {
			camState = "off"
		}
		mu.Unlock()
		if !on {
			time.Sleep(25 * time.Millisecond)
			continue
		}
		w, h := screenSize()
		if w <= 0 || h <= 0 {
			time.Sleep(camPeriod)
			continue
		}
		if len(scratch) != w*h*4 {
			scratch = make([]byte, w*h*4)
		}
		shot := time.Now()
		got := captureInto(scratch, w, h)
		mu.Lock()
		if was := camState; !got && was != "no picture" {
			log.Printf("camera: the screen could not be captured (%dx%d)", w, h)
		}
		if got {
			camState = "ok"
		} else {
			camState = "no picture"
		}
		mu.Unlock()
		if got {
			mu.Lock()
			camLooked = shot
			leak := haloLeakLocked(scratch, w, h, shot)      // the halo, found in a picture it was to be left out of: nobody's frame either
			clean := overlayCleanLocked(scratch, w, h, shot) // the overlay's own marks are taken out of the picture; while one may still be in it, it is nobody's frame
			if clean && !leak {
				camClean = shot
			}
			cur := latest
			var fresh *frame
			if leak || haloInPictureLocked(shot) {
				clean = false // the halo is in this picture, on a machine where the camera cannot be kept from it: nobody's frame
			}
			if (mode != "idle" && !send.on || overlay.on || haloReadsLocked()) && clean && (cur == nil || cur.w != w || cur.h != h || !bytes.Equal(cur.px, scratch)) {
				frameSeq++
				before, latest = latest, &frame{id: frameSeq, w: w, h: h, px: scratch, at: shot}
				fresh, scratch = latest, nil
				if overlay.on || len(overlay.cover) > 0 {
					overlay.base = latest // the screen as last seen clean: what stands under the overlay's marks
				}
				wakeLocked()
			}
			mu.Unlock()
			if fresh != nil {
				odoFeed(fresh) // whoever is measuring how far a page goes sees every frame
			}
		}
		if d := camPeriod - time.Since(t0); d > 2*time.Millisecond {
			time.Sleep(d)
		} else {
			time.Sleep(2 * time.Millisecond)
		}
	}
}

/* ---------------------------------------------------------------- ears ---------------------------------------------------------------- */

// Every key the ears follow while a recording is on. Shift, Ctrl and Alt are followed as their left and right keys.
// The row, F1 to F11, is this program's own while a recording is on and is never part of a macro.
var board = func() []int {
	var ks []int
	for _, r := range [][2]int{{0x08, 0x09}, {0x0C, 0x0D}, {0x13, 0x14}, {0x1B, 0x1B}, {0x20, 0x39}, {0x41, 0x5D},
		{0x60, 0x87}, {0x90, 0x91}, {0xA0, 0xB7}, {0xBA, 0xC0}, {0xDB, 0xDF}, {0xE2, 0xE2}} {
		for vk := r[0]; vk <= r[1]; vk++ {
			if !inRow(vk) {
				ks = append(ks, vk)
			}
		}
	}
	return ks
}()

func poller() {
	var row []int
	for vk := vkRowLo; vk <= vkRowHi; vk++ {
		row = append(row, vk)
	}
	hot := append([]int{vkLButton, vkRButton, vkMButton, vkStop}, row...)
	all := append(append([]int{vkLButton, vkRButton, vkMButton}, row...), board...) // Esc is on the board: one look per key per round
	var was [256]bool
	for _, vk := range hot { // whatever was pressed before the program started is not news
		keyPoll(vk)
	}
	heard := false   // the keyboard is only listened to while recording
	pressed := false // at the last look a button of the mouse was down, or had been
	for {
		time.Sleep(pollPeriod)
		var px, py int
		var pat time.Time
		if pressed {
			px, py = cursorPos()
			pat = time.Now()
		}
		mu.Lock()
		rec := mode == "rec"
		var ate [256]bool // the keys the halo took that are still down, as far as is known
		for vk := range halo.ate {
			ate[vk&255] = true
		}
		haloOn := halo.up || halo.kept || len(halo.ate) > 0 // the halo is up, or Windows still has its keys for it: the keyboard is listened to for it
		if pressed && !halo.grip {
			haloClickLocked() // a click in the corner the halo has just come up for puts it away again
		}
		halo.grip = pressed // and a mouse with a button down asks for no halo: it is dragging something
		if pressed {        // where a hand has a button down, HOVER lets the pointer be
			hoverPressLocked(time.Now())
			lockTrailLocked(px, py, pat)
		}
		// A turn of the wheel comes in many moves, and the page need not hear of each: it is told when the wheel has
		// come to rest for a moment, and now and then while it is still going.
		if now := time.Now(); rollDirty && (now.Sub(rollLast) > wheelRest || now.Sub(rollTold) > wheelTell) {
			rollDirty, rollTold = false, now
			touchLocked()
		}
		mu.Unlock()
		keys, wide := hot, rec || haloOn
		if wide {
			keys = all
			if !heard { // what was typed while nobody listened is not news, and a key already down is not a press
				for _, vk := range board {
					keyPoll(vk)
					was[vk], _ = keyPoll(vk)
				}
			}
		}
		heard, pressed = wide, false
		for _, vk := range keys {
			down, hit := keyPoll(vk)
			d := down || hit // down now, or pressed and let go since the last look (so a very short tap is not missed)
			edge := d && !was[vk]
			if d && (vk == vkLButton || vk == vkRButton || vk == vkMButton) {
				pressed = true
			}
			switch {
			case vk == vkLButton:
				if edge {
					mouseDown("left", heldMods(&was))
				}
				if !d && was[vk] { // it has come up: where, says whether that was a click or a selection
					mouseUp("left")
				}
			case vk == vkRButton:
				if edge {
					mouseDown("right", heldMods(&was))
				}
				if !d && was[vk] {
					mouseUp("right")
				}
			case vk == vkMButton: // the wheel pressed down: a click, as the other two buttons make
				if edge {
					mouseDown("middle", heldMods(&was))
				}
				if !d && was[vk] {
					mouseUp("middle")
				}
			case inRow(vk):
				// While the row is this program's own, Windows hands its keys to the keeper. The ears hear them as
				// well, so that a key some other program took first still ends what is on.
				if edge {
					// not on the halo: like any such key it puts the halo away - unless it was the row's just now, and
					// ended a LOCK: the halo that came up for that, to ask the routine's name, is not put away by the
					// same press
					if took := rowPressed(vk); haloOn && !took {
						haloRowKey(vk)
					}
				}
				if !d && was[vk] {
					mu.Lock()
					delete(rowTook, vk)
					mu.Unlock()
				}
			default: // a key of the board, Esc among them
				if vk == vkStop && edge {
					mu.Lock()
					if time.Now().After(ownEsc) && !heldLocked() { // a held run has given Esc back to the user, with the rest of the keyboard
						stopPlayLocked("stopped with Esc")
					}
					if !haloOn { // SCOPE is stopped with it too - where the halo is up, Esc is the halo's and puts that away
						scopeStopLocked(time.Now())
					}
					mu.Unlock()
				}
				own := false                                        // the halo's: a key pressed while it is up is no part of a macro
				if haloOn && (edge || !d && (was[vk] || ate[vk])) { // a key it took is said to be up each time it is found up, whether or not the ears ever had it down: none is to be thought down for good
					own = haloHeard(vk, d, was[vk], heldMods(&was))
				}
				if rec && !own {
					switch {
					case edge:
						keyWentDown(vk, &was)
					case hit: // it was down already and went down again: held until the keyboard repeats it
						keyAgain(vk)
					case !d && was[vk]:
						keyWentUp(vk)
					}
				}
			}
			was[vk] = d
		}
		if rec { // the wheel turns under whatever modifier keys are down just then: Ctrl and the wheel is not the wheel alone
			held := heldMods(&was)
			mu.Lock()
			if strings.Join(held, "+") != strings.Join(modsNow, "+") {
				modsNow = held
			}
			mu.Unlock()
		}
	}
}

// the modifier keys that are down right now, by name
func heldMods(was *[256]bool) []string {
	var held []string
	for _, p := range mods {
		if was[p.l] || was[p.r] {
			held = append(held, p.name)
		}
	}
	return held
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func mouseDown(button string, held []string) {
	x, y, _ := buttonAt(button, true)
	title := windowTitleAt(x, y)
	w, h := screenSize()
	now := time.Now()
	mu.Lock()
	defer mu.Unlock()
	if mode == "play" {
		playDownLocked(button, x, y, h, title, now)
		return
	}
	if mode != "rec" || now.Before(armUntil) || strings.Contains(title, pageMark) {
		return
	}
	cutLocked(now)      // whatever was being typed ends at this click
	odoKeepLocked(true) // and a page still on the move from the wheel is measured as far as it got
	// The frame that answers this click is the last one taken before it: what was on the screen when the hand decided.
	// One taken in the moment before the ears heard the press may already show what the press did - the caret where
	// the click fell, a button in its pressed look - so a frame that young gives way to the one before it.
	f := latest
	if f != nil && before != nil && now.Sub(f.at) < frameLead {
		f = before
	}
	if f != nil && (x < 0 || y < 0 || x >= f.w || y >= f.h) {
		f = nil
	}
	// A second press of the right button on the same spot inside half a second is a double click. The left button and
	// the wheel have no such thing: every press of them is a click of its own, however soon after the last.
	if n := len(steps); n > 0 && button == "right" {
		p := &steps[n-1]
		if p.Keys == nil && p.To == nil && p.Button == button && p.Count == 1 && strings.Join(p.Mods, "+") == strings.Join(held, "+") &&
			now.Sub(lastDown) < 500*time.Millisecond && abs(p.X-x) <= 4 && abs(p.Y-y) <= 4 {
			p.Count = 2
			lastDown = now
			grips[button] = &grip{step: p.ID, x: x, y: y, at: now, f: f}
			touchLocked()
			return
		}
	}
	st := Step{ID: nextID, Gap: now.Sub(recMark).Milliseconds(), X: x, Y: y, Button: button, Count: 1, Mods: held, Screen: [2]int{w, h}, Win: title}
	nextID++
	recMark, lastDown = now, now
	if f != nil && len(pending) < 8 {
		pending = append(pending, click{step: st.ID, f: f})
	} else {
		st.Read = true
	}
	grips[button] = &grip{step: st.ID, x: x, y: y, at: now, f: f}
	steps = append(steps, st)
	log.Printf("  step %d  %s %d,%d  %s", len(steps), strings.Join(append(held, button), "+"), x, y, title)
	touchLocked()
}

// how far a press may wander before it lets go and still be a click: a slip of the hand, more of it on a finer screen
func slipOf(screenH int) int { return max(6, screenH/180) }

// a step by its id, and where it stands in the macro
func stepLocked(id int) (int, *Step) {
	for i := range steps {
		if steps[i].ID == id {
			return i, &steps[i]
		}
	}
	return -1, nil
}

// A button the macro saw go down has come up. Where it came up is where it went down, give or take a slip of the hand:
// a click, as it was taken to be. Or the left button travelled first: a selection. The step keeps where it let go; the
// page is asked what stood there and what print lies between the two ends - on the frame from before the press, when
// nothing was highlighted yet. The right button and the wheel are clicks wherever they come up.
func mouseUp(button string) {
	x, y, let := buttonAt(button, false)
	_, h := screenSize()
	now := time.Now()
	mu.Lock()
	defer mu.Unlock()
	g := grips[button]
	delete(grips, button)
	if mode == "play" {
		playUpLocked(button, now)
		return
	}
	if g == nil || mode != "rec" || button != "left" {
		return
	}
	if slip := slipOf(h); abs(x-g.x) < slip && abs(y-g.y) < slip {
		return
	}
	i, st := stepLocked(g.step)
	if st == nil || st.Keys != nil || st.To != nil {
		return
	}
	st.To = &End{X: x, Y: y, Ms: max(now.Sub(g.at).Milliseconds(), 1)}
	if lock.on {
		way := g.path
		for !let.IsZero() && len(way) > 0 && g.seen[len(way)-1].After(let) {
			way = way[:len(way)-1] // where the ears saw the pointer after the button was up is no part of the stroke
		}
		trail := append(append([][2]int{{g.x, g.y}}, way...), [2]int{x, y})
		st.path = trailSimplify(trail, float64(max(2, h/360)), 32)
	}
	if g.f != nil && len(pending) < 8 {
		pending = append(pending, click{step: st.ID, f: g.f, to: true})
	} else {
		st.To.Read = true
	}
	recMark = now // the step after a selection counts its pause from the moment the button came up
	log.Printf("  step %d  selection  %d,%d -> %d,%d", i+1, st.X, st.Y, x, y)
	touchLocked()
}

/* ---- the wheel. A turn of it cannot be asked after the way a key can: the platform side hears it as it happens - only
   while a recording is on - and hands it over here one move at a time. Moves that follow one another closely, all one
   way, over one spot, under the same modifier keys, are one step: where the cursor stood, WHAT stood under it on the
   last frame taken before the first of them, how far the wheel went in all and in how many moves. A pause, a change of
   direction, a cursor that has moved off, or anything else that is a step, ends it: the next move begins another. So a
   page read a screenful at a time is a row of turns, and the pauses between them are the reading.

   On a run the hands turn the wheel as far, over the point the step was recorded at. A turn is not aimed at a thing -
   what stood under the cursor is kept for the reader, not looked for again - and it never holds a run. ---- */

const (
	wheelGap  = 400 * time.Millisecond  // a move of the wheel this long after the last one begins a new step -
	wheelLong = 1500 * time.Millisecond // unless the page is still on the move from the last one: then it is the same turn for up to this long
	wheelRest = 80 * time.Millisecond   // the page is told of a turn once the wheel has been at rest this long,
	wheelTell = 200 * time.Millisecond  // and this often while it is still going
	wheelMost = 60                      // the hands turn the wheel in no more moves than this, however many it came in
	wheelAsk  = 4                       // turns of the wheel may fill the queue of frames waiting to be read only this far: the rest is kept for clicks
)

// how far the cursor may stray while the wheel turns and it still be one turn over one spot: more on a finer screen
func roamOf(screenH int) int { return max(40, screenH/27) }

func sign(v int) int {
	switch {
	case v < 0:
		return -1
	case v > 0:
		return 1
	}
	return 0
}

// The platform side asks, many times a second: should the wheel be listened to right now? It asks from the thread
// Windows holds the mouse up for, so the answer is one that never has to be waited for.
func wheelWanted() bool { return recOn.Load() }

// The platform side reports: it is listening to the wheel, or has stopped - or, with a reason, that it could not
// listen. The reason is kept until the wheel is next listened to: a recording made without the wheel should say so
// when the user comes back to the page, not only while their back was turned.
func wheelHeard(on bool, why string) {
	mu.Lock()
	defer mu.Unlock()
	was, err := wheelOn, wheelErr
	switch {
	case on:
		wheelOn, wheelErr = true, ""
	case why != "":
		wheelOn, wheelErr = false, why
	default:
		wheelOn = false
	}
	if wheelErr != "" && wheelErr != err {
		log.Printf("  the wheel cannot be listened to: %s", wheelErr)
	}
	if wheelOn != was || wheelErr != err {
		touchLocked()
	}
}

// One move of the wheel, heard by the platform side with the cursor at x,y: dy for the wheel itself, dx for one that
// tilts or turns sideways. 120 is one notch of an ordinary wheel; a finer wheel, or a touchpad, sends less at a time.
func wheelTurned(x, y, dy, dx int, now time.Time) {
	if dy == 0 && dx == 0 {
		return
	}
	title := windowTitleAt(x, y)
	w, h := screenSize()
	mu.Lock()
	defer mu.Unlock()
	if mode != "rec" || now.Before(armUntil) || strings.Contains(title, pageMark) {
		return
	}
	held := append([]string(nil), modsNow...)
	if n := len(steps); n > 0 && rolling != 0 && steps[n-1].ID == rolling && steps[n-1].Wheel != nil {
		p := &steps[n-1]
		wh, roam := p.Wheel, roamOf(h)
		oneWay := dy != 0 && dx == 0 && wh.DX == 0 && sign(dy) == sign(wh.DY) || dx != 0 && dy == 0 && wh.DY == 0 && sign(dx) == sign(wh.DX)
		// One turn is one move of the page: a move of the wheel that comes while the page is still on its way from
		// the last one belongs with it, however long the hand took to come back for it.
		soon := now.Sub(rollLast) < wheelGap || now.Sub(rollLast) < wheelLong && odoMoving(p.ID)
		if oneWay && soon && abs(x-p.X) <= roam && abs(y-p.Y) <= roam && p.Win == title && strings.Join(p.Mods, "+") == strings.Join(held, "+") {
			wh.DY, wh.DX, wh.N = wh.DY+dy, wh.DX+dx, wh.N+1
			wh.Ms = max(now.Sub(rollFrom).Milliseconds(), 0)
			rollLast, recMark, rollDirty = now, now, true // the step after it counts its pause from the wheel's last move
			measureLocked(p, wheelFrameLocked(p.X, p.Y, now))
			return
		}
	}
	cutLocked(now)       // whatever was being typed ends at a turn of the wheel, as it does at a click
	odoKeepLocked(false) // and a turn before this one is measured as far as the page had got with it
	// As for a click: the last frame taken before the wheel began to turn, and not one so young that it may already
	// show the page on the move.
	f := wheelFrameLocked(x, y, now)
	st := Step{ID: nextID, Gap: now.Sub(recMark).Milliseconds(), X: x, Y: y, Mods: held, Screen: [2]int{w, h}, Win: title, Wheel: &Wheel{DY: dy, DX: dx, N: 1}}
	nextID++
	recMark = now
	// What stood under the cursor is asked for as it is for a click - but a hand on the wheel makes steps faster than a
	// hand on a button, and a turn must never crowd out the reading of a click: where the queue is filling, the turn is
	// kept all the same, without it.
	if f != nil && len(pending) < wheelAsk {
		pending = append(pending, click{step: st.ID, f: f})
	} else {
		st.Read = true
	}
	steps = append(steps, st)
	rolling, rollFrom, rollLast, rollDirty, rollTold = st.ID, now, now, false, now
	if !measureLocked(&steps[len(steps)-1], f) {
		odoStop()
	}
	log.Printf("  step %d  %s %d,%d  %s", len(steps), strings.Join(append(held, "wheel"), "+"), x, y, title)
	touchLocked()
}

// the frame a turn of the wheel at x,y is held against: the last one taken before the wheel moved
func wheelFrameLocked(x, y int, now time.Time) *frame {
	f := latest
	if f != nil && before != nil && now.Sub(f.at) < frameLead {
		f = before
	}
	if f != nil && (x < 0 || y < 0 || x >= f.w || y >= f.h) {
		f = nil
	}
	return f
}

/* ---- how far the page went. The wheel says how far it was turned; how far that took the page is the camera's to say
   (scroll.go). While recording, a turn up or down has the odometer set going with the frame from before it, and the
   distance is written to the step when the page has come to rest, or when something else happens first. A turn the
   camera could not follow is kept without one - and so is one that did something other than move the page: Ctrl and
   the wheel in a browser makes the page bigger, and there is no distance to that. ---- */

// See to it that the odometer is going for this turn. It says whether the turn is one that can be measured at all.
func measureLocked(st *Step, f *frame) bool {
	wh := st.Wheel
	if wh == nil || wh.DX != 0 || wh.DY == 0 || wh.blind || f == nil {
		return false
	}
	if w := odoSay(time.Time{}, 0); w.On && w.Owner == st.ID {
		odoNudge()
		return true
	}
	base := 0
	if wh.Px != nil { // the page had come to rest and the wheel turned again inside the same step: the count goes on
		base = *wh.Px * sign(wh.DY)
	}
	odoArm(f, st.X, st.ID, base)
	if latest != nil && latest != f {
		odoFeed(latest)
	}
	return true
}

// the page under this turn of the wheel has been seen to move within the last moment
func odoMoving(owner int) bool {
	odo.Lock()
	defer odo.Unlock()
	return odo.on && odo.owner == owner && odo.any && time.Since(odo.stir) < 2*camPeriod
}

// What the odometer has counted is written to the turn it was counting for. With stop, it is then stopped.
func odoKeepLocked(stop bool) {
	var newest int64
	if latest != nil {
		newest = latest.id
		odoLook(latest) // the last frame the camera took, if the odometer has not got to it yet
	}
	w := odoSay(camLooked, newest)
	if !w.On || w.Owner == 0 {
		return
	}
	if _, st := stepLocked(w.Owner); st != nil && st.Wheel != nil {
		wh := st.Wheel
		var px *int
		// A turn cut off before the camera has so much as looked at what it did has no distance: not none, unknown.
		if w.Sure && !wh.blind && (w.Any || w.Seen) {
			v := w.Moved * sign(wh.DY)
			px = &v
		} else {
			wh.blind = true
		}
		if (px == nil) != (wh.Px == nil) || px != nil && *px != *wh.Px {
			wh.Px = px
			touchLocked()
		}
	}
	if stop {
		odoStop()
	}
}

// The odometer's own round: it looks at each frame the camera hands it, and while a recording is on it writes the
// distance down as soon as the page has come to rest.
func odoRun() {
	tick := time.NewTicker(40 * time.Millisecond)
	for {
		select {
		case f := <-odoQ:
			odoLook(f)
		case <-tick.C:
		}
		mu.Lock()
		if mode == "rec" {
			var newest int64
			if latest != nil {
				newest = latest.id
			}
			if w := odoSay(camLooked, newest); w.On && w.Owner != 0 && w.Rest {
				// At rest: the distance is written down. The page is watched a while longer all the same - the
				// last few pixels of a long glide can come slower than any rest is waited for.
				odoKeepLocked(w.Idle > odoWatch)
				odoRested()
			}
		}
		mu.Unlock()
	}
}

/* ---- the user's own mouse while nothing is being recorded. The ears hear every press, the hands' as well as the
   user's. A press of the button the hands are using, heard while they are in the middle of a click or a selection and
   for a moment after, is the hands'. The rest is the user, and two things are made of it:

   a held click           while a run is held at a click or a selection it could not find, the user's next click with
                          that step's button is taken for the step: the run goes on with the one after it. Nothing
                          about the step is changed. A held step that types is not answered this way.
   placing the bar        two quick presses of the right button during a run, and the user's next left click says
                          where the bar is to stand. That click is not taken for a held step.

   A press on a window of this program's own - the bar, the page - is neither. Nothing on the mouse starts a run: a click
   of the wheel is a click, and while no recording is on it is the user's own and no business of this program's. ---- */

const (
	handsGrace = 150 * time.Millisecond // a press of the hands' button heard this long after they have let go is still the hands'
	doubleGap  = 500 * time.Millisecond // two presses of the right button closer together than this are a double click
	primeFor   = 8 * time.Second        // after one, the bar waits this long for the left click that places it
)

// a press of a mouse button by the user while a run is on
type press struct {
	x, y  int
	at    time.Time
	prime bool // the second of two quick presses of the right button: it has said what it had to say
}

// the hands are about to click or select with a button, or have just let go of it
func handsBusy(button string, on bool) {
	mu.Lock()
	defer mu.Unlock()
	if on {
		handsOn++
		handsBtn = button
		return
	}
	handsOn--
	handsTill = time.Now().Add(handsGrace)
}

// A press of this button, heard right now, is the hands' own doing. The other button is not theirs even then: while
// the hands click with the left, a press of the right is the user's.
func handsLocked(button string, now time.Time) bool {
	return button == handsBtn && (handsOn > 0 || now.Before(handsTill))
}

// The button a held run is waiting to have pressed for it: "left", "right" or "middle" where it is held at a click or
// a selection that could not be found; "" where no run is held, or the step it is held at types or turns the wheel.
func handButtonLocked() string {
	if !heldLocked() || runAt.Gate != gateFind || runAt.I < 0 || runAt.I >= len(steps) || steps[runAt.I].Keys != nil || steps[runAt.I].Wheel != nil {
		return ""
	}
	switch b := steps[runAt.I].Button; b {
	case "right", "middle":
		return b
	}
	return "left"
}

// a mouse button went down while a run is on
func playDownLocked(button string, x, y, screenH int, title string, now time.Time) {
	delete(userDown, button)
	if handsLocked(button, now) {
		heardHands++
		return
	}
	// A window of this program's own: the page, the bar - and, told by its name in any case, the window the program
	// itself runs in. A press there is not the user at work on the screen.
	if strings.Contains(strings.ToUpper(title), pageMark) || onBarLocked(x, y, now) {
		return
	}
	heardUser++
	p := &press{x: x, y: y, at: now}
	if button == "right" {
		if slip := slipOf(screenH); now.Sub(rightAt) < doubleGap && abs(x-rightXY[0]) <= slip && abs(y-rightXY[1]) <= slip {
			p.prime, rightAt, primeTill = true, time.Time{}, now.Add(primeFor)
			log.Printf("  the bar: a double click of the right button - the next left click places it")
			touchLocked()
		} else {
			rightAt, rightXY = now, [2]int{x, y}
		}
	}
	userDown[button] = p
}

// and came up again: a click of the user's, or the end of a selection of theirs
func playUpLocked(button string, now time.Time) {
	p := userDown[button]
	delete(userDown, button)
	if p == nil || handsLocked(button, now) {
		return
	}
	switch {
	case p.prime:
	case button == "left" && now.Before(primeTill):
		primeTill = time.Time{}
		barSpot, barPlaced = [2]int{p.x, p.y}, true
		log.Printf("  the bar: placed at %d,%d", p.x, p.y)
		touchLocked()
	case button == handButtonLocked() && p.at.After(heldAt):
		answerLocked("done")
	}
}

// A wait is handed over: how long after RECORD is pressed the recording begins, how long after PLAY the run. Whole
// seconds, none to five. Up to r28 the page set them; since r29 nothing on the page does, and both are none unless
// they are set here.
func handleSet(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	mu.Lock()
	defer mu.Unlock()
	for _, k := range []struct {
		name string
		wait *int
	}{{"rec", &recWait}, {"play", &playWait}} {
		if !q.Has(k.name) {
			continue
		}
		ms, err := strconv.Atoi(q.Get(k.name))
		if err != nil {
			http.Error(w, "not a number of milliseconds", http.StatusBadRequest)
			return
		}
		*k.wait = max(0, min((ms+500)/1000*1000, waitMax))
	}
	touchLocked()
}

/* ---- the keyboard. What is typed between two clicks is one step: every press, in order, with when it went down and
   how long it stayed down. Each step stands on its own: whatever it presses it also lets go. ---- */

// the typed step the keyboard is writing into, if one is open
func typingLocked() *Step {
	if n := len(steps); typing != 0 && n > 0 && steps[n-1].ID == typing {
		return &steps[n-1]
	}
	return nil
}

func keyWentDown(vk int, was *[256]bool) {
	title := focusTitle()
	now := time.Now()
	mu.Lock()
	defer mu.Unlock()
	// Typed into this program's own page: not part of the macro. Nor is the rest of a chord that began there - Alt held
	// on the page, Tab, Tab again: by the second Tab the window in front is the task switcher, not the page.
	chord, onPage := false, strings.Contains(title, pageMark)
	for _, p := range mods[:3] { // Win, Ctrl, Alt
		chord = chord || was[p.l] || was[p.r]
	}
	if !chord {
		fromPage = false
	}
	if onPage && (chord || modOf(vk) != "" && modOf(vk) != "shift") {
		fromPage = true
	}
	if mode != "rec" || now.Before(armUntil) || onPage || fromPage {
		return
	}
	st := typingLocked()
	if st == nil {
		odoKeepLocked(true) // a page still on the move from the wheel is measured as far as it got
		steps = append(steps, Step{ID: nextID, Gap: now.Sub(recMark).Milliseconds(), Win: title, Keys: []Key{}, t0: now})
		typing = nextID
		nextID++
		st = &steps[len(steps)-1]
		for _, p := range mods { // a modifier that is already down belongs to this step too: Ctrl kept down across a click, then C
			for _, m := range [2]int{p.l, p.r} {
				if was[m] && m != vk {
					st.Keys = append(st.Keys, Key{VK: m, K: keyName(m), at: now, open: true, lone: true})
				}
			}
		}
	}
	if modOf(vk) == "" {
		for i := range st.Keys {
			st.Keys[i].lone = false
		}
	}
	st.Keys = append(st.Keys, Key{VK: vk, K: keyName(vk), T: now.Sub(st.t0).Milliseconds(), at: now, open: true, lone: modOf(vk) != ""})
	recMark = now
	touchLocked()
}

// the open press of a key in the step being typed
func openKeyLocked(vk int) *Key {
	if st := typingLocked(); st != nil {
		for i := len(st.Keys) - 1; i >= 0; i-- {
			if st.Keys[i].VK == vk && st.Keys[i].open {
				return &st.Keys[i]
			}
		}
	}
	return nil
}

// held until the keyboard repeated it: the same press, down once more
func keyAgain(vk int) {
	if modOf(vk) != "" {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	if k := openKeyLocked(vk); k != nil {
		k.N = max(k.N, 1) + 1
		recMark = time.Now()
		touchLocked()
	}
}

func keyWentUp(vk int) {
	now := time.Now()
	mu.Lock()
	defer mu.Unlock()
	if k := openKeyLocked(vk); k != nil {
		k.open, k.Ms = false, max(now.Sub(k.at).Milliseconds(), 1)
		recMark = now
	}
}

// The keyboard's part ends here: at a click, or with the recording. A key still down is let go here. A modifier that
// is still down with nothing pressed under it is being held for the click itself: it rides with that click (its mods),
// not with the typing.
func cutLocked(now time.Time) {
	st := typingLocked()
	typing = 0
	if st == nil {
		return
	}
	keep, last := st.Keys[:0], time.Time{}
	for _, k := range st.Keys {
		if k.open {
			if k.lone {
				continue
			}
			k.open, k.Ms = false, max(now.Sub(k.at).Milliseconds(), 1)
		}
		if e := k.at.Add(time.Duration(k.Ms) * time.Millisecond); e.After(last) {
			last = e
		}
		keep = append(keep, k)
	}
	st.Keys = keep
	if len(keep) == 0 { // nothing was typed after all: the step goes, and the clock goes back to where it was
		recMark = st.t0.Add(-time.Duration(st.Gap) * time.Millisecond)
		steps = steps[:len(steps)-1]
		touchLocked()
		return
	}
	recMark = last
	log.Printf("  step %d  keys  %s", len(steps), reads(st.Keys))
	touchLocked()
}

/* ---- the row. While a recording or a run is on - the wait before it included - or SCOPE has the pointer, F1 to F11
   are this program's own: the platform side takes them (the keeper), Windows hands them to no other program, and any
   one of them ends what is on. The rest of the time - and while a run is held, waiting on the user - they are
   ordinary keys and nothing here acts on them. ---- */

// the platform side asks, many times a second: should the row be this program's own right now?
func rowWanted() bool {
	mu.Lock()
	defer mu.Unlock()
	return mode != "idle" && !heldLocked() || scope.on // a held run gives the row back: the keyboard is the user's until the run goes on
}

// the platform side reports: the row has been taken (and which of its keys could not be), or given back
func rowClaimed(on bool, missed []string) {
	mu.Lock()
	defer mu.Unlock()
	rowOn = on
	if on {
		rowEver, rowMissed = true, missed
		if len(missed) > 0 {
			log.Printf("  the row: another program has %s", strings.Join(missed, ", "))
		}
	}
	touchLocked()
}

// A key of the row went down. Said back: it was this program's own - it ended a recording, stopped a run or stopped
// SCOPE, now, or a moment ago when the same press was first heard of: Windows hands it over, and the ears hear it as
// well.
func rowPressed(vk int) bool {
	mu.Lock()
	defer mu.Unlock()
	now := time.Now()
	switch {
	case scopeStopLocked(now):
		rowTook[vk] = now
		return true
	case mode == "rec":
		endRecLocked("WITH " + keyName(vk))
		rowTook[vk] = now
		return true
	case mode == "play" && !heldLocked(): // heard while the run is held, a key of the row is an ordinary key: the user's
		stopPlayLocked("stopped with " + keyName(vk))
		rowTook[vk] = now
		return true
	}
	return now.Sub(rowTook[vk]) < 1500*time.Millisecond
}

// when each key of the row last ended a recording or stopped a run; forgotten when the ears find the key up again
var rowTook = map[int]time.Time{}

// a key of the row as a hot key is written: m is 1 for Alt, 2 for Ctrl, 4 for Shift, added up
func rowName(m, vk int) string {
	s := ""
	if m&2 != 0 {
		s += "CTRL+"
	}
	if m&1 != 0 {
		s += "ALT+"
	}
	if m&4 != 0 {
		s += "SHIFT+"
	}
	return s + keyName(vk)
}

/* ---- notes. Any step can carry a note: what it is, why it is done. It is written on the page, on the step, once the
   recording is done - nothing asks for one while a recording is on, and nothing on the screen gets in the way of it. ---- */

// no more than n characters of s
func clipTo(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}

// a note as it is kept: one line of print - a line break, a tab, or the stray mark a text field leaves for a key it does
// not know, each counts as a space
func cleanNote(s string) string {
	s = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7F {
			return ' '
		}
		return r
	}, s)
	return clipTo(strings.Join(strings.Fields(s), " "), noteMax)
}

/* ---- the bar. While a run is on, a strip of this program's own stands along the bottom of the screen - or along the
   top: it can be sent across, or put anywhere the user says - and says where the run is: the wait before it, the step
   in hand, and for a few seconds after it how it ended. The platform side puts the bar up and draws it (the keeper);
   main says what is on it; the page, which runs the run, says where the run is. RESTART is always on it: the run
   begins again at its first step, after the wait a run is given.

   When a step cannot be done the run is not stopped. It is held, and the bar asks. LOOK AGAIN: the step is looked for
   once more. NEXT STEP: the run goes on with the step after it. STOP ends the run. Where the step is a click, the
   user's own next click with that button answers too: it is taken for the step. While a run is held the keyboard is
   the user's own, the function keys and Esc included: putting things right is the user's to do, with whatever keys
   it takes. ---- */

const (
	toneWait = iota // the wait before a run
	toneRun         // a step in hand
	toneAsk         // the run is held: the user is asked
	toneDone        // the run got to its end
	toneOff         // the run was stopped

	barLinger = 5 * time.Second        // the bar stays up this long after a run, to say how it ended
	barMemory = 400 * time.Millisecond // and a press heard where it stood this short a while ago is still a press on it
)

// where the run in hand is, as the page last said: the step (counted from 0), how it reads, and - when the run is held
// there - why
type runPlace struct {
	I    int    `json:"i"`
	Text string `json:"text"`
	Gate string `json:"gate"`
}

// What is on the bar. The platform side asks for it many times a second and draws the bar again when it has changed.
type barView struct {
	On   bool   // the bar is wanted on the screen
	Side int    // 0: along the bottom of the screen; 1: along the top
	Tone int    // the colour of its tag
	Tag  string // its tag: where the run is. A second line, where there is one, says why it is held
	Line string // what the step is
	Hint string // what the user can do
	Stop bool   // STOP is on it,
	Ask  bool   // and, while the run is held, LOOK AGAIN and NEXT STEP

	Restart bool   // RESTART is on it: there is a macro to run
	Placed  bool   // the user has said where it is to stand:
	Spot    [2]int // its middle goes on this point, as near as the screen allows
}

// a button on the bar: its name, what is written on it, and where it stands inside the bar
type barKey struct {
	Name, Label string
	X, Y, W, H  int
}

// a run is on and is held at a step
func heldLocked() bool { return mode == "play" && runAt.Gate != "" }

func barWanted() barView {
	mu.Lock()
	defer mu.Unlock()
	now, n := time.Now(), len(steps)
	v := barView{Side: barSide}
	switch {
	case mode == "play" && now.Before(playFrom):
		v.On, v.Stop, v.Tone = true, true, toneWait
		v.Tag = fmt.Sprintf("STARTS IN %d", int(playFrom.Sub(now)/time.Second)+1)
		v.Line, v.Hint = "PUT THE RIGHT WINDOW IN FRONT", "ANY OF F1–F11 OR ESC CALLS IT OFF"
	case heldLocked():
		v.On, v.Stop, v.Ask, v.Tone = true, true, true, toneAsk
		v.Tag = fmt.Sprintf("STEP %d OF %d\n%s", runAt.I+1, n, runAt.Gate)
		v.Line, v.Hint = runAt.Text, "THE RUN IS HELD. THE KEYBOARD AND MOUSE ARE YOURS."
		if b := handButtonLocked(); b != "" { // a click: the user's own next click is taken for it
			v.Hint = "YOUR NEXT " + strings.ToUpper(b) + " CLICK COUNTS AS THIS STEP."
		}
	case mode == "play" && send.on:
		// a list is being sent: it is over in seconds, nothing in it is looked for and nothing can hold it - and a bar
		// would be one more thing on the screen for the hands to click round
	case mode == "play":
		v.On, v.Stop, v.Tone = true, true, toneRun
		v.Tag = fmt.Sprintf("STEP %d OF %d", min(runAt.I+1, max(n, 1)), n)
		v.Line, v.Hint = runAt.Text, "ANY OF F1–F11 OR ESC STOPS THE RUN"
		if v.Line == "" {
			v.Line = "LOOKING AT THE SCREEN"
		}
	case mode == "idle" && now.Before(barUntil):
		v.On, v.Tone, v.Tag = true, toneOff, "STOPPED"
		if ok, _ := lastRun["ok"].(bool); ok {
			v.Tone, v.Tag = toneDone, "DONE"
		}
		msg, _ := lastRun["msg"].(string)
		v.Line = strings.ToUpper(msg)
		if v.Tone == toneOff {
			v.Line = strings.TrimPrefix(v.Line, "STOPPED ") // the tag has said that much: what is left is how - WITH F5, FROM THE BAR
		}
	}
	if v.On {
		v.Restart, v.Placed, v.Spot = n > 0, barPlaced, barSpot
		if !barPlaced {
			v.Spot = [2]int{}
		}
		if mode == "play" && now.Before(primeTill) { // a double click of the right button: the bar waits to be told where to go
			v.Line, v.Hint = "CLICK WHERE THIS BAR SHOULD GO", "YOUR NEXT LEFT CLICK PUTS THIS BAR THERE."
		}
	}
	return v
}

// The bar's size on a screen that wide: as wide as it likes to be where there is room, with a margin where there is not.
// px turns a measure thought of at 100% into pixels of this display.
func barSize(sw int, px func(int) int) (int, int) {
	return max(px(320), min(px(1180), sw-px(24))), px(84)
}

// Where the bar stands, in the room Windows leaves free - the screen less the taskbar: in the middle from left to
// right, along the bottom of that room or along the top of it. Or, where the user has said where, with its middle on
// that point, moved only as far as it takes to keep the whole bar on the screen.
func barPlace(v barView, room [4]int, bw, bh, gap int) (int, int) {
	x := room[0] + max(0, (room[2]-room[0]-bw)/2)
	top, bottom := room[1]+gap, max(room[1]+gap, room[3]-bh-gap)
	if v.Placed {
		left, right := room[0]+gap, room[2]-bw-gap
		if right < left { // no room to go sideways
			left, right = x, x
		}
		return max(left, min(v.Spot[0]-bw/2, right)), max(top, min(v.Spot[1]-bh/2, bottom))
	}
	if v.Side == 1 {
		return x, top
	}
	return x, bottom
}

// The buttons on the bar for what it shows, from the right: MOVE always, STOP while a run is on, RESTART while there
// is a macro to run, and while the run is held NEXT STEP and LOOK AGAIN. Each is 56 high - a finger's worth - at 100%.
func barKeys(v barView, bw, bh int, px func(int) int) []barKey {
	var ks []barKey
	x := bw - px(12)
	add := func(name, label string, w int) {
		x -= px(w)
		ks = append(ks, barKey{name, label, x, (bh - px(56)) / 2, px(w), px(56)})
		x -= px(8)
	}
	add("move", "MOVE", 72)
	if v.Stop {
		add("stop", "STOP", 76)
	}
	if v.Restart {
		add("restart", "RESTART", 104)
	}
	if v.Ask {
		add("skip", "NEXT STEP", 116)
		add("again", "LOOK AGAIN", 124)
	}
	return ks
}

// The platform side reports: where the bar stands and where its buttons are, on the screen (all of it empty while
// the bar is not up); whether the camera sees it, where Windows cannot keep it out of the picture; and - with a
// reason - that it could not be made at all.
func barShown(rect [4]int, keys map[string][4]int, seen bool, why string) {
	mu.Lock()
	defer mu.Unlock()
	if why != "" && barErr != why {
		log.Printf("  the bar could not be put up: %s", why)
	}
	same := rect == barRect && seen == barSeen && why == barErr && len(keys) == len(barKeysAt)
	for name, r := range keys {
		if barKeysAt[name] != r {
			same = false
		}
	}
	if same {
		return
	}
	if rect != barRect && barRect[2] > 0 {
		barWas, barWasTill = barRect, time.Now().Add(barMemory)
	}
	barRect, barKeysAt, barSeen, barErr = rect, keys, seen, why
	touchLocked()
}

// A point of the screen is on the bar - or on where the bar stood until a moment ago. The ears hear a press a few
// thousandths of a second after it is made; a press on MOVE sends the bar away from under the cursor, and must not then
// be taken for a click on whatever the bar had been standing on.
func onBarLocked(x, y int, now time.Time) bool {
	in := func(r [4]int) bool { return r[2] > 0 && x >= r[0] && x < r[0]+r[2] && y >= r[1] && y < r[1]+r[3] }
	return in(barRect) || now.Before(barWasTill) && in(barWas)
}

// the platform side reports: a button on the bar was pressed
func barPressed(name string) {
	mu.Lock()
	defer mu.Unlock()
	switch name {
	case "move": // from where the user put it, back to its edge; from an edge, across to the other
		if barPlaced {
			barPlaced = false
		} else {
			barSide = 1 - barSide
		}
	case "stop":
		stopPlayLocked("stopped from the bar")
	case "restart": // back to the first step: the run in hand is stopped and a new one asked for, as PLAY asks
		stopPlayLocked("restarted from the bar")
		startPlayLocked(playWait, "(restart, on the bar)")
	case "again", "skip":
		answerLocked(name)
	}
	touchLocked()
}

// An answer to a held run: "again" - look for the step once more - "skip" - go on with the next one - or "done":
// the user has clicked for it, and the run goes on as if the hands had. The page, which runs the run, finds it in the
// state it is sent; the bar stops asking at once.
func answerLocked(what string) bool {
	if !heldLocked() {
		return false
	}
	ansSeq++
	ansWhat = what
	log.Printf("  step %d  %s", runAt.I+1, map[string]string{"again": "is looked for again", "skip": "is passed over: on with the next", "done": "was clicked by the user: on with the next"}[what])
	runAt.Gate = ""
	touchLocked()
	return true
}

// The bar gets out of the hands' way. Where they are about to click or select under it, it first goes back to its edge
// of the screen if the user had put it somewhere else, and - if that is no better, or it was there already - across to
// the other edge.
func barClear(points ...[2]int) {
	for try := 0; try < 2; try++ {
		mu.Lock()
		r, hit := barRect, false
		for _, p := range points {
			if r[2] > 0 && p[0] >= r[0]-8 && p[0] < r[0]+r[2]+8 && p[1] >= r[1]-8 && p[1] < r[1]+r[3]+8 {
				hit = true
			}
		}
		if hit {
			if barPlaced {
				barPlaced = false
			} else {
				barSide = 1 - barSide
			}
		}
		mu.Unlock()
		if !hit {
			return
		}
		moved := false
		for end := time.Now().Add(400 * time.Millisecond); !moved && time.Now().Before(end); time.Sleep(4 * time.Millisecond) {
			mu.Lock()
			moved = barRect != r
			mu.Unlock()
		}
		time.Sleep(60 * time.Millisecond) // the screen under where it stood is back as it was
		if !moved {
			return // the platform side has not moved it: asking again would only send it back
		}
	}
}

// The page says where the run is: which step, how it reads, and whether the run is held there. This is what the bar
// shows. Only the run in hand is listened to.
func handleAt(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Tok, I     int
		Text, Gate string
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in) != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	mu.Lock()
	defer mu.Unlock()
	if mode != "play" || in.Tok != playTok {
		http.Error(w, "no run is on", http.StatusConflict)
		return
	}
	if in.Gate != "" && runAt.Gate == "" {
		log.Printf("  step %d  %s: the run is held", in.I+1, in.Gate)
		heldAt = time.Now()
	}
	runAt = runPlace{in.I, clipTo(in.Text, 200), clipTo(in.Gate, 24)}
}

// The page hands over an answer to a held run: the same two the bar takes.
func handleGate(w http.ResponseWriter, r *http.Request) {
	what := r.URL.Query().Get("answer")
	mu.Lock()
	defer mu.Unlock()
	if what != "again" && what != "skip" || !answerLocked(what) {
		http.Error(w, "no run is held", http.StatusConflict)
	}
}

/* ---------------------------------------------------------------- the macro on disk ---------------------------------------------------------------- */

func macroPath() string {
	if exe, err := os.Executable(); err == nil {
		return filepath.Join(filepath.Dir(exe), macroName)
	}
	return macroName
}

func macroJSONLocked() []byte {
	m := macro{Tool: "HUELLA", Rev: rev, Steps: steps,
		Note: "a step is one click, one selection, one turn of the wheel, or what was typed between two of those. A click: x,y is WHERE it landed on a screen of that size; what (and alt) is WHAT stood there as LINCE read it - text to find again, and dx,dy from the middle of its box to the click; button is left, right or middle - the wheel pressed down; mods are the modifier keys held down for it; count is 1 - every click is a click of its own - and 2 only for a double click of the right button. A selection is a left click that travelled before it let go: to is where it let go - x,y, what and alt as for a click, ms how long the button was down; sel is the print LINCE read between the two ends on the frame taken before the press - its reading of the screen, not the program's own selection. A turn of the wheel: x,y is where the cursor stood, and what (and alt) what stood under it on the frame taken before the wheel began to turn; wheel.dy is how far the wheel went in all, 120 to a notch - minus is toward the user, down the page, plus is away, up the page; wheel.dx is the same for a wheel that tilts or turns sideways, plus to the right; n is how many moves it came in and ms how long they took; wheel.px is how far the page under the cursor went for it, in pixels of that screen, measured off the screen itself - 0 where the page stood still, left out where it could not be measured, where the turn did something other than move the page, or where the wheel went sideways; mods are the modifier keys held down while it turned. Moves that follow one another closely, all one way, over one spot, are one step, and so is a move that comes while the page is still on its way from the last: a pause, a change of direction or a cursor that has moved off begins another, so gap on a turn of the wheel is how long the screen was looked at before it. Typing: typed is how it reads, keys is every press in order - vk (the Windows virtual-key code) went down t ms after the step began and stayed down for ms, n times over where the keyboard repeated it. The replay goes by keys, not by typed; turns the wheel over x,y without looking for what stood there, and where the turn has a px goes on turning - or turns back - until the page has gone that far again; and finds a click by its what - or, where it has none, goes to its x,y. note, on any step, is what the user wrote about it once the recording was done"}
	if m.Steps == nil {
		m.Steps = []Step{}
	}
	return plainJSON(m, " ")
}

func saveLocked() {
	if err := os.WriteFile(macroPath(), macroJSONLocked(), 0644); err != nil {
		log.Printf("could not save %s: %v", macroPath(), err)
	}
}

func loadMacro() {
	b, err := os.ReadFile(macroPath())
	if err != nil {
		return
	}
	var m macro
	if json.Unmarshal(b, &m) != nil {
		return
	}
	for i := range m.Steps {
		m.Steps[i].Read = true
		if m.Steps[i].Keys == nil && m.Steps[i].Wheel == nil && m.Steps[i].Button != "right" {
			m.Steps[i].Count = 1 // a left click an earlier rev kept as a double click: one click, like every other
		}
		if m.Steps[i].To != nil {
			m.Steps[i].To.Read = true
		}
		for j := range m.Steps[i].Keys {
			m.Steps[i].Keys[j].K = keyName(m.Steps[i].Keys[j].VK)
		}
		if m.Steps[i].ID >= nextID {
			nextID = m.Steps[i].ID + 1
		}
	}
	steps = m.Steps
	log.Printf("loaded %d steps from %s", len(steps), macroPath())
}

/* ---------------------------------------------------------------- the page's side ---------------------------------------------------------------- */

func localHost(h string) bool {
	return h == fmt.Sprintf("127.0.0.1:%d", port) || h == fmt.Sprintf("localhost:%d", port)
}

// Only the page this program served may talk to it: the token rides on a header no other site can send.
func guard(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !localHost(r.Host) || r.Header.Get("X-Huella") != token {
			http.Error(w, "not from this program's page", http.StatusForbidden)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		h(w, r)
	}
}

func claimLocked(c string) bool {
	if c == "" {
		return false
	}
	if !known[c] { // the newest page to turn up is the one that is served
		known[c] = true
		active = c
		served = nil
		log.Printf("page connected")
	}
	return c == active
}

func wasServedLocked(id int64) bool {
	for _, v := range served {
		if v == id {
			return true
		}
	}
	return false
}

func noteServedLocked(id int64) {
	served = append(served, id)
	if len(served) > 3 {
		served = served[len(served)-3:]
	}
}

func sendFrame(w http.ResponseWriter, f *frame, body bool) {
	h := w.Header()
	h.Set("X-Frame", strconv.FormatInt(f.id, 10))
	h.Set("X-W", strconv.Itoa(f.w))
	h.Set("X-H", strconv.Itoa(f.h))
	if !body {
		h.Set("X-Body", "0")
		return
	}
	h.Set("X-Body", "1")
	h.Set("Content-Type", "application/octet-stream")
	h.Set("Content-Length", strconv.Itoa(len(f.px)))
	w.Write(f.px)
}

// The page keeps one of these open at all times. It comes back with, in this order: a click that wants answering -
// or the far end of a selection - (with its frame, unless the page has read that frame already), the newest frame if the page has not had it,
// word that something changed, or - when the wait runs out - word that the screen is the same.
func handleNext(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	client := q.Get("c")
	after, _ := strconv.ParseInt(q.Get("after"), 10, 64)
	seen, _ := strconv.ParseInt(q.Get("seq"), 10, 64)
	wait, err := strconv.Atoi(q.Get("wait"))
	if err != nil || wait < 0 || wait > 25000 {
		wait = 25000
	}
	deadline := time.Now().Add(time.Duration(wait) * time.Millisecond)
	h := w.Header()
	for {
		mu.Lock()
		if !claimLocked(client) {
			mu.Unlock()
			h.Set("X-Kind", "retired")
			return
		}
		h.Set("X-Mode", mode)
		h.Set("X-Seq", strconv.FormatInt(seq, 10))
		if len(pending) > 0 {
			c := pending[0]
			pending = pending[1:]
			x, y, x0, y0 := -1, -1, -1, -1
			if _, st := stepLocked(c.step); st != nil {
				x, y = st.X, st.Y
				if c.to && st.To != nil { // the far end of a selection: the question is about there, and about what lies between
					x0, y0, x, y = x, y, st.To.X, st.To.Y
				}
			}
			body := !wasServedLocked(c.f.id)
			if body {
				noteServedLocked(c.f.id)
			}
			mu.Unlock()
			h.Set("X-Kind", "click")
			if c.to {
				h.Set("X-Kind", "drag")
				h.Set("X-X0", strconv.Itoa(x0))
				h.Set("X-Y0", strconv.Itoa(y0))
			}
			h.Set("X-Step", strconv.Itoa(c.step))
			h.Set("X-X", strconv.Itoa(x))
			h.Set("X-Y", strconv.Itoa(y))
			sendFrame(w, c.f, body)
			return
		}
		if (mode != "idle" || overlay.on || haloReadsLocked()) && latest != nil && latest.id != after {
			f := latest
			noteServedLocked(f.id)
			if overlay.on {
				overlay.sent = f // kept until its reading comes back: the marks are checked against it
			}
			if haloReadsLocked() {
				halo.sent = f // and for the halo: what is under the pointer is held against it
			}
			mu.Unlock()
			h.Set("X-Kind", "frame")
			sendFrame(w, f, true)
			return
		}
		if seq != seen {
			mu.Unlock()
			h.Set("X-Kind", "state")
			return
		}
		ch := changed
		mu.Unlock()
		left := time.Until(deadline)
		if left <= 0 {
			h.Set("X-Kind", "same")
			return
		}
		t := time.NewTimer(left)
		select {
		case <-ch:
			t.Stop()
		case <-t.C:
			h.Set("X-Kind", "same")
			return
		case <-r.Context().Done():
			t.Stop()
			return
		}
	}
}

func handleState(w http.ResponseWriter, r *http.Request) {
	sw, sh := screenSize()
	dpi := screenDPI()
	mu.Lock()
	st := steps
	if st == nil {
		st = []Step{}
	}
	arm := time.Until(armUntil).Milliseconds() // a recording that has been asked for begins this many ms from now
	if mode != "rec" || arm < 0 {
		arm = 0
	}
	missed := rowMissed
	if missed == nil {
		missed = []string{}
	}
	keys := barKeysAt
	if keys == nil {
		keys = map[string][4]int{}
	}
	var spot any // where the user put the bar, when they have
	if barPlaced {
		spot = barSpot
	}
	b, _ := json.Marshal(map[string]any{
		"tool": "HUELLA", "rev": rev, "mode": mode, "seq": seq, "steps": st, "screen": [2]int{sw, sh}, "refused": refused,
		"play": map[string]any{"tok": playTok, "delay": playDelay, "at": runAt, "ans": map[string]any{"n": ansSeq, "what": ansWhat},
			"heard": map[string]int{"hands": heardHands, "user": heardUser}}, // presses of the mouse the ears took for the hands' own, and for the user's
		"bar":  map[string]any{"rect": barRect, "keys": keys, "side": barSide, "seen": barSeen, "err": barErr, "spot": spot, "prime": mode == "play" && time.Now().Before(primeTill)},
		"wait": map[string]int{"rec": recWait, "play": playWait},
		"last": lastRun, "file": macroPath(), "camera": camState,
		"arm": arm, "row": map[string]any{"on": rowOn, "ever": rowEver, "missed": missed},
		"wheel":   map[string]any{"on": wheelOn, "err": wheelErr},                         // the platform side is listening to the wheel - or why it cannot
		"spots":   map[string]int64{"heard": spotsHeard.Load(), "late": spotsLate.Load()}, // presses and lettings go of the mouse placed by what the hook heard, and by where the pointer had got to
		"overlay": overlayStateLocked(dpi),                                                // the overlay: on or off, how large its numbers are, what stands
		"halo":    haloStateLocked(),                                                      // the halo: listened for or not, up or not, what it says
		"kit":     kitStateLocked(),                                                       // the legend, the routines, the lists, and whether SCOPE, LOCK or SEND is on
	})
	mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	w.Write(b)
}

func handleWhat(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ID   int             `json:"id"`
		Part string          `json:"part"` // "to": the answer is about the far end of a selection
		What json.RawMessage `json:"what"`
		Alt  json.RawMessage `json:"alt"`
		Sel  string          `json:"sel"` // and this is the print between its two ends
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in) != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	if string(in.What) == "null" {
		in.What = nil
	}
	if string(in.Alt) == "null" {
		in.Alt = nil
	}
	mu.Lock()
	if _, st := stepLocked(in.ID); st != nil {
		switch {
		case in.Part != "to":
			st.What, st.Alt, st.Read = in.What, in.Alt, true
		case st.To != nil:
			st.To.What, st.To.Alt, st.To.Read = in.What, in.Alt, true
			st.Sel = clipTo(strings.TrimSpace(in.Sel), selMax)
		}
	}
	if mode != "rec" {
		saveLocked()
	}
	touchLocked()
	mu.Unlock()
}

// The page hands over a note written there, on the step: the same note the box takes. An empty one takes the note away.
func handleNote(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ID   int    `json:"id"`
		Note string `json:"note"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in) != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	mu.Lock()
	defer mu.Unlock()
	i, st := stepLocked(in.ID)
	if st == nil {
		http.Error(w, "no such step", http.StatusNotFound)
		return
	}
	if text := cleanNote(in.Note); st.Note != text {
		st.Note = text
		log.Printf("  step %d  note  %s", i+1, text)
		if mode != "rec" {
			saveLocked()
		}
		touchLocked()
	}
}

func handleRec(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	if r.URL.Query().Get("on") == "1" {
		wait := recWait // the wait that is set, if one is (/api/set) - unless the asker names one
		if r.URL.Query().Has("delay") {
			wait, _ = strconv.Atoi(r.URL.Query().Get("delay"))
		}
		startRecLocked(max(0, min(wait, 10000)), "(page)")
		return
	}
	if mode != "rec" {
		return
	}
	// stopped from the page: the click that pressed STOP is not a step. It is told by its window; where the window
	// could not be named, a step with no window that is under a second and a half old is taken to be that click.
	if n := len(steps); n > 0 && steps[n-1].Keys == nil && steps[n-1].Wheel == nil && steps[n-1].Win == "" && time.Since(lastDown) < 1500*time.Millisecond {
		id := steps[n-1].ID
		steps = steps[:n-1]
		keep := pending[:0]
		for _, c := range pending {
			if c.step != id {
				keep = append(keep, c)
			}
		}
		pending = keep
	}
	endRecLocked("FROM THE PAGE")
}

func handlePlay(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	if r.URL.Query().Get("on") != "1" {
		stopPlayLocked("stopped from the page")
		return
	}
	delay := playWait
	if r.URL.Query().Has("delay") {
		delay, _ = strconv.Atoi(r.URL.Query().Get("delay"))
	}
	if !startPlayLocked(max(0, min(delay, 10000)), "(page)") {
		http.Error(w, "nothing to play, or busy", http.StatusConflict)
	}
}

func handleStop(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	if mode == "play" {
		stopPlayLocked("stopped from the page")
	} else {
		endRecLocked("FROM THE PAGE")
	}
}

func handleClear(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	if mode != "idle" {
		http.Error(w, "busy", http.StatusConflict)
		return
	}
	steps, pending = nil, nil
	lastRun = map[string]any{}
	saveLocked()
	touchLocked()
}

// Whether the program may press a button, press a key or turn the wheel: only while a run is on. The hands ask this
// themselves, at the last moment, whoever has told them to press. So HOVER, and anything else the program does outside
// a run, can move the pointer and do nothing more - not by taking care, but because the hands will not: also where a
// later change to the program gets something wrong. Letting go is never refused: nothing is to stay held.
var refused int // how often the hands have been told to press outside a run, and have not

func pressOK() bool {
	mu.Lock()
	defer mu.Unlock()
	if mode == "play" {
		return true
	}
	refused++
	log.Printf("REFUSED    the hands were told to press with no run on, and have not")
	return false
}

// The hands move only while a run is on, and only for the run that asks.
func handleClick(w http.ResponseWriter, r *http.Request) {
	var in struct {
		X, Y   int
		Button string
		Count  int
		Mods   []string
		Tok    int
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in) != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	mu.Lock()
	ok := mode == "play" && in.Tok == playTok
	owed.on = false // the hands do something else: whatever the last turn of the wheel left undone is let go
	mu.Unlock()
	if !ok {
		http.Error(w, "no run is on", http.StatusConflict)
		return
	}
	switch in.Button {
	case "right":
	case "middle":
		in.Count = 1 // the wheel has no double click,
	default:
		in.Button, in.Count = "left", 1 // nor has the left button
	}
	barClear([2]int{in.X, in.Y})
	handsBusy(in.Button, true)
	defer handsBusy(in.Button, false)
	var held []int // the modifier keys the click was made under go down around it
	for _, name := range in.Mods {
		for _, p := range mods {
			if p.name == name {
				pressKey(p.l, true)
				held = append(held, p.l)
			}
		}
	}
	if len(held) > 0 {
		time.Sleep(40 * time.Millisecond)
	}
	injectClick(in.X, in.Y, in.Button, in.Count)
	if len(held) > 0 {
		time.Sleep(40 * time.Millisecond)
	}
	for i := len(held) - 1; i >= 0; i-- {
		pressKey(held[i], false)
	}
	log.Printf("  click %s %d,%d", strings.Join(append(in.Mods, in.Button), "+"), in.X, in.Y)
}

// The hands make a selection: down at one point, across to the other, up. As with a click, only while a run is on and
// only for the run that asks.
func handleDrag(w http.ResponseWriter, r *http.Request) {
	var in struct {
		X, Y, X2, Y2 int
		Button       string
		Count, Ms    int
		Mods         []string
		Tok          int
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in) != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	owedOff()
	on := func() bool {
		mu.Lock()
		defer mu.Unlock()
		return mode == "play" && in.Tok == playTok && r.Context().Err() == nil
	}
	if !on() {
		http.Error(w, "no run is on", http.StatusConflict)
		return
	}
	if in.Button != "right" {
		in.Button, in.Count = "left", 1
	}
	barClear([2]int{in.X, in.Y}, [2]int{in.X2, in.Y2})
	handsBusy(in.Button, true)
	defer handsBusy(in.Button, false)
	var held []int // the modifier keys the selection was made under go down around it
	for _, name := range in.Mods {
		for _, p := range mods {
			if p.name == name {
				pressKey(p.l, true)
				held = append(held, p.l)
			}
		}
	}
	if len(held) > 0 {
		time.Sleep(40 * time.Millisecond)
	}
	whole := dragHands(in.X, in.Y, in.X2, in.Y2, in.Button, in.Count, max(300, min(in.Ms, 1500)), on)
	if len(held) > 0 {
		time.Sleep(40 * time.Millisecond)
	}
	for i := len(held) - 1; i >= 0; i-- {
		pressKey(held[i], false)
	}
	if !whole {
		http.Error(w, "no run is on", http.StatusConflict)
		return
	}
	log.Printf("  selection %s %d,%d -> %d,%d", strings.Join(append(in.Mods, in.Button), "+"), in.X, in.Y, in.X2, in.Y2)
}

// What the hands do for a selection. The button goes down at the first point and is given a moment to be taken in;
// the cursor crosses to the second in small moves over ms - a jump would not be taken for a drag - and the button
// comes up where the cursor has got to. (Where count is 2 the first of two presses is clicked first: no macro asks
// for that since the left button stopped counting double clicks.) If the run stops on the way, the crossing is cut
// short; the button comes up either way. Every press and
// release is sent with its own point, so nothing that moves the cursor in between can make it land anywhere else.
func dragHands(x1, y1, x2, y2 int, button string, count, ms int, on func() bool) bool {
	injectMove(x1, y1)
	time.Sleep(60 * time.Millisecond)
	if count > 1 {
		injectButton(button, true, x1, y1)
		time.Sleep(50 * time.Millisecond)
		injectButton(button, false, x1, y1)
		time.Sleep(90 * time.Millisecond)
	}
	injectButton(button, true, x1, y1)
	time.Sleep(80 * time.Millisecond)
	n, whole, x, y := max(8, min(ms/15, 100)), true, x1, y1
	for i := 1; i <= n && whole; i++ {
		x, y = x1+(x2-x1)*i/n, y1+(y2-y1)*i/n
		injectMove(x, y)
		time.Sleep(time.Duration(ms/n) * time.Millisecond)
		whole = on()
	}
	if whole {
		time.Sleep(80 * time.Millisecond)
	}
	injectButton(button, false, x, y)
	return whole
}

// The hands turn the wheel over a point: as with a click, only while a run is on and only for the run that asks. The
// modifier keys the wheel was turned under go down around it - Ctrl and the wheel is not the wheel alone.
func handleWheel(w http.ResponseWriter, r *http.Request) {
	var in struct {
		X, Y, DY, DX int
		N, Ms        int
		Px           *int // how far the page went for this turn in the recording, where that was measured
		Mods         []string
		Tok          int
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in) != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	on := func() bool {
		mu.Lock()
		defer mu.Unlock()
		return mode == "play" && in.Tok == playTok && r.Context().Err() == nil
	}
	if !on() {
		http.Error(w, "no run is on", http.StatusConflict)
		return
	}
	out := turned{How: "plain", Want: -1}
	say := func() {
		b, _ := json.Marshal(out)
		w.Header().Set("Content-Type", "application/json")
		w.Write(b)
	}
	if in.DY == 0 && in.DX == 0 {
		say()
		return
	}
	barClear([2]int{in.X, in.Y}) // a wheel turned over the bar would turn nothing
	var held []int
	for _, name := range in.Mods {
		for _, p := range mods {
			if p.name == name {
				pressKey(p.l, true)
				held = append(held, p.l)
			}
		}
	}
	if len(held) > 0 {
		time.Sleep(40 * time.Millisecond)
	}
	whole := false
	if in.DX == 0 && (in.Px != nil || len(held) == 0) { // a turn up or down: the camera says how far the page goes for it
		// What the turn before this one left undone is added to this one, so that a row of turns ends where the
		// recording's row ended, not a little off for each of them.
		_, h := screenSize()
		mu.Lock()
		owe := 0
		if owed.on && abs(in.X-owed.x) <= roamOf(h) && abs(in.Y-owed.y) <= roamOf(h) {
			owe = owed.by
		}
		guess := owed.worth
		owed.on = false
		mu.Unlock()
		left, worth := 0, 0.0
		out, left, worth, whole = turnMeasured(in.X, in.Y, in.DY, in.N, in.Ms, in.Px, owe, guess, on)
		mu.Lock()
		owed.on, owed.x, owed.y, owed.by = whole && (out.How == "exact" || out.How == "near"), in.X, in.Y, left
		if worth > 0 {
			owed.worth = worth
		}
		mu.Unlock()
	} else {
		owedOff()
		whole = turnWheel(in.X, in.Y, in.DY, in.DX, in.N, in.Ms, on)
	}
	if len(held) > 0 {
		time.Sleep(40 * time.Millisecond)
	}
	for i := len(held) - 1; i >= 0; i-- {
		pressKey(held[i], false)
	}
	if !whole {
		http.Error(w, "no run is on", http.StatusConflict)
		return
	}
	log.Printf("  %s %+d,%+d at %d,%d  %s: the page went %d (recorded %d), %d more turns", strings.Join(append(in.Mods, "wheel"), "+"), in.DY, in.DX, in.X, in.Y, out.How, out.Moved, out.Want, out.Tries)
	say()
}

/* ---- a turn of the wheel on a run. The recording says how far the wheel went and, where the camera could follow it,
   how far that took the page. The hands turn the wheel as far, a few notches at a time so that the camera can keep
   up, and the odometer says how far the page has gone for it. Where that is not what the recording has, the wheel is
   turned on, or back, by as much as the page has just shown a notch to be worth - less than a notch at a time where
   the program under the cursor takes that - until the page is where the recording left it, or will go no further. A
   page that does not move at all is given the whole turn again, twice: it may not have been there yet.

   What came of it goes back to the page: exact, near (as near as this program's wheel gets), short (the page ran out),
   none (it never moved), about (the camera lost the page for part of the way, and that part was reckoned from what
   the wheel is worth), unread (the camera could not follow at all), free (the recording has no distance for this turn),
   plain (not a turn that is measured: sideways, or under a modifier key with no distance recorded). ---- */

const (
	turnTol    = 2               // px: a page this near to where the recording left it is there
	turnStride = 5               // the wheel is turned no further between two looks of the camera than takes the page one in this many of the screen's height
	turnTries  = 6               // how many times the wheel is turned again to get it there,
	turnMost   = 6 * time.Second // and how long is spent on that in all
)

type turned struct {
	How   string `json:"how"`
	Moved int    `json:"moved"` // how far the page went, the way the wheel was turned
	Want  int    `json:"want"`  // how far it went in the recording: -1 where that was not measured
	Tries int    `json:"tries"` // how many times the wheel was turned again
}

// the hands do something other than turn the wheel: what the last turn left undone is let go
func owedOff() {
	mu.Lock()
	owed.on = false
	mu.Unlock()
}

// what the odometer says right now
func odoNow() odoWord {
	mu.Lock()
	looked, newest := camLooked, int64(0)
	if latest != nil {
		newest = latest.id
	}
	mu.Unlock()
	return odoSay(looked, newest)
}

// the screen as the camera has it once it has looked after t - or as it last had it, if it does not look in time
func lookAfter(t time.Time, most time.Duration) *frame {
	end := time.Now().Add(most)
	for {
		mu.Lock()
		ok, f := camLooked.After(t), latest
		mu.Unlock()
		if ok || time.Now().After(end) {
			return f
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func turnMeasured(x, y, dy, n, ms int, want *int, owe int, guess float64, on func() bool) (turned, int, float64, bool) {
	out, left, worth, ok := turnTo(x, y, dy, n, ms, want, owe, guess, on)
	if out.How != "exact" && out.How != "near" {
		left = 0 // where the page is has not been made out: nothing to carry over
	}
	return out, left, worth, ok
}

// guess is what one unit of the wheel was worth, in pixels of page, the last time a turn on this run could tell: 0 if
// none has yet. What this turn finds it to be worth is handed back with what came of it.
func turnTo(x, y, dy, n, ms int, want *int, owe int, guess float64, on func() bool) (turned, int, float64, bool) {
	out := turned{How: "plain", Want: -1}
	goal := 0 // how far the page is to go, the way the wheel is turned: what the recording has, and what the turn before left undone
	way := sign(dy)
	if want != nil {
		out.Want = *want
		goal = *want + owe*way
	}
	odoStop()
	injectMove(x, y)
	time.Sleep(80 * time.Millisecond)
	ref := lookAfter(time.Now(), 4*camPeriod) // the screen with the cursor where the wheel is to turn: whatever lights up under it has lit up
	if ref == nil || x < 0 || y < 0 || x >= ref.w || y >= ref.h {
		return out, 0, 0, turnWheel(x, y, dy, 0, n, ms, on)
	}
	odoArm(ref, x, 0, 0)
	defer odoStop()
	notch := float64(ref.h) / 10 // a guess at how far one notch takes a page, until this one has shown it
	if want != nil && *want > 0 {
		notch = float64(*want) * 120 / float64(abs(dy))
	}
	atOnce := 120 * max(1, min(int(float64(ref.h)/turnStride/notch), 5)) // so much of the wheel at a time: what moves the page a fifth of the screen, and never more than five notches
	sent := 0
	worth := 0.0 // pixels of page for one unit of the wheel, as this page last showed: 0 until it has
	// how much of the wheel takes the page a fifth of the screen, going by what this page has done so far: 0 if it has
	// not been seen to move yet
	room := func() int {
		if worth > 0 {
			return max(30, int(float64(ref.h)/turnStride/worth))
		}
		if w := odoNow(); w.Any && w.Moved != 0 && sent != 0 {
			return max(30, int(float64(ref.h)/turnStride*float64(abs(sent))/float64(abs(w.Moved))))
		}
		return 0
	}
	// Where the camera has lost the page - it changed between two frames in some way that could not be read as a move -
	// the count cannot simply go on: how far the page went in that moment is not known. It is reckoned instead: so
	// much of the wheel has been turned, and a unit of the wheel is worth what it was last seen to be worth - on this
	// turn, on an earlier turn of this run, or in the recording. The odometer is set going again from there, on the
	// screen as it now is, and what follows is measured as before. The turn says that part of it was not seen.
	reckoned := false
	reckon := func() bool {
		// Not before the page has been seen to move at all: a film playing on a page at rest is a change that cannot
		// be read as a move either, and there is nothing to reckon in that.
		if w := odoNow(); w.Sure || want == nil || !w.Any {
			return w.Sure
		}
		per := worth
		if per <= 0 {
			per = guess
		}
		if per <= 0 {
			per = notch / 120
		}
		time.Sleep(odoRest) // whatever the page is in the middle of, let it finish
		mu.Lock()
		now := latest
		mu.Unlock()
		if now == nil {
			return false
		}
		odoStop()
		odoArm(now, x, 0, int(math.Round(float64(sent)*per)))
		reckoned = true
		return true
	}
	// the camera looks at what the last move of the wheel did, and the odometer at what the camera saw
	look := func(t time.Time) {
		for end := t.Add(3 * camPeriod); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
			mu.Lock()
			looked, newest := camLooked.After(t.Add(camPeriod/2)), int64(0)
			if latest != nil {
				newest = latest.id
			}
			mu.Unlock()
			odo.Lock()
			looked = looked && odo.seen >= newest
			odo.Unlock()
			if looked {
				return
			}
		}
	}
	// The wheel is turned in moves of the size the recording has - as r10 turned it: units is how far in all, k in
	// how many moves, gap how long between two of them. After the first move the camera looks, and from then on
	// whenever the wheel has gone as far as takes the page a fifth of the screen: much further than that between two
	// frames, and there may be too little of the page on both to say how far it went.
	send := func(units, k int, gap time.Duration) bool {
		done, since, most := 0, 0, 0
		for i := 1; i <= k; i++ {
			if !on() {
				return false
			}
			d := units*i/k - done
			if d == 0 {
				continue
			}
			t := time.Now()
			injectWheel(d, false)
			odoNudge()
			sent, done, since = sent+d, done+d, since+abs(d)
			if i == k {
				break
			}
			time.Sleep(gap)
			if since >= most {
				look(t)
				reckon()
				if since, most = 0, room(); most == 0 {
					most = atOnce
				}
			}
		}
		return true
	}
	// a turn made to put the page right: a notch at a time and what is left over in one move - or in smaller moves
	// than a notch, where one notch takes this page further than the camera can follow
	more := func(units int) bool {
		each := 120
		if r := room(); r > 0 && r < each {
			each = r
		}
		return send(units, max(1, (abs(units)+each-1)/each), 10*time.Millisecond)
	}
	rest := func() (odoWord, bool) { // wait for the page to come to rest, and say where it has got to
		for end := time.Now().Add(2500 * time.Millisecond); ; time.Sleep(20 * time.Millisecond) {
			if !on() {
				return odoWord{}, false
			}
			if w := odoNow(); w.Rest || time.Now().After(end) {
				return w, true
			}
		}
	}
	k := max(1, min(n, wheelMost, abs(dy)))
	if !send(dy, k, time.Duration(max(10, min(ms/k, 100)))*time.Millisecond) {
		return out, 0, 0, false
	}
	w, alive := rest()
	if !alive {
		return out, 0, 0, false
	}
	if !w.Sure && reckon() {
		w = odoNow()
	}
	out.Moved = w.Moved * way
	switch {
	case !w.Sure:
		out.How = "unread"
		return out, 0, 0, true
	case want == nil:
		out.How = "free"
		return out, 0, 0, true
	}
	if gone := sent * way; out.Moved > 0 && gone > 0 && !reckoned {
		worth = float64(out.Moved) / float64(gone)
	}
	coarse, probed, wall, stuck, began := false, false, false, 0, time.Now()
	for abs(goal-out.Moved) > turnTol && out.Tries < turnTries && time.Since(began) < turnMost && stuck < 2 {
		m, miss := out.Moved, goal-out.Moved
		units := dy // a page that has not moved at all gets the whole turn again
		if m != 0 || goal <= 0 {
			per := worth
			if per <= 0 {
				per = notch / 120 // not seen yet: what the recording has, or the guess
			}
			u := float64(miss) / per
			if coarse { // whole notches only - and not one more where the page is already within half a notch: it would only go as far past
				switch n := u / 120; {
				case math.Abs(n) > 0.5:
					u = math.Round(n) * 120
				case !probed:
					// Less than a notch did nothing. Either this page goes by steps and takes no less, or it has no
					// further to go. One whole notch says which: a page that goes by steps is brought back after.
					probed, u = true, math.Copysign(120, n)
				default:
					u = 0
				}
			}
			units = int(math.Round(u)) * way
		}
		if units == 0 {
			break // nearer than this wheel can take it
		}
		out.Tries++
		again := more
		if units == dy { // the whole turn again, as it was first made
			again = func(u int) bool { return send(u, k, time.Duration(max(10, min(ms/k, 100)))*time.Millisecond) }
		}
		if !again(units) {
			return out, 0, 0, false
		}
		if w, alive = rest(); !alive {
			return out, 0, 0, false
		}
		lost := !w.Sure
		if lost && reckon() {
			w = odoNow()
		}
		out.Moved = w.Moved * way
		if !w.Sure {
			out.How = "unread"
			return out, 0, 0, true
		}
		switch {
		case out.Moved != m:
			stuck = 0
			if got := float64(out.Moved-m) / float64(units*way); got > 0 && !lost {
				worth = got // what the wheel is worth here, by the turn that has just been made
			}
		case abs(units) < 120 && !coarse:
			coarse = true // less than a notch did nothing here: from now on, whole notches
		default:
			stuck++
			wall = wall || units*way > 0 // a notch or more, the way the page was to go, and it did not go
		}
	}
	miss := goal - out.Moved
	switch {
	case reckoned:
		out.How = "about"
	case abs(miss) <= turnTol:
		out.How = "exact"
	case out.Moved == 0 && goal > 0:
		out.How = "none"
	case wall && miss > 0:
		out.How = "short"
	default:
		out.How = "near"
	}
	return out, miss * way, worth, true
}

// What the hands do for a turn of the wheel. The cursor goes to the point and is given a moment to be taken in; then
// the wheel goes as far as it went, in as many moves as it came in - but no more than wheelMost of them, each making up
// the difference - spread over the time it took, no two moves closer together than 10 ms or further apart than 100.
// If the run stops on the way, the turn is cut short.
func turnWheel(x, y, dy, dx, n, ms int, on func() bool) bool {
	injectMove(x, y)
	time.Sleep(80 * time.Millisecond)
	k := max(1, min(n, wheelMost, abs(dy)+abs(dx)))
	pause := time.Duration(max(10, min(ms/k, 100))) * time.Millisecond
	doneY, doneX := 0, 0
	for i := 1; i <= k; i++ {
		if !on() {
			return false
		}
		toY, toX := dy*i/k, dx*i/k // how far the wheel is to have gone by this move
		if d := toY - doneY; d != 0 {
			injectWheel(d, false)
		}
		if d := toX - doneX; d != 0 {
			injectWheel(d, true)
		}
		doneY, doneX = toY, toX
		if i < k {
			time.Sleep(pause)
		}
	}
	return true
}

// One move of the hands on the keyboard. The ears hear the hands as well as the user, so an Esc that is part of the
// macro is marked as the hands' own: it must not stop the run it belongs to.
func pressKey(vk int, down bool) {
	if vk == vkStop {
		mu.Lock()
		if down {
			ownEsc = time.Now().Add(time.Hour)
		} else {
			ownEsc = time.Now().Add(250 * time.Millisecond)
		}
		mu.Unlock()
	}
	injectKey(vk, down)
}

type keyMove struct {
	at   int64 // ms from the start of the step
	vk   int
	down bool
}

// A typed step laid out as what the hands do and when. The rhythm is the recorded one, except that a pause with no key
// down is cut to idleMax and two moves are never closer than keyMin. A key that repeated while it was held goes down
// that many times. The hands never press a mouse button here, nor a key of the row.
func keyPlan(keys []Key) []keyMove {
	var mv []keyMove
	for _, k := range keys {
		if k.VK < 0x08 || k.VK > 0xFE || inRow(k.VK) {
			continue
		}
		n, ms := int64(max(k.N, 1)), max(k.Ms, 1)
		for i := int64(0); i < n; i++ {
			mv = append(mv, keyMove{k.T + ms*i/n, k.VK, true})
		}
		mv = append(mv, keyMove{k.T + ms, k.VK, false})
	}
	sort.SliceStable(mv, func(a, b int) bool { return mv[a].at < mv[b].at })
	held, last, clock := map[int]bool{}, int64(0), int64(0)
	for i := range mv {
		gap := mv[i].at - last
		last = mv[i].at
		switch {
		case i == 0:
			gap = 0
		case len(held) == 0 && gap > idleMax:
			gap = idleMax
		case gap < keyMin:
			gap = keyMin
		}
		clock += gap
		mv[i].at = clock
		if mv[i].down {
			held[mv[i].vk] = true
		} else {
			delete(held, mv[i].vk)
		}
	}
	return mv
}

// The hands type a plan. Cut short the moment the run stops; either way nothing is left down.
func typeKeys(plan []keyMove, on func() bool) bool {
	var held []int
	letGo := func() {
		for i := len(held) - 1; i >= 0; i-- {
			pressKey(held[i], false)
		}
		held = nil
	}
	t0 := time.Now()
	for _, m := range plan {
		for {
			if !on() {
				letGo()
				return false
			}
			left := time.Until(t0.Add(time.Duration(m.at) * time.Millisecond))
			if left <= 0 {
				break
			}
			if left > 25*time.Millisecond {
				left = 25 * time.Millisecond
			}
			time.Sleep(left)
		}
		pressKey(m.vk, m.down)
		at := -1
		for i, vk := range held {
			if vk == m.vk {
				at = i
			}
		}
		switch {
		case m.down && at < 0:
			held = append(held, m.vk)
		case !m.down && at >= 0:
			held = append(held[:at], held[at+1:]...)
		}
	}
	letGo()
	return true
}

// The hands type one typed step, and only for the run that asks. They refuse while this program's own page has the
// keyboard: the macro is not meant for it.
func handleKeys(w http.ResponseWriter, r *http.Request) {
	var in struct{ ID, Tok int }
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in) != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	owedOff()
	on := func() bool {
		mu.Lock()
		defer mu.Unlock()
		return mode == "play" && in.Tok == playTok && r.Context().Err() == nil
	}
	mu.Lock()
	var keys []Key
	for i := range steps {
		if steps[i].ID == in.ID {
			keys = append(keys, steps[i].Keys...)
		}
	}
	mu.Unlock()
	if !on() {
		http.Error(w, "no run is on", http.StatusConflict)
		return
	}
	if strings.Contains(focusTitle(), pageMark) {
		http.Error(w, "this page has the keyboard", http.StatusLocked)
		return
	}
	haloLetGo() // a run asked for on the halo: the key that asked may still be down
	if !typeKeys(keyPlan(keys), on) {
		http.Error(w, "no run is on", http.StatusConflict)
		return
	}
	log.Printf("  keys  %s", reads(keys))
}

// A wait the browser cannot throttle: the page asks, the program sleeps. Cut short the moment the run stops.
func handleWait(w http.ResponseWriter, r *http.Request) {
	ms, _ := strconv.Atoi(r.URL.Query().Get("ms"))
	tok, _ := strconv.Atoi(r.URL.Query().Get("tok"))
	if ms < 0 {
		ms = 0
	}
	if ms > 10000 {
		ms = 10000
	}
	end := time.Now().Add(time.Duration(ms) * time.Millisecond)
	for {
		mu.Lock()
		ok := mode == "play" && tok == playTok
		mu.Unlock()
		if !ok {
			http.Error(w, "no run is on", http.StatusConflict)
			return
		}
		left := time.Until(end)
		if left <= 0 || r.Context().Err() != nil {
			return
		}
		if left > 25*time.Millisecond {
			left = 25 * time.Millisecond
		}
		time.Sleep(left)
	}
}

func handleDone(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Tok     int    `json:"tok"`
		OK      bool   `json:"ok"`
		Msg     string `json:"msg"`
		Step    int    `json:"step"`
		Skipped []int  `json:"skipped"` // the steps the user had the run pass over, counted from 0
		ByHand  []int  `json:"byHand"`  // and the ones the user clicked for
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in) != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	mu.Lock()
	defer mu.Unlock()
	if mode != "play" || in.Tok != playTok {
		return
	}
	lastRun = map[string]any{"state": "done", "ok": in.OK, "msg": in.Msg, "step": in.Step}
	if len(in.Skipped) > 0 {
		lastRun["skipped"] = in.Skipped
	}
	if len(in.ByHand) > 0 {
		lastRun["byHand"] = in.ByHand
	}
	setModeLocked("idle", in.Msg)
}

func handleMacro(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	b := macroJSONLocked()
	mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	w.Write(b)
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" || !localHost(r.Host) {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(indexPage)
}

func handleJS(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(harnessJS)
}

// A newer copy of this program asks the one already running to step aside.
func handleQuit(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("X-Huella-Quit") != "1" {
		http.Error(w, "no", http.StatusForbidden)
		return
	}
	w.Header().Set("X-Huella", rev)
	go func() { time.Sleep(150 * time.Millisecond); os.Exit(0) }()
}

/* ---------------------------------------------------------------- start ---------------------------------------------------------------- */

func listen() net.Listener {
	for p := basePort; p < basePort+10; p++ {
		addr := fmt.Sprintf("127.0.0.1:%d", p)
		ln, err := net.Listen("tcp", addr)
		if err != nil && p == basePort {
			req, _ := http.NewRequest("POST", "http://"+addr+"/api/quit", nil)
			req.Header.Set("X-Huella-Quit", "1")
			c := http.Client{Timeout: 700 * time.Millisecond}
			if resp, e := c.Do(req); e == nil {
				resp.Body.Close()
				if resp.Header.Get("X-Huella") != "" {
					log.Printf("an earlier HUELLA was running: asked it to step aside")
					for i := 0; i < 25 && err != nil; i++ {
						time.Sleep(100 * time.Millisecond)
						ln, err = net.Listen("tcp", addr)
					}
				}
			}
		}
		if err == nil {
			port = p
			return ln
		}
	}
	log.Fatalf("no free port between %d and %d", basePort, basePort+9)
	return nil
}

func main() {
	log.SetFlags(log.Ltime)
	platInit()
	if len(os.Args) > 1 && os.Args[1] == "-names" { // not HUELLA, but its helper: the copy of this exe that asks Windows what things are called (names_windows.go)
		nameServe()
		return
	}
	if p, err := strconv.Atoi(os.Getenv("HUELLA_PORT")); err == nil && p > 0 {
		ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", p))
		if err != nil {
			log.Fatal(err)
		}
		port = p
		serve(ln)
		return
	}
	serve(listen())
}

func serve(ln net.Listener) {
	b := make([]byte, 16)
	rand.Read(b)
	token = hex.EncodeToString(b)
	loadMacro()
	kitLoadFile()

	inject := fmt.Sprintf(`<script>window.HUELLA={token:%q,rev:%q,mark:%q};</script><script src="/huella.js"></script>`, token, rev, pageMark)
	if i := bytes.LastIndex(linceHTML, []byte("</body>")); i >= 0 {
		indexPage = append(append(append([]byte{}, linceHTML[:i]...), inject...), linceHTML[i:]...)
	} else {
		indexPage = append(append([]byte{}, linceHTML...), inject...)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", handleIndex)
	mux.HandleFunc("/huella.js", handleJS)
	mux.HandleFunc("/api/next", guard(handleNext))
	mux.HandleFunc("/api/state", guard(handleState))
	mux.HandleFunc("/api/what", guard(handleWhat))
	mux.HandleFunc("/api/note", guard(handleNote))
	mux.HandleFunc("/api/rec", guard(handleRec))
	mux.HandleFunc("/api/play", guard(handlePlay))
	mux.HandleFunc("/api/stop", guard(handleStop))
	mux.HandleFunc("/api/clear", guard(handleClear))
	mux.HandleFunc("/api/click", guard(handleClick))
	mux.HandleFunc("/api/drag", guard(handleDrag))
	mux.HandleFunc("/api/wheel", guard(handleWheel))
	mux.HandleFunc("/api/keys", guard(handleKeys))
	mux.HandleFunc("/api/wait", guard(handleWait))
	mux.HandleFunc("/api/done", guard(handleDone))
	mux.HandleFunc("/api/at", guard(handleAt))
	mux.HandleFunc("/api/gate", guard(handleGate))
	mux.HandleFunc("/api/set", guard(handleSet))
	mux.HandleFunc("/api/macro", guard(handleMacro))
	mux.HandleFunc("/api/overlay", guard(handleOverlay))
	mux.HandleFunc("/api/zones", guard(handleZones))
	mux.HandleFunc("/api/halo", guard(handleHalo))
	mux.HandleFunc("/api/seen", guard(handleSeen))
	mux.HandleFunc("/api/kit", guard(handleKit))
	mux.HandleFunc("/api/scope", guard(handleScope))
	mux.HandleFunc("/api/lock", guard(handleLock))
	mux.HandleFunc("/api/load", guard(handleLoad))
	mux.HandleFunc("/api/send", guard(handleSend))
	mux.HandleFunc("/api/list", guard(handleList))
	mux.HandleFunc("/api/quit", handleQuit)
	platRoutes(mux)

	go camera()
	go poller()
	go keeper()
	go hoverLoop()
	go wheelEar()
	go odoRun()

	url := fmt.Sprintf("http://127.0.0.1:%d/", port)
	w, h := screenSize()
	log.Printf("HUELLA %s   %s   screen %dx%d", rev, url, w, h)
	log.Printf("RECORD and PLAY are on the page, and begin at once     any of F1-F11 ends a recording or stops a run     Esc stops a run     close this window to quit")
	log.Printf("a recording keeps every click - left, right and the wheel pressed down - every turn of the wheel, and every key     a click that travels before it lets go is kept as a selection")
	log.Printf("a note can be written on any step, on the page, once the recording is done")
	log.Printf("a run says where it is on a bar of its own     RESTART on it begins the run again     a step that cannot be done holds the run, and the bar asks: LOOK AGAIN, NEXT STEP or STOP")
	log.Printf("a held click is answered by clicking: the next click with that button counts as the step     double right-click in a run, then left-click, puts the bar there")
	log.Printf("OVERLAY, on the page, boxes every zone the reader finds on the screen and writes the x,y of its middle beside it     it stands aside while a recording or a run is on")
	log.Printf("NAMES, beside it, has what prints nothing of its own called what its program calls it: Windows is asked, by a second copy of this exe     LEGEND lists every such name, with its number, where the screen is empty")
	log.Printf("HOVER, when it is switched on, rests the pointer on each thing that still has no name and reads what comes up     only the pointer moves, only while the hands are off the mouse and the keys, and any touch stops it")
	log.Printf("the HALO: put the pointer in a corner of the screen, any of the four     a ring comes up round the pointer with its keys on it: 1 SCOPE, 2 LOCK, 3 LOAD, 4 SEND     a corner again puts it away")
	log.Printf("SCOPE looks over the window the pointer is in and leaves the legend: it says by the pointer where it is, and how it ended     LOCK records one routine, each click by the legend's name for it     LOAD takes a list of commands off the clipboard     SEND runs a list or a routine, with nothing read: Esc or any of F1-F11 stops it")
	log.Printf("while the halo is up the keyboard is its own: any key that is not on it puts it away, and no key reaches the program in front or a recording     clicks go through it")
	log.Printf("CLEAR ALL, on the page, wipes the slate: the legend, every routine, every list - and the names SCOPE has learnt")
	log.Printf("the macro is kept in %s", macroPath())
	if os.Getenv("HUELLA_NO_BROWSER") == "" {
		go func() { time.Sleep(400 * time.Millisecond); openBrowser(url) }()
	}
	log.Fatal(http.Serve(ln, mux))
}
