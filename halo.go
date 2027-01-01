// The halo: this program's own controls, on the screen, round the pointer.
//
// Until now the program was worked from its page, and - for want of anything better - with the function keys. The
// halo is the program's own thing: a ring round the pointer with a few keys written on it. It is asked for with the
// mouse and worked with the keyboard, and it takes nothing from either that it does not say it takes.
//
// It is asked for by putting the pointer in a corner of the screen: any of the four. A corner cannot be missed - the
// pointer stops there, however hard the mouse is thrown - and to tell that the pointer is in one takes no reading of
// how it got there: it is a comparison, made many times a second. The same move puts the halo away. (Until r28 it
// took two corners, the top left and then the bottom right. That move still asks, once: see haloPointerLocked.)
// A hand that has come to the corner for what is in it - the button that shuts a window - clicks there, and that
// click puts the halo away again as it goes through.
//
// While it is up it goes where the pointer goes. Nothing on it is pressed with the mouse: every click goes through it
// to whatever is under it, as if it were not there, and a click made under it while a recording is on is part of the
// macro like any other. What is on it is worked with the keys written on it. And while it is up the keyboard is the
// halo's: a key that is on it does what it says; any other key puts the halo away, and goes no further - not to the
// program in front, and not into a recording. Shift, Ctrl, Alt and Win are never the halo's, so a click under it can
// be made with any of them held; a key pressed under Ctrl or Alt is a chord meant for the program in front: it goes
// there as it is, and the halo goes. A key pressed under Win is Windows' own business, and the halo stays.
//
// What is on it is the four moves the program is worked in (kit.go), in the order they are made: 1 SCOPE, 2 LOCK,
// 3 LOAD, 4 SEND - and after 4, in place of those, what there is to send, each with its number. While a routine is
// being locked the halo is away and the keyboard is the user's; what stays by the pointer is its ring, in red, and a
// counter that fills as the routine does. When the LOCK is ended the halo asks what the routine is called, and for
// that once the keyboard types: a name, and Enter.
//
// It also says what stands under the pointer: the thing of the legend, where the pointer is on one - its name, and
// the x,y that clicks it, with a box round it - and failing that what LINCE makes of the thing there. For that the
// camera looks and the page reads while it is up, as for the overlay, and each reading is handed over. A thing is
// taken to be there still while the screen just round its box is as it was read; when that changes, the halo says
// nothing about it until the next reading.
//
// The camera is not to see any of this: the reader would read the halo's own print, and a click made under it would
// be answered from a picture with the halo in it. Unlike the overlay, the halo is for the person at the machine and
// for nobody else, so Windows is told to leave it out of every picture of the screen - this program's own, and every
// other program's. Where the user wants it in pictures all the same - to show it to somebody - or where Windows
// cannot leave it out, it is a plainer thing: the camera takes no frame while it is up, nothing is read for it, and
// it comes down for a recording.
//
// It is not up while a run is on. A run has its bar, and the keys the halo would take are keys the hands type.
//
// The ring is always round the pointer. Its keys stand by it - and at the edges of the screen they stop, all of them
// together, like a thing pushed against a wall: every key stays whole on the screen while the ring goes on to the
// edge with the pointer. So the halo can be read in the corner it was asked for from.
//
// The platform side puts it on the screen: three small windows that take no click and no key, each shown as a
// picture main hands over - every pixel, and how solid each pixel is. One is the box round the thing under the
// pointer; one the ring; one the keys, with what the halo says over them. main draws all three, in the type the
// overlay prints in (type.go).
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	haloSpan  = 2 * time.Second        // a corner has put the halo up, or away: for this long the other three are not listened to - a hand on its way from the one to another is asking once
	haloOwn   = 600 * time.Millisecond // the program itself has put the pointer somewhere: found there within this, it was not a hand that brought it
	haloLong  = 240                    // letters of a thing's print that are kept,
	haloSaid  = 26                     // and how many of them the halo itself says
	haloRim   = 3                      // pixels round a thing's box that are watched: while they are as they were read, the thing is taken to be there still
	haloPause = 33 * time.Millisecond  // the ring is drawn afresh no more often than this, however fast what it says changes
)

var (
	haloGround = [3]byte{0xF5, 0xF5, 0xF0} // the colours of the page, and of the bar
	haloInk    = [3]byte{0x1A, 0x1A, 0x1A}
	haloSoft   = [3]byte{0x8A, 0x8A, 0x86} // what cannot be had just now
	haloRed    = [3]byte{0xB3, 0x26, 0x1E} // a recording
	haloGreen  = [3]byte{0x1F, 0x7A, 0x33} // what is switched on
	haloGrey   = [3]byte{0x55, 0x55, 0x55} // the pointer over nothing that was read
	haloGold   = [3]byte{0xD4, 0xA8, 0x32} // the sigil's mark
)

// how near a corner of the screen counts as in it: more on a finer screen
func haloNook(screenH int) int { return max(3, screenH/270) }

// Which corner of the screen a point is in: 1 the top left, 2 the top right, 3 the bottom left, 4 the bottom right -
// or 0, none of them.
func haloCorner(x, y, sw, sh int) int {
	n := haloNook(sh)
	left, right := x >= 0 && x <= n, x <= sw-1 && x >= sw-1-n
	top, bottom := y >= 0 && y <= n, y <= sh-1 && y >= sh-1-n
	switch {
	case left && top:
		return 1
	case right && top:
		return 2
	case left && bottom:
		return 3
	case right && bottom:
		return 4
	}
	return 0
}

// A zone as the page hands it over for the halo: its box - left, top, right, bottom, the last pixel on each side -
// the point LINCE gives for it, its kind, its print and - where it has none - what LINCE says it stands beside.
type haloZone struct {
	B [4]int `json:"b"`
	P [2]int `json:"p"`
	T string `json:"t"`
	X string `json:"x"`
	N string `json:"n"`
}

// A key of the halo, as it is shown: the key, what it does, and how it is to look - "" plain; "on", what it names is
// switched on; "rec", a recording; "off", not to be had just now; or a kind of zone, for the thing under the pointer.
type haloKey struct {
	VK    int    `json:"vk"`
	K     string `json:"k"`
	Label string `json:"label"`
	Tone  string `json:"tone,omitempty"`
	Wide  int    `json:"wide,omitempty"` // its plate has room for this many letters at the least: a field that is typed into
}

// What comes with a key of the halo's, from whoever heard it: what the display is like; the window the pointer is in,
// and what it is called - SCOPE goes over that window; what is on the clipboard - LOAD takes that; and whether Shift
// was held, for a name that is being typed.
type haloHand struct {
	dpi   int
	box   [4]int
	title string
	lost  bool // there is no saying which window is meant
	clip  string
	shift bool
}

// One of the pictures the platform side shows. Gen counts every change to the picture itself: where only X and Y
// are new, the picture is moved and not drawn again.
type haloSprite struct {
	Gen  int
	Up   bool
	X, Y int
	W, H int
	Pix  []byte // blue, green, red and how solid, to the pixel, top row first; the colours already multiplied by how solid
}

// The halo's three pictures, lowest first: the box round the thing under the pointer; the ring round the pointer;
// and its keys, with what it says over them.
const (
	haloBox = iota
	haloRing
	haloKeys
)

// What the platform side is to have on the screen. It asks many times a second.
type haloView struct {
	Pics [3]haloSprite // the three pictures, each over the one before it
	Hide bool          // all are to be left out of every picture of the screen
	Hold bool          // the keyboard is the halo's: Windows is to hand its keys to this program and to no other
}

// how often a key has gone down while the halo was up: as the ears heard it, as Windows handed it over, and how many
// of those presses have been acted on. The two hear the same press; whichever hears it first has it acted on.
// handed: Windows has handed over the press that is still down - a key held until the keyboard repeats it is one
// press, however often it is handed over (Windows is asked not to; what stands in for Windows may not listen).
type haloEar struct {
	ears, own, done int
	handed          bool
}

var halo = struct {
	on      bool              // the corners are listened for: so it starts, and the page can switch that off
	up      bool              // it is on the screen
	show    bool              // the user wants it in pictures of the screen
	blind   bool              // this Windows cannot leave it out of them
	err     string            // why it cannot be put on the screen, when it cannot
	missed  int               // keys Windows would not hand over the last time: another program has them
	corner  int               // which corner the pointer was last found in: 1 to 4, as haloCorner counts them; 0, none; -1, it has not been looked for yet
	asked   int               // the corner that last put it up, or away,
	askedAt time.Time         // and when
	nook    bool              // it came up for a corner, and the pointer has not left that corner since
	grip    bool              // a button of the mouse is down, as the ears last heard: something is being dragged
	menu    string            // what is on it: "", the four moves; "send", what there is to send; "name", the name of a routine, being typed
	pick    []int             // "send": the lists on offer, by the figure that sends each
	naming  int               // "name": the routine it is the name of,
	text    string            // and what has been typed of it
	say     string            // something it has to say - how a SCOPE ended, what LOAD made of the clipboard -
	sayCol  [3]byte           // on this colour,
	sayAt   time.Time         // until then: over its ring while it is up, by the pointer while it is not
	aside   bool              // it is away, and something of it is by the pointer all the same: the counter of a LOCK, or what it has to say
	armedUp bool              // it is up through the wait before a LOCK asked for on the page: it goes when the routine begins
	haze    time.Time         // until then it may still be in a picture of the screen, though it is no longer meant to be: what the platform side is told takes a moment to show
	showAt  time.Time         // when it was last said whether it is to be in pictures of the screen
	leak    bool              // Windows said it would leave the halo out of pictures of the screen, and the camera has found it in its own: from then on this is a Windows that cannot (haloLeakLocked)
	leak1   time.Time         // the camera's first picture with the halo in it, where there has been one
	ptr     [2]int            // where the pointer was last found,
	screen  [2]int            // on a screen this big
	heard   map[int]*haloEar  // the keys that have gone down since it came up
	ate     map[int]time.Time // keys it took that are still down, and when each went down: the rest of such a press is not the program's in front, nor the macro's
	kept    bool              // Windows has its keys for it just now, as the platform side last said: it is up, or was a moment ago and one of those keys has yet to come up
	zones   []haloZone        // the newest reading the page has handed over,
	zf      *frame            // and the frame it was read from
	sent    *frame            // the frame the page was last handed while the halo wanted readings
	at      *haloZone         // what stands under the pointer, where that is known
	keys    []haloKey         // the keys on it, as it shows them now,
	hub     string            // and what it says of the thing under the pointer
	pics    [3]haloSprite     // its three pictures,
	drawn   [3]string         // what each of them was drawn from,
	keysAt  time.Time         // and when its keys were last drawn
	anchor  [2]int            // the pixel of the picture of its keys that the pointer belongs on, where the keys have room to stand as they like to,
	radius  int               // and how far from the pointer the ring runs
}{on: true, corner: -1, ate: map[int]time.Time{}}

// The keys the halo takes while it is up: the board, less the keys that are held for something else - Shift, Ctrl,
// Alt and Win - the three locks, Print Screen and Pause, the keys that turn the sound up and down, and F12 and
// beyond, which are not this program's to take. (The row, F1 to F11, was never on the board.)
var haloBoard = func() []int {
	var ks []int
	for _, vk := range board {
		switch {
		case modOf(vk) != "", vk == 0x14, vk == 0x90, vk == 0x91, vk == 0x2C, vk == 0x13:
		case vk >= 0x7B && vk <= 0x87, vk >= 0xA6 && vk <= 0xB7:
		default:
			ks = append(ks, vk)
		}
	}
	return ks
}()

var haloTakes = func() (t [256]bool) {
	for _, vk := range haloBoard {
		t[vk] = true
	}
	return
}()

/* ---------------------------------------------------------------- up and down ---------------------------------------------------------------- */

// The camera has the halo in its pictures: the user wants it in pictures, or Windows cannot leave it out.
func haloSeenLocked() bool { return halo.show || halo.blind }

// The halo wants the screen read: it is up, and the camera is kept from it.
func haloReadsLocked() bool { return halo.up && !haloSeenLocked() && mode != "play" }

// The halo is in the camera's picture, or may be: no picture taken now is anybody's frame.
func haloInPictureLocked(now time.Time) bool {
	return halo.up && haloSeenLocked() || now.Before(halo.haze)
}

// Windows is asked to leave the halo out of every picture of the screen, and says whether it can (plat_windows.go).
// Whether it then does is looked for where it would show: in this program's own pictures. It matters more since r29:
// while SCOPE goes round, what it is doing is said on a plate by the pointer - and a plate the camera had in its
// pictures would be read as the label of every thing the pointer rests on.
//
// So the plate - the keys, or what is said by the pointer - is held against each picture the camera takes, where it
// stands: a few hundred of its dots, the print's and the ground's. Found there dot for dot, the halo is in that
// picture, and the picture is nobody's frame. Found so twice, a moment apart, this is a Windows that does not leave
// it out, whatever it said: from then on the halo is the plainer thing it is where Windows cannot (haloSeenLocked) -
// nothing is read while it is up, and nothing is by the pointer while SCOPE reads. Once is not enough: Windows may
// take a moment to do as it was told. Said back: the halo is in this picture.
func haloLeakLocked(px []byte, w, h int, shot time.Time) bool {
	p := &halo.pics[haloKeys]
	if haloSeenLocked() || shot.Before(halo.haze) || shot.Sub(halo.showAt) < time.Second || !p.Up || len(p.Pix) < p.W*p.H*4 || len(px) < w*h*4 {
		return false
	}
	n, same := 0, 0
	inks := map[[3]byte]int{}
	for y := 1; y < p.H; y += 2 {
		for x := 1; x < p.W; x += 3 {
			j, sx, sy := (y*p.W+x)*4, p.X+x, p.Y+y
			if p.Pix[j+3] != 255 || sx < 0 || sy < 0 || sx >= w || sy >= h {
				continue // a dot that is not solid is not the plate's alone; and one off the screen is in no picture
			}
			n++
			inks[[3]byte{p.Pix[j], p.Pix[j+1], p.Pix[j+2]}]++
			if i := (sy*w + sx) * 4; px[i] == p.Pix[j] && px[i+1] == p.Pix[j+1] && px[i+2] == p.Pix[j+2] {
				same++
			}
		}
	}
	two := 0 // print and ground both: a plate of one colour could be a dark screen
	for _, k := range inks {
		if k >= 12 {
			two++
		}
	}
	if n < 100 || two < 2 || same*50 < n*49 {
		return false
	}
	switch {
	case halo.leak1.IsZero() || shot.Sub(halo.leak1) > 10*time.Second:
		halo.leak1 = shot
	case shot.Sub(halo.leak1) >= 250*time.Millisecond:
		halo.leak, halo.blind, halo.haze = true, true, time.Now().Add(haloHaze)
		log.Printf("  the halo: Windows was asked to leave it out of pictures of the screen, and the camera has found it in its own - from here on nothing is read while it is up, nothing is by the pointer while SCOPE reads, and it comes down for a recording")
		haloModeLocked()
		touchLocked()
	}
	return true
}

const (
	haloHaze = 200 * time.Millisecond // how long the platform side is given to take it off the screen, or out of the pictures
	haloGrip = 3 * time.Second        // a key the halo took is taken to have come up after this long, whatever Windows says of it: the keyboard is never kept for a key that is stuck
	// A key of the halo's is heard of twice: Windows hands it over, and the ears find it down. Where Windows was first
	// the ears are given this long to find it - and a press they never find, one too short for them, is taken to be
	// over after it.
	haloSettle = 250 * time.Millisecond
)

// The halo may be put up just now: not during a run - and, where the camera cannot be kept from it, only while
// nothing else is on.
func haloMayLocked() bool {
	return halo.err == "" && mode != "play" && (mode == "idle" || !haloSeenLocked())
}

func haloUpLocked(why string) bool {
	if halo.up || !haloMayLocked() || halo.err != "" { // where it cannot be put on the screen it is not up: it would take the keyboard, and show nothing
		return false
	}
	halo.up, halo.menu, halo.pick, halo.text, halo.naming = true, "", nil, "", 0
	halo.heard = map[int]*haloEar{}
	halo.zones, halo.zf, halo.sent, halo.at = nil, nil, nil, nil
	halo.drawn = [3]string{}
	if mode == "idle" && !overlay.on && !haloSeenLocked() {
		latest, before = nil, nil // the camera has been off: what it last saw is not this screen
	}
	log.Printf("halo up    %s", why)
	touchLocked()
	return true
}

func haloDownLocked(why string) {
	if !halo.up {
		return
	}
	if haloSeenLocked() {
		halo.haze = time.Now().Add(haloHaze)
	}
	if halo.menu == "name" { // put away with a name half typed: what there is of it is the name
		haloNamedLocked()
	}
	halo.up, halo.menu, halo.pick, halo.nook = false, "", nil, false
	halo.zones, halo.zf, halo.sent, halo.at = nil, nil, nil, nil
	for i := range halo.pics {
		halo.pics[i].Up, halo.pics[i].Pix = false, nil
	}
	halo.keys, halo.hub = nil, ""
	log.Printf("halo down  %s", why)
	touchLocked()
}

// A recording or a run begins, or ends. The halo is not up while a run is on; and where the camera cannot be kept
// from it, not while a recording is on either.
func haloModeLocked() {
	if mode != "idle" {
		halo.say = "" // what it had to say was about the last thing done: another has begun
	}
	if halo.up && !haloMayLocked() {
		haloDownLocked("it stands aside: " + map[string]string{"play": "a run is on", "rec": "a recording is on, and the camera would have it in its pictures"}[mode])
	}
}

// Where the pointer is, each time the platform side asks what to show. From that: whether the halo has been asked
// for, or asked away - the pointer has come into a corner of the screen, any of the four.
//
// It is a hand that asks, with nothing held. A pointer the program itself has put in a corner - the hands in a run,
// SCOPE or HOVER going round, or putting the pointer back where it was found - asks for nothing; nor does a mouse
// with a button down, which is dragging something there. And it is the coming that asks: a pointer left lying in a
// corner asks once.
//
// The move that asked until r28 - the top left corner, and then the bottom right - still asks, and once: for a moment
// after one corner has been answered the other three are not listened to (haloSpan), so a hand on its way from the
// one to another is answered at the first. The corner that was answered is listened to all the while: a halo that
// came up by mistake goes away the way it came.
func haloPointerLocked(x, y, sw, sh int, now time.Time) {
	c, was := haloCorner(x, y, sw, sh), halo.corner
	halo.corner = c
	if c == 0 {
		halo.nook = false
		return
	}
	if c == was || was < 0 { // lying there still - or found there by the first look of all, which nobody has asked anything by
		return
	}
	// Whether the program put it there. In a run, it did. Otherwise the walker (hover.go) says where it last put the
	// pointer, and when: found there, soon after, it was the walker's doing. Found anywhere else while the walker is
	// going round, a hand has the mouse, and the walker is about to find that out for itself.
	put := abs(x-hover.put[0]) <= 3 && abs(y-hover.put[1]) <= 3 && (hover.going || now.Sub(hover.putAt) < haloOwn)
	if mode == "play" || put || halo.grip || !halo.on {
		return
	}
	if c != halo.asked && now.Sub(halo.askedAt) < haloSpan {
		return
	}
	if halo.up {
		halo.asked, halo.askedAt = c, now
		haloDownLocked("with a corner")
	} else if haloUpLocked("a corner") {
		halo.asked, halo.askedAt, halo.nook = c, now, true
	}
}

// A button of the mouse has gone down. Where the halo has only just come up for a corner and the pointer is in that
// corner still, the hand came for what is in the corner, not for the halo: the halo goes, and the click goes where
// it was going, as every click does.
func haloClickLocked() {
	if halo.up && halo.nook && halo.menu == "" {
		haloDownLocked("a click in the corner it came up for: the hand came for what is there")
	}
}

/* ---------------------------------------------------------------- the keys ---------------------------------------------------------------- */

func haloEarLocked(vk int) *haloEar {
	if halo.heard == nil {
		halo.heard = map[int]*haloEar{}
	}
	h := halo.heard[vk]
	if h == nil {
		h = &haloEar{}
		halo.heard[vk] = h
	}
	return h
}

// The ears have heard a key of the board go down, with those modifier keys held - or have found it up, having had it
// down at their last look (seen) or not. Said back: the press is the halo's own, and no part of a macro.
func haloHeard(vk int, down, seen bool, held []string) bool {
	if vk < 0 || vk > 255 {
		return false
	}
	if modOf(vk) != "" { // Shift, Ctrl, Alt, Win: never the halo's, and they go where they always go - a click under it can be made with one held - but pressed while it is up they are no part of what a macro types
		mu.Lock()
		defer mu.Unlock()
		return down && halo.up
	}
	if !haloTakes[vk] {
		return false
	}
	var in haloHand
	if down {
		in = haloHandFor(vk)
		for _, m := range held {
			in.shift = in.shift || m == "shift"
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if !down {
		// Up - and let go of, where the ears have had it down. Where they have not, Windows handed the press over
		// before its table of keys said so: they are waited for, a moment.
		if at, held := halo.ate[vk]; held && (seen || time.Since(at) > haloSettle) {
			haloFreeLocked(vk)
		}
		return false
	}
	if !halo.up {
		// The halo is away. This is the press that put it away, heard once more - or a key that went down before
		// that one came up, while Windows still had the keys for the halo and handed this one to no program either:
		// alone or under Shift, that is, which is how Windows has them.
		if _, own := halo.ate[vk]; own {
			return true
		}
		for _, m := range held {
			if m != "shift" {
				return false
			}
		}
		return halo.kept
	}
	for _, m := range held {
		if m == "win" { // a key pressed under Win is Windows' own business - a picture of the screen, another desktop - and has gone there: the halo is none the wiser, and stays
			return false
		}
	}
	for _, m := range held {
		if m != "shift" { // a chord under Ctrl or Alt: it is meant for the program in front, and has gone there
			haloDownLocked("with a chord: " + strings.ToUpper(strings.Join(held, "+")) + "+" + keyName(vk))
			return false
		}
	}
	h := haloEarLocked(vk)
	h.ears++
	haloPressLocked(vk, h, in)
	return true
}

// What goes with a key, asked of Windows before anything is held up: only the keys that want it are asked for it.
func haloHandFor(vk int) haloHand {
	in := haloHand{dpi: screenDPI()}
	switch vk {
	case '1', 0x61:
		// SCOPE: the window the pointer is in. But a pointer still in a corner of the screen - where the halo was
		// asked for - points at nothing: at the taskbar, as often as not. Then it is the window in front that is
		// meant. This program's own page is never meant.
		x, y := cursorPos()
		sw, sh := screenSize()
		in.box, in.title = windowBox(x, y), windowTitleAt(x, y)
		if haloCorner(x, y, sw, sh) != 0 {
			in.box, in.title = frontBox(), focusTitle()
			in.lost = in.box[2] <= 0
		}
		in.lost = in.lost || strings.Contains(strings.ToUpper(in.title), pageMark)
	case '3', 0x63: // LOAD: what is on the clipboard
		in.clip = clipText()
	}
	return in
}

// Windows has handed over a key it kept from every other program for the halo: alone, or under Shift.
func haloOwnKey(vk int, shift bool) {
	if vk < 0 || vk > 255 || !haloTakes[vk] {
		return
	}
	in := haloHandFor(vk)
	in.shift = shift
	mu.Lock()
	defer mu.Unlock()
	if !halo.up {
		return
	}
	h := haloEarLocked(vk)
	if _, held := halo.ate[vk]; held && h.handed { // still down, and handed over before: the keyboard is repeating it
		return
	}
	h.handed = true
	h.own++
	haloPressLocked(vk, h, in)
}

// A key the halo took has come up, or is taken to have: it is the user's again.
func haloFreeLocked(vk int) {
	delete(halo.ate, vk)
	if h := halo.heard[vk]; h != nil {
		h.handed = false
	}
}

// A key of the row went down while the halo was up. It is not the halo's - while a recording is on it is the row's,
// and has ended that; the rest of the time it has gone to the program in front - and like any key that is not on the
// halo it puts the halo away.
func haloRowKey(vk int) {
	mu.Lock()
	defer mu.Unlock()
	haloDownLocked("with " + keyName(vk))
}

// One press of one key while the halo is up: acted on the first time it is heard of, by whoever hears of it.
func haloPressLocked(vk int, h *haloEar, in haloHand) {
	if _, held := halo.ate[vk]; !held {
		halo.ate[vk] = time.Now()
	}
	n := max(h.ears, h.own)
	if n <= h.done {
		return
	}
	h.done = n
	haloShedLocked()
	now := time.Now()
	if vk >= 0x60 && vk <= 0x69 { // the figures at the side of the keyboard are figures like the others
		vk = '0' + vk - 0x60
	}
	switch halo.menu {
	case "name": // a routine's name is being typed: every key is a letter of it, or ends it
		haloTypeLocked(vk, in.shift)
		return
	case "send": // which? - a figure that is on it sends that list; anything else puts the halo away
		if i := vk - '1'; i >= 0 && i < len(halo.pick) {
			id := halo.pick[i]
			haloDownLocked("a list is sent")
			if !sendStartLocked(id, 0, "(halo)") {
				haloSayLocked("THAT ONE IS NOT THERE ANY MORE", haloRed, 4*time.Second)
			}
			return
		}
		haloDownLocked("with " + keyName(vk))
		return
	}
	switch vk {
	case '1': // SCOPE - or, while one is on, the end of it. Either way the halo has said its piece about the last one
		switch {
		case scopeStopLocked(now):
		case mode == "idle" && in.lost:
			haloSayLocked("PUT THE POINTER IN THE WINDOW TO LOOK OVER, THEN 1", haloGrey, 6*time.Second)
		case mode == "idle":
			scopeStartLocked(in.box, in.title, in.dpi, now, "(halo)") // the halo goes: the pointer is the walk's
		}
	case '2': // LOCK - or the end of one, or of any recording
		switch {
		case mode == "rec": // the halo stays, and asks what the routine is called
			endRecLocked("FROM THE HALO")
		case mode == "idle" && scope.on:
			haloSayLocked("SCOPE IS STILL ON: 1 STOPS IT", haloGrey, 4*time.Second)
		case mode == "idle":
			if lockStartLocked(0, "(halo)  lock") {
				haloDownLocked("a routine is being locked: the keyboard is the user's")
			}
		}
	case '3': // LOAD: what is on the clipboard
		switch {
		case mode != "idle" || scope.on:
		case strings.TrimSpace(in.clip) == "":
			haloSayLocked("THERE IS NOTHING ON THE CLIPBOARD TO LOAD", haloRed, 5*time.Second)
		case kitLoadLocked(in.clip, "the clipboard", halo.screen[0], halo.screen[1]):
			haloSayLocked(kit.said, haloGreen, 6*time.Second)
		default:
			haloSayLocked(kit.said, haloRed, 8*time.Second)
		}
	case '4': // SEND: which? The lists a chat wrote, the newest first, and then the routines
		if mode != "idle" || scope.on {
			break
		}
		offer := kitOfferLocked()
		if len(offer) == 0 {
			haloSayLocked("NOTHING TO SEND YET: LOCK A ROUTINE, OR LOAD A LIST", haloGrey, 5*time.Second)
			break
		}
		halo.menu, halo.pick, halo.say = "send", nil, ""
		for i, l := range offer {
			if i >= 7 {
				break
			}
			halo.pick = append(halo.pick, l.ID)
		}
	default:
		haloDownLocked("with " + keyName(vk))
	}
}

// A key, while the halo asks what a routine is called: a letter of the name; Backspace, which takes the last one
// back; Enter, which says that is the name - the halo stays, for the next thing; or Esc, which lets the routine keep
// the name it was given, and puts the halo away. Any other key does nothing.
func haloTypeLocked(vk int, shift bool) {
	switch vk {
	case 0x0D:
		haloNamedLocked()
	case 0x1B:
		halo.text = ""
		haloDownLocked("with ESC")
	case 0x08:
		if r := []rune(halo.text); len(r) > 0 {
			halo.text = string(r[:len(r)-1])
		}
	default:
		if p := usPrint(vk, shift); p != "" && len(halo.text) < nameLong && (p != " " || halo.text != "") {
			halo.text += p
		}
	}
}

// The halo asks what a routine is called. Where it is away it comes up for that - if it is listened for at all, and
// can be shown.
func haloNameLocked(id int) {
	if !halo.up && !(halo.on && haloUpLocked("to ask what the routine is called")) {
		haloSayLocked(fmt.Sprintf("LOCKED %q", kitListLocked(id).Name), haloGreen, 5*time.Second)
		return
	}
	halo.menu, halo.naming, halo.text, halo.pick, halo.say = "name", id, "", nil, ""
	touchLocked()
}

// What was typed is the routine's name - or, where nothing was, the routine keeps the one it has.
func haloNamedLocked() {
	id, name := halo.naming, strings.TrimSpace(halo.text)
	halo.menu, halo.naming, halo.text = "", 0, ""
	if name != "" {
		kitRenameLocked(id, name)
	}
	if l := kitListLocked(id); l != nil {
		haloSayLocked(fmt.Sprintf("LOCKED %q: %d COMMAND%s", l.Name, len(l.Cmds), plural(len(l.Cmds))), haloGreen, 5*time.Second)
	}
	touchLocked()
}

// A routine has been thrown away on the page: the halo is not left asking for its name.
func haloForgetLocked(id int) {
	if halo.menu == "name" && halo.naming == id {
		halo.menu, halo.naming, halo.text = "", 0, ""
	}
	keep := halo.pick[:0]
	for _, p := range halo.pick {
		if p != id {
			keep = append(keep, p)
		}
	}
	halo.pick = keep
}

// The halo has something to say, for that long: over its ring while it is up, by the pointer while it is not.
func haloSayLocked(text string, col [3]byte, d time.Duration) {
	halo.say, halo.sayCol, halo.sayAt = strings.ToUpper(typeFit(text)), col, time.Now().Add(d)
}

// A modifier pressed for a key of the halo's - Shift held, then R - is no part of a macro either: where the step being
// typed holds nothing but such keys, it goes, and the clock goes back to where it was.
func haloShedLocked() {
	st := typingLocked()
	if st == nil {
		return
	}
	for _, k := range st.Keys {
		if modOf(k.VK) == "" || !k.lone {
			return
		}
	}
	recMark = st.t0.Add(-time.Duration(st.Gap) * time.Millisecond)
	steps, typing = steps[:len(steps)-1], 0
	touchLocked()
}

/* ---------------------------------------------------------------- what is under the pointer ---------------------------------------------------------------- */

// The screen just round a box is the same in two pictures: the thing in the box has not gone anywhere. What is inside
// the box may have changed - a button lit under the pointer is the same button.
func haloStill(a, b *frame, box [4]int) bool {
	w, h := a.w, a.h
	x0, x1 := max(box[0]-haloRim, 0), min(box[2]+haloRim, w-1)
	same := func(y, xa, xb int) bool {
		if y < 0 || y >= h || xb < xa {
			return true
		}
		i, j := (y*w+xa)*4, (y*w+xb+1)*4
		return bytes.Equal(a.px[i:j], b.px[i:j])
	}
	for d := 1; d <= haloRim; d++ {
		if !same(box[1]-d, x0, x1) || !same(box[3]+d, x0, x1) {
			return false
		}
	}
	for y := max(box[1], 0); y <= min(box[3], h-1); y++ {
		if !same(y, x0, min(box[0]-1, w-1)) || !same(y, max(box[2]+1, 0), x1) {
			return false
		}
	}
	return true
}

// What stands under the pointer: the smallest zone of the newest reading that holds it - if the screen round that
// zone is still as it was read.
func haloUnderLocked(x, y int) {
	halo.at = nil
	zf := halo.zf
	if !haloReadsLocked() || zf == nil || latest == nil || latest.w != zf.w || latest.h != zf.h {
		return
	}
	var best *haloZone
	area := 0
	for i := range halo.zones {
		z := &halo.zones[i]
		if x < z.B[0] || x > z.B[2] || y < z.B[1] || y > z.B[3] {
			continue
		}
		if a := (z.B[2] - z.B[0] + 1) * (z.B[3] - z.B[1] + 1); best == nil || a < area {
			best, area = z, a
		}
	}
	if best != nil && (latest == zf || haloStill(latest, zf, best.B)) {
		halo.at = best
	}
}

// The page hands over a reading for the halo: the zones LINCE found on one frame, each with its print.
func handleSeen(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Frame int64      `json:"frame"`
		Zones []haloZone `json:"zones"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<22)).Decode(&in) != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	if len(in.Zones) > overlayMost {
		in.Zones = in.Zones[:overlayMost]
	}
	keep := in.Zones[:0]
	for _, z := range in.Zones {
		b := z.B
		if b[2] < b[0] || b[3] < b[1] {
			continue
		}
		if z.P[0] < b[0] || z.P[0] > b[2] || z.P[1] < b[1] || z.P[1] > b[3] { // no point of LINCE's came with it: the middle, as LINCE works it out
			z.P = [2]int{(b[0] + b[2] + 2) / 2, (b[1] + b[3] + 2) / 2}
		}
		z.X, z.N = clipTo(strings.Join(strings.Fields(z.X), " "), haloLong), clipTo(strings.Join(strings.Fields(z.N), " "), haloLong)
		keep = append(keep, z)
	}
	mu.Lock()
	defer mu.Unlock()
	var f *frame
	for _, c := range []*frame{halo.sent, latest, before, overlay.sent} {
		if c != nil && c.id == in.Frame {
			f = c
			break
		}
	}
	if !haloReadsLocked() || f == nil {
		http.Error(w, "not now", http.StatusConflict)
		return
	}
	halo.zones, halo.zf = keep, f
}

/* ---------------------------------------------------------------- what it shows ---------------------------------------------------------------- */

// The keys on the halo, in the order they are given their places - by the clock, from five: the four moves, in the
// order they are made. Or, once SEND has been asked for, what there is to send, each under its figure. Or, while a
// routine's name is asked for, the name as far as it has been typed, and the key that says it is done.
func haloKeysLocked(now time.Time) []haloKey {
	switch halo.menu {
	case "name":
		return []haloKey{{VK: 0, K: "NAME", Label: halo.text + "_", Wide: 18}, {VK: 0x0D, K: "ENTER", Label: "SAVE", Tone: "on"}}
	case "send":
		ks := make([]haloKey, 0, len(halo.pick))
		for i, id := range halo.pick {
			k := haloKey{VK: '1' + i, K: string(rune('1' + i)), Label: "?", Tone: "off"}
			if l := kitListLocked(id); l != nil {
				k.Label, k.Tone = haloClip(typeFit(l.Name), 24), ""
				if l.From == "load" {
					k.Tone = "on" // what a chat wrote; a routine, shown by hand, is plain
				}
			}
			ks = append(ks, k)
		}
		return ks
	}
	idle := mode == "idle" && !scope.on && !scope.arming
	sc := haloKey{VK: '1', K: "1", Label: "SCOPE"}
	switch {
	case scope.on || scope.arming:
		sc.Label, sc.Tone = "STOP SCOPE", "on"
	case mode != "idle":
		sc.Tone = "off"
	}
	lk := haloKey{VK: '2', K: "2", Label: "LOCK"}
	switch {
	case mode == "rec" && now.Before(armUntil):
		lk.Label, lk.Tone = "CALL OFF", "rec"
	case mode == "rec" && lock.on:
		lk.Label, lk.Tone = "END LOCK", "rec"
	case mode == "rec":
		lk.Label, lk.Tone = "END RECORDING", "rec"
	case !idle:
		lk.Tone = "off"
	}
	ld := haloKey{VK: '3', K: "3", Label: "LOAD"}
	sn := haloKey{VK: '4', K: "4", Label: "SEND"}
	if !idle {
		ld.Tone, sn.Tone = "off", "off"
	} else if len(kit.lists)+len(kit.routines) == 0 {
		sn.Tone = "off"
	}
	return []haloKey{sc, lk, ld, sn}
}

func haloClip(s string, n int) string {
	if len(s) > n {
		return strings.TrimSpace(s[:n-2]) + ".."
	}
	return s
}

// What the halo says over its ring, and on what colour: what it is asking; or something it has to say, for as long
// as that is said; or how long until a recording begins; or what the pointer is on - the thing of the legend, by its
// name, or failing that what LINCE makes of the thing there, on LINCE's colour for that kind - and the x,y that clicks
// it; or, over nothing that is known, where the pointer is.
func haloHubLocked(x, y int, now time.Time) (string, [3]byte) {
	switch {
	case halo.menu == "name":
		return "WHAT IS THIS ROUTINE CALLED?", haloInk
	case halo.menu == "send":
		return "SEND WHICH?", haloInk
	case mode == "rec" && now.Before(armUntil):
		return "RECORDING IN " + strconv.Itoa(int(armUntil.Sub(now)/time.Second)+1), haloRed
	case halo.say != "" && now.Before(halo.sayAt):
		return halo.say, halo.sayCol
	case scope.on:
		return scopeSaysLocked(now)
	}
	if e := legendAtLocked(x, y); e != nil {
		return typeFit(e.Name) + " " + strconv.Itoa(e.X) + "," + strconv.Itoa(e.Y), haloInk
	}
	if z := halo.at; z != nil {
		s := strings.ToUpper(typeFit(z.T))
		switch {
		case z.X != "":
			s += ` "` + haloClip(typeFit(z.X), haloSaid) + `"`
		case z.N != "":
			s += " " + haloClip(typeFit(z.N), haloSaid+10)
		}
		return s + " " + strconv.Itoa(z.P[0]) + "," + strconv.Itoa(z.P[1]), overlayColour(z.T)
	}
	return strconv.Itoa(x) + "," + strconv.Itoa(y), haloGrey
}

// A picture being drawn: four bytes to the pixel - blue, green, red, and how solid.
type haloPic struct {
	w, h int
	px   []byte
}

func (p *haloPic) fill(x, y, w, h int, c [3]byte) {
	for yy := max(y, 0); yy < min(y+h, p.h); yy++ {
		for xx := max(x, 0); xx < min(x+w, p.w); xx++ {
			i := (yy*p.w + xx) * 4
			p.px[i], p.px[i+1], p.px[i+2], p.px[i+3] = c[2], c[1], c[0], 255
		}
	}
}

func (p *haloPic) say(x, y int, s string, step int, c [3]byte) {
	typeDraw(p.px, p.w*4, x, y, s, step, c)
}

// A ring round a point: a band of one colour with a pale edge inside it and outside, so that it shows on a dark
// ground and on a light one. Its edges are smoothed: each pixel is as solid as the ring covers it.
func (p *haloPic) hoop(cx, cy, r, band, edge float64, col [3]byte) {
	out := r + band/2 + edge
	part := func(v float64) float64 { return math.Max(0, math.Min(1, v)) }
	for y := max(int(cy-out)-1, 0); y < min(int(cy+out)+2, p.h); y++ {
		for x := max(int(cx-out)-1, 0); x < min(int(cx+out)+2, p.w); x++ {
			d := math.Hypot(float64(x)+0.5-cx, float64(y)+0.5-cy)
			a := part(out-d+0.5) * part(d-(r-band/2-edge)+0.5) // how much of the pixel the whole ring covers,
			if a <= 0 {
				continue
			}
			b := part(r+band/2-d+0.5) * part(d-(r-band/2)+0.5) // and how much of it the band
			i := (y*p.w + x) * 4
			for c := 0; c < 3; c++ {
				v := float64(haloGround[2-c])*(1-b) + float64(col[2-c])*b
				p.px[i+c] = byte(v*a + 0.5)
			}
			p.px[i+3] = byte(a*255 + 0.5)
		}
	}
}

// A filled disc, anti-aliased at the edge. Where it is drawn over what is there already, the new covers the old as
// far as it is solid: a disc at full strength hides the old altogether.
func (p *haloPic) disc(cx, cy, r float64, col [3]byte, alpha float64) {
	if alpha <= 0 || r <= 0 {
		return
	}
	for y := max(int(cy-r)-1, 0); y < min(int(cy+r)+2, p.h); y++ {
		for x := max(int(cx-r)-1, 0); x < min(int(cx+r)+2, p.w); x++ {
			d := math.Hypot(float64(x)+0.5-cx, float64(y)+0.5-cy)
			a := math.Max(0, math.Min(1, r-d+0.5)) * alpha
			if a <= 0 {
				continue
			}
			i := (y*p.w + x) * 4
			sa := float64(p.px[i+3]) / 255
			for c := 0; c < 3; c++ {
				p.px[i+c] = byte(float64(col[2-c])*a + float64(p.px[i+c])*(1-a) + 0.5)
			}
			p.px[i+3] = byte((a+sa*(1-a))*255 + 0.5)
		}
	}
}

// A line from one point to another, one pixel wide, drawn over what is there.
func (p *haloPic) stroke(x0, y0, x1, y1 float64, col [3]byte, alpha float64) {
	if alpha <= 0 {
		return
	}
	dx, dy := x1-x0, y1-y0
	n := int(math.Max(math.Abs(dx), math.Abs(dy))) + 1
	for i := 0; i <= n; i++ {
		t := float64(i) / float64(n)
		sx, sy := int(x0+dx*t+0.5), int(y0+dy*t+0.5)
		if sx >= 0 && sx < p.w && sy >= 0 && sy < p.h {
			j := (sy*p.w + sx) * 4
			sa := float64(p.px[j+3]) / 255
			for c := 0; c < 3; c++ {
				p.px[j+c] = byte(float64(col[2-c])*alpha + float64(p.px[j+c])*(1-alpha) + 0.5)
			}
			p.px[j+3] = byte((alpha+sa*(1-alpha))*255 + 0.5)
		}
	}
}

// The size the keys are printed in on a display: capitals thirteen pixels tall where Windows draws at 100% - they are
// read at a glance, a size up from the overlay's numbers - and as much more as Windows itself enlarges things by.
func haloStep(dpi int) int {
	best := 0
	for i := range typeSteps {
		if typePx(i)*96 <= 13*dpi+48 {
			best = i
		}
	}
	return best
}

// How far from the pointer the petals stand, how far from it the ring runs, and how wide a petal is, on a display:
// the petals stand far enough out that two side by side do not meet.
func haloReach(dpi int) (ra, r, ph int) {
	px := func(n int) int { return max(1, (n*dpi+48)/96) }
	f, k := typeOf(haloStep(dpi))
	cw := f.w * k
	pr := max(px(16), (5*cw+2*px(5))/2) // a petal big enough for a five-letter label
	ra = max(px(44), int(1.5*float64(pr)+0.5)+px(4))
	return ra, ra - px(8), 2 * pr
}

// The sigil: the ring round the pointer and its marks - concentric hoops, tick marks, cross lines and rune dots. Said
// back with the picture: how wide it is - it is square, and the pointer belongs on its middle.
// phase counts slowly upward and the tick marks go round with it, so that the sigil turns.
func haloSigil(col [3]byte, dpi, phase int) ([]byte, int) {
	px := func(n int) int { return max(1, (n*dpi+48)/96) }
	_, r, _ := haloReach(dpi)
	band, e := px(2), px(1)
	margin := px(20)
	c := r + band + e + margin + 1
	pic := &haloPic{w: 2*c + 1, h: 2*c + 1}
	pic.px = make([]byte, pic.w*pic.h*4)
	cx, cy := float64(c)+0.5, float64(c)+0.5
	rot := float64(phase) * 0.003

	// outer guide ring
	pic.hoop(cx, cy, float64(r+px(14)), 0.5, 0.5, haloGold)

	// tick marks round the outer guide ring
	tr := float64(r + px(14))
	for i := 0; i < 48; i++ {
		a := float64(i)/48*2*math.Pi + rot
		major := i%6 == 0
		var tl, ta float64
		if major {
			tl, ta = float64(px(5)), 0.35
		} else {
			tl, ta = float64(px(2)), 0.12
		}
		pic.stroke(cx+math.Cos(a)*tr, cy+math.Sin(a)*tr, cx+math.Cos(a)*(tr+tl), cy+math.Sin(a)*(tr+tl), haloGold, ta)
	}

	// cardinal cross lines: one toward each of the four petals
	for i := 0; i < 4; i++ {
		a := float64(i) * math.Pi / 2
		r0, r1 := float64(px(6)), float64(r)-float64(px(4))
		pic.stroke(cx+math.Cos(a)*r0, cy+math.Sin(a)*r0, cx+math.Cos(a)*r1, cy+math.Sin(a)*r1, col, 0.1)
	}

	// diagonal cross lines: between the petals
	for i := 0; i < 4; i++ {
		a := float64(i)*math.Pi/2 + math.Pi/4
		r0, r1 := float64(px(10)), float64(r)*0.7
		pic.stroke(cx+math.Cos(a)*r0, cy+math.Sin(a)*r0, cx+math.Cos(a)*r1, cy+math.Sin(a)*r1, col, 0.05)
	}

	// rune dots between the cardinal directions
	for i := 0; i < 4; i++ {
		a := float64(i)*math.Pi/2 + math.Pi/4 + rot*0.5
		dr := float64(r) * 0.85
		pic.disc(cx+math.Cos(a)*dr, cy+math.Sin(a)*dr, float64(px(1))+0.5, haloGold, 0.2)
	}

	// main ring
	pic.hoop(cx, cy, float64(r), float64(band), float64(e), col)

	// inner guide ring
	pic.hoop(cx, cy, float64(r)*0.35, 0.5, 0.5, haloGold)

	return pic.px, pic.w
}

// The keys, drawn. They go round the ring as petals of the sigil - discs at the cardinal directions, each with its
// key above it and its label inside. Over the ring, at twelve, is what the halo says - and after that, where a
// routine is being locked, one small block for each command it has so far. Said back with the picture: how big it is,
// and which pixel of it the pointer belongs on, where the petals have room to stand round the ring.
func haloDraw(keys []haloKey, hub string, hubCol [3]byte, pips, dpi int) ([]byte, int, int, [2]int) {
	px := func(n int) int { return max(1, (n*dpi+48)/96) }
	stepK, stepH := haloStep(dpi), typeFor(dpi)
	fk, kk := typeOf(stepK)
	fh, kh := typeOf(stepH)
	cw, th := fk.w*kk, fk.h*kk
	e := px(1)
	ra, _, _ := haloReach(dpi)

	nk := len(keys)
	if nk > 7 {
		nk = 7
	}

	// how big a petal is: tall enough for a line of print, wide enough for the longest short label
	pr := th/2 + px(8)
	for i := 0; i < nk; i++ {
		n := min(len(typeFit(keys[i].Label)), 8)
		if half := (n*cw + px(8)) / 2; half > pr {
			pr = half
		}
	}

	// where each petal stands: four at the cardinal directions, more than four evenly round
	angles := make([]float64, nk)
	if nk <= 4 {
		for i := range angles {
			angles[i] = -math.Pi/2 + float64(i)*math.Pi/2
		}
	} else {
		for i := range angles {
			angles[i] = -math.Pi/2 + float64(i)/float64(nk)*2*math.Pi
		}
	}

	// where a name is being typed: a wide plate for the name, and a disc for ENTER
	nameMenu := nk == 2 && keys[0].Wide > 0

	// the hub plate
	hub = typeFit(hub)
	pips = max(0, min(pips, haloClipMost))
	pw, pg := px(4), px(2)
	hw, hh := len(hub)*fh.w*kh+2*px(5)+2*e, fh.h*kh+2*px(3)+2*e
	if pips > 0 {
		hw += px(4) + pips*(pw+pg)
	}

	// the hub's position, in coordinates where the pointer is at (0,0)
	var hx, hy int
	if hub != "" || pips > 0 {
		if nk > 0 && !nameMenu {
			hy = -ra - pr - px(4) - hh
		} else if nameMenu {
			nh := th + 2*px(4) + 2*e
			hy = -ra - nh/2 - px(4) - hh
		} else {
			hy = -hh / 2
		}
		hx = -hw / 2
	}

	// the bounding box of everything, in coordinates where the pointer is at (0,0)
	x0, y0, x1, y1 := 0, 0, 0, 0
	if hub != "" || pips > 0 {
		x0, y0, x1, y1 = hx, hy, hx+hw, hy+hh
	}
	if nameMenu {
		nw := max(keys[0].Wide, len(typeFit(keys[0].Label)))*cw + 2*px(8) + 2*e
		nh := th + 2*px(4) + 2*e
		nx, ny := -nw/2, -ra-nh/2
		x0, y0, x1, y1 = min(x0, nx), min(y0, ny), max(x1, nx+nw), max(y1, ny+nh)
		ey := ra + pr + 1
		x0, y0, x1, y1 = min(x0, -pr-1), min(y0, y0), max(x1, pr+1), max(y1, ey)
	} else {
		for i := 0; i < nk; i++ {
			a := angles[i]
			pcx := int(math.Round(float64(ra) * math.Cos(a)))
			pcy := int(math.Round(float64(ra) * math.Sin(a)))
			x0, y0 = min(x0, pcx-pr-1), min(y0, pcy-pr-1)
			x1, y1 = max(x1, pcx+pr+1), max(y1, pcy+pr+1)
			// the key number above the petal
			y0 = min(y0, pcy-pr-fh.h*kh-px(2))
		}
	}

	pic := &haloPic{w: x1 - x0, h: y1 - y0}
	pic.px = make([]byte, pic.w*pic.h*4)
	ax, ay := -x0, -y0 // the pointer's position in picture coordinates
	white := [3]byte{0xFF, 0xFF, 0xFF}

	if nameMenu {
		// the name being typed: a wide plate above the pointer, and a disc for ENTER below it
		nw := max(keys[0].Wide, len(typeFit(keys[0].Label)))*cw + 2*px(8) + 2*e
		nh := th + 2*px(4) + 2*e
		nx, ny := ax-nw/2, ay-ra-nh/2
		pic.fill(nx, ny, nw, nh, haloGround)
		pic.fill(nx+e, ny+e, nw-2*e, nh-2*e, haloInk)
		pic.say(nx+e+px(8), ny+e+px(4), typeFit(keys[0].Label), stepK, white)
		ecx, ecy := float64(ax), float64(ay+ra)
		pic.disc(ecx, ecy, float64(pr), haloGround, 1)
		pic.disc(ecx, ecy, float64(pr)-float64(2*e), haloGreen, 1)
		pic.hoop(ecx, ecy, float64(pr)-1, float64(max(1, px(1))), 0.5, haloGreen)
		el := typeFit(keys[1].Label)
		etw := len(el) * cw
		pic.say(int(ecx)-etw/2, int(ecy)-th/2, el, stepK, white)
	} else {
		// radial petals
		for i := 0; i < nk; i++ {
			k := keys[i]
			a := angles[i]
			pcx := float64(ax) + float64(ra)*math.Cos(a)
			pcy := float64(ay) + float64(ra)*math.Sin(a)

			edge, ground, ink := haloGold, haloGround, haloInk
			switch k.Tone {
			case "":
			case "off":
				edge, ink = haloSoft, haloSoft
			case "on":
				edge, ground, ink = haloGreen, haloGreen, white
			case "rec":
				edge, ground, ink = haloRed, haloRed, white
			default:
				oc := overlayColour(k.Tone)
				edge, ground, ink = oc, oc, white
			}

			pic.disc(pcx, pcy, float64(pr), haloGround, 1)
			if ground != haloGround {
				pic.disc(pcx, pcy, float64(pr)-float64(2*e), ground, 1)
			}
			pic.hoop(pcx, pcy, float64(pr)-1, float64(max(1, px(1))), 0.5, edge)

			label := typeFit(k.Label)
			if lw := len(label) * cw; lw > 2*pr-px(4) {
				n := (2*pr - px(4)) / cw
				if n > 2 {
					label = label[:n-2] + ".."
				} else if n > 0 {
					label = label[:n]
				}
			}
			tw := len(label) * cw
			pic.say(int(math.Round(pcx))-tw/2, int(math.Round(pcy))-th/2, label, stepK, ink)

			kl := typeFit(k.K)
			if len(kl) > 0 && len(kl) <= 2 {
				ktw := len(kl) * fh.w * kh
				pic.say(int(math.Round(pcx))-ktw/2, int(math.Round(pcy))-pr-fh.h*kh-px(2), kl, stepH, haloSoft)
			}
		}
	}

	// the hub plate
	if hub != "" || pips > 0 {
		dx, dy := hx-x0, hy-y0
		pic.fill(dx, dy, hw, hh, haloGround)
		pic.fill(dx+e, dy+e, hw-2*e, hh-2*e, hubCol)
		pic.say(dx+e+px(5), dy+e+px(3), hub, stepH, white)
		for j, bx := 0, dx+e+px(5)+len(hub)*fh.w*kh+px(4); j < pips; j++ {
			pic.fill(bx+j*(pw+pg), dy+e+px(3), pw, fh.h*kh, white)
		}
	}

	return pic.px, pic.w, pic.h, [2]int{ax, ay}
}

// how many blocks the clip shows: a routine longer than that still counts on, in figures
const haloClipMost = 16

// The box round the thing under the pointer: a band of its kind's colour with a pale edge inside and outside, a
// little way off the thing itself. Nothing of it is solid but the band.
func haloFrame(w, h int, col [3]byte, dpi int) []byte {
	px := func(n int) int { return max(1, (n*dpi+48)/96) }
	e, band := px(1), max(2, px(2))
	t := 2*e + band
	pic := &haloPic{w: w, h: h, px: make([]byte, w*h*4)}
	for _, s := range [4][4]int{{0, 0, w, t}, {0, h - t, w, t}, {0, 0, t, h}, {w - t, 0, t, h}} {
		pic.fill(s[0], s[1], s[2], s[3], haloGround)
	}
	for _, s := range [4][4]int{{e, e, w - 2*e, band}, {e, h - e - band, w - 2*e, band}, {e, e, band, h - 2*e}, {w - e - band, e, band, h - 2*e}} {
		pic.fill(s[0], s[1], s[2], s[3], col)
	}
	return pic.px
}

// how far the box stands off the thing it is drawn round, to its outer edge
func haloFoot(dpi int) int {
	px := func(n int) int { return max(1, (n*dpi+48)/96) }
	return px(2) + 2*px(1) + max(2, px(2))
}

// The three pictures are worked out afresh: each drawn again where what it shows has changed, and put where the
// pointer and the thing under it are now.
func haloBuildLocked(x, y, sw, sh, dpi int, now time.Time) {
	ringCol := haloInk
	if mode == "rec" {
		ringCol = haloRed
	}
	haloRingLocked(x, y, dpi, ringCol)
	keys := haloKeysLocked(now)
	hub, hubCol := haloHubLocked(x, y, now)
	haloPlateLocked(x, y, sw, sh, dpi, keys, hub, hubCol, 0, now)

	// the box: round the thing of the legend the pointer is on - or, failing that, round what the reader has there
	box := &halo.pics[haloBox]
	var at [4]int
	kind, have := "", false
	if e := legendAtLocked(x, y); e != nil && halo.menu == "" {
		at, kind, have = e.Box, "legend", true
	} else if z := halo.at; z != nil && halo.menu == "" {
		at, kind, have = z.B, z.T, true
	}
	if !have {
		box.Up = false
		return
	}
	foot := haloFoot(dpi)
	b := clipped([4]int{at[0] - foot, at[1] - foot, at[2] - at[0] + 1 + 2*foot, at[3] - at[1] + 1 + 2*foot}, sw, sh-overlayShort)
	if b[2] <= 2*foot || b[3] <= 2*foot || b[2]*b[3] > sw*sh/3 { // nothing left of it - or a picture that fills the screen: that is not boxed
		box.Up = false
		return
	}
	if key := fmt.Sprint(dpi, b, kind); key != halo.drawn[haloBox] {
		halo.drawn[haloBox] = key
		col := haloInk
		if kind != "legend" {
			col = overlayColour(kind)
		}
		box.Pix, box.W, box.H = haloFrame(b[2], b[3], col, dpi), b[2], b[3]
		box.Gen++
	}
	box.Up, box.X, box.Y = true, b[0], b[1]
}

// the ring: always round the pointer - to the very edge of the screen, and part of it over the edge
func haloRingLocked(x, y, dpi int, col [3]byte) {
	ring := &halo.pics[haloRing]
	if key := fmt.Sprint(dpi, col); key != halo.drawn[haloRing] {
		halo.drawn[haloRing] = key
		ring.Pix, ring.W = haloSigil(col, dpi, 0)
		ring.H = ring.W
		_, halo.radius, _ = haloReach(dpi)
		ring.Gen++
	}
	ring.Up, ring.X, ring.Y = true, x-ring.W/2, y-ring.H/2
}

// The keys, and what is said over them. They stand round the ring where there is room. At an edge of the screen they
// stop, all together, like a thing pushed against a wall: every one of them stays whole on the screen.
func haloPlateLocked(x, y, sw, sh, dpi int, keys []haloKey, hub string, hubCol [3]byte, pips int, now time.Time) {
	plate := &halo.pics[haloKeys]
	if key := fmt.Sprint(dpi, hubCol, hub, keys, pips); key != halo.drawn[haloKeys] && (halo.drawn[haloKeys] == "" || now.Sub(halo.keysAt) >= haloPause) {
		halo.drawn[haloKeys], halo.keysAt = key, now
		halo.keys, halo.hub = keys, hub
		plate.Pix, plate.W, plate.H, halo.anchor = haloDraw(keys, hub, hubCol, pips, dpi)
		plate.Gen++
	}
	plate.Up = true
	plate.X = max(0, min(x-halo.anchor[0], sw-plate.W))
	plate.Y = max(0, min(y-halo.anchor[1], sh-plate.H))
}

// The halo is away, and something of it may be by the pointer all the same. While a routine is being locked: its
// ring, in red, and over that how many commands the routine has so far - as a figure, and as a clip that fills. That
// takes no key: the keyboard is the user's, and what is typed is the routine's. While SCOPE is on: its ring, and over
// it what SCOPE is doing just now (scopeSaysLocked) - it goes where the pointer is taken, from thing to thing.
// Neither is shown where the camera cannot be kept from it. And for a few seconds after the halo has had something
// to say with nobody to say it to - SCOPE is done, a list was sent - that, by the pointer. Said back: there is
// something to show.
func haloAsideLocked(x, y, sw, sh, dpi int, now time.Time) bool {
	clip := mode == "rec" && lock.on && !now.Before(armUntil) && !haloSeenLocked()
	scoping := scope.on && !haloSeenLocked()
	say := halo.say != "" && now.Before(halo.sayAt) && !(haloSeenLocked() && (mode != "idle" || overlay.on)) // nor is that, where the camera is looking and cannot be kept from it
	if !clip && !scoping && !say {
		if halo.aside {
			halo.aside = false
			for i := range halo.pics {
				halo.pics[i].Up, halo.pics[i].Pix = false, nil
			}
			halo.drawn, halo.keys, halo.hub = [3]string{}, nil, ""
		}
		return false
	}
	if !halo.aside {
		halo.aside, halo.drawn = true, [3]string{}
	}
	halo.pics[haloBox].Up = false
	if clip {
		n := lockCountLocked()
		haloRingLocked(x, y, dpi, haloRed)
		haloPlateLocked(x, y, sw, sh, dpi, nil, "LOCK "+strconv.Itoa(n), haloRed, n, now)
		return true
	}
	if scoping {
		text, col := scopeSaysLocked(now)
		haloRingLocked(x, y, dpi, col)
		haloPlateLocked(x, y, sw, sh, dpi, nil, text, col, 0, now)
		return true
	}
	halo.pics[haloRing].Up = false
	haloPlateLocked(x, y, sw, sh, dpi, nil, halo.say, halo.sayCol, 0, now)
	return true
}

/* ---------------------------------------------------------------- the platform's side, and the page's ---------------------------------------------------------------- */

// The platform side asks what it is to have on the screen. That is also when the pointer is looked for.
func haloWanted() haloView {
	x, y := cursorPos()
	sw, sh := screenSize()
	dpi := screenDPI()
	mu.Lock()
	defer mu.Unlock()
	now := time.Now()
	halo.ptr, halo.screen = [2]int{x, y}, [2]int{sw, sh}
	if sw > 0 && sh > 0 {
		haloPointerLocked(x, y, sw, sh, now)
	}
	if halo.up && halo.menu == "" && mode == "rec" && lock.on && !now.Before(armUntil) && halo.armedUp {
		halo.armedUp = false // it was up through the wait before a LOCK: the routine has begun, and the keyboard is the user's
		haloDownLocked("the routine has begun: the keyboard is the user's")
	}
	halo.armedUp = halo.up && mode == "rec" && lock.on && now.Before(armUntil)
	for vk, at := range halo.ate {
		if now.Sub(at) > haloGrip {
			haloFreeLocked(vk)
		}
	}
	v := haloView{Hide: !halo.show, Hold: halo.up || len(halo.ate) > 0}
	if sw <= 0 || sh <= 0 {
		return v
	}
	if !halo.up {
		if haloAsideLocked(x, y, sw, sh, dpi, now) {
			v.Pics = halo.pics
		}
		return v
	}
	if halo.aside { // what was by the pointer while it was away is the halo's own now
		halo.aside, halo.drawn = false, [3]string{}
	}
	haloUnderLocked(x, y)
	haloBuildLocked(x, y, sw, sh, dpi, now)
	v.Pics = halo.pics
	return v
}

// The platform side reports: whether it can leave the halo out of pictures of the screen; with a reason, that it
// cannot put it on the screen at all; how many of its keys Windows would not hand over; and whether Windows has those
// keys for it just now.
func haloShown(hides bool, why string, missed int, kept bool) {
	mu.Lock()
	defer mu.Unlock()
	halo.kept = kept
	if blind := !hides || halo.leak; blind != halo.blind || why != halo.err || missed != halo.missed {
		if blind && !halo.blind && !halo.leak {
			log.Printf("  the halo: this Windows cannot leave it out of pictures of the screen - nothing is read while it is up, and it comes down for a recording")
		}
		if why != "" && why != halo.err {
			log.Printf("  the halo could not be put up: %s", why)
		}
		if missed > 0 && missed != halo.missed {
			log.Printf("  the halo: another program has %d of its keys - they reach that program too", missed)
		}
		halo.blind, halo.err, halo.missed = blind, why, missed
		if why != "" {
			haloDownLocked("it cannot be put on the screen")
		}
		haloModeLocked()
		touchLocked()
	}
}

// The hands are about to type. They wait a moment for the keyboard to be theirs: while a key the halo took is still
// down, Windows hands that kind of key to this program and to nobody else - a key of the hands' as well.
func haloLetGo() {
	for end := time.Now().Add(1500 * time.Millisecond); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		mu.Lock()
		held := halo.up || halo.kept || len(halo.ate) > 0
		mu.Unlock()
		if !held {
			return
		}
	}
}

func haloStateLocked() map[string]any {
	keys := halo.keys
	if keys == nil {
		keys = []haloKey{}
	}
	var at any // what stands under the pointer, where that is known
	if z := halo.at; z != nil && halo.up {
		at = map[string]any{"type": z.T, "text": z.X, "near": z.N, "x": z.P[0], "y": z.P[1], "box": z.B}
	}
	say := "" // what it has to say just now
	if time.Now().Before(halo.sayAt) {
		say = halo.say
	}
	var frame int64
	if halo.zf != nil {
		frame = halo.zf.id
	}
	var rect [3][4]int // where each of the three pictures stands: x, y, wide, high - all zero for one that is not up
	for i := range halo.pics {
		if p := &halo.pics[i]; (halo.up || halo.aside) && p.Up {
			rect[i] = [4]int{p.X, p.Y, p.W, p.H}
		}
	}
	return map[string]any{"on": halo.on, "up": halo.up, "show": halo.show, "blind": halo.blind, "leak": halo.leak, "seen": haloSeenLocked(), "reads": haloReadsLocked(), "may": haloMayLocked(),
		"err": halo.err, "missed": halo.missed, "menu": halo.menu, "text": halo.text, "naming": halo.naming, "say": say, "aside": halo.aside, "keys": keys, "hub": halo.hub, "at": at, "frame": frame,
		"ptr": halo.ptr, "ring": rect[haloRing], "plate": rect[haloKeys], "box": rect[haloBox], "anchor": halo.anchor, "radius": halo.radius, "span": haloSpan.Milliseconds(), "nook": haloNook(halo.screen[1])}
}

// The page switches the listening for the corners on or off, says whether the halo is to be in pictures of the
// screen, or puts it up or takes it down. Whoever asks is told how it stands.
func handleHalo(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	mu.Lock()
	defer mu.Unlock()
	if q.Has("on") {
		if on := q.Get("on") == "1"; on != halo.on {
			halo.on = on
			log.Printf("halo %s", map[bool]string{true: "on    the pointer put in a corner of the screen, any of the four, puts it up - and away again", false: "off   the corners are not listened for"}[on])
			touchLocked()
		}
	}
	if q.Has("show") {
		if show := q.Get("show") == "1"; show != halo.show {
			halo.show, halo.showAt = show, time.Now()
			if show {
				halo.zones, halo.zf, halo.sent, halo.at = nil, nil, nil, nil
			} else if halo.up {
				halo.haze = time.Now().Add(haloHaze)
				if mode == "idle" && !overlay.on {
					latest, before = nil, nil // the camera has been off: what it last saw is not this screen
				}
			}
			log.Printf("halo: %s", map[bool]string{true: "in pictures of the screen - nothing is read while it is up, and it comes down for a recording", false: "left out of pictures of the screen"}[show])
			haloModeLocked()
			touchLocked()
		}
	}
	if q.Has("up") {
		if q.Get("up") == "1" {
			if !haloUpLocked("from the page") && !halo.up {
				http.Error(w, "not now", http.StatusConflict)
				return
			}
		} else {
			haloDownLocked("from the page")
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(haloStateLocked())
}
