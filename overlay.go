// The overlay: what the reader makes of the screen, drawn on the screen itself.
//
// It is switched on and off on the page, and nowhere else. While it is on, and nothing else is - no recording, no run -
// the camera looks at the screen, the page reads every frame as it does for a recording, and hands each reading back.
// For every zone LINCE has read there, this program then draws a box round it on the screen, and beside the box the
// two numbers of its middle - x,y in real pixels of the screen. That is all there is on it: no buttons, nothing to
// press. It is there to be looked at - by a person, and above all by whatever else takes pictures of this screen: a
// program that works a desktop from screenshots has, in every picture it takes, where the things to click are and
// what to send to click them.
//
// So the overlay has to be in other programs' pictures and out of this program's own. Windows offers no such thing -
// a window is hidden from every camera or from none - so it is done here. The overlay is a window of this program's,
// the size of the screen and cut down to the shape of its marks, and this program's own camera has it in its pictures
// like any other. But this program knows where every mark stands, and what the screen showed there before the mark
// went up: it was read off a frame with no mark on it. So in each frame the camera takes, the pixels under a standing
// mark are put back as they were. A mark stands only as long as that is safe to do - as long as the screen in and
// round its box is as it was when it was read. The moment that changes the mark comes down, at once and without
// waiting for the next reading, and the frame is held back until the mark is out of the picture: a mark over
// something that has moved would be a wrong number, and no number is better than a wrong one. The reading that
// follows puts it up again, where its thing stands now. The rest of the marks never move.
//
// A mark does not go up on the reader's word alone, either. A reading is of a frame, and the frame is a moment old by
// the time it is read: a new mark goes up at the camera's next look, if the screen is still as that frame had it.
//
// And a mark is not taken to be out of the picture because it cannot be seen there. A screen shows what it is asked
// for a little late - how late, this program does not know - so a mark that was told to go before it ever showed may
// yet show. What is asked of the screen is asked in order, though, and reaches it in order: once something asked for
// later is seen to have happened - a newer mark is there, a mark that was there is gone - everything asked for before
// it has happened too. That is the proof that is waited for, and until it comes what was under the mark is put back.
//
// A few pixels changing inside a box - a caret blinking in a field - do not take its mark down. A film playing gets
// no marks at all for as long as it plays: every reading of it is out of date before it can be drawn.
//
// The window can be one of two kinds, and neither is all one could wish. The user chooses, on the page.
//
// One lets everything through: a click, a turn of the wheel, goes to whatever is under the overlay as if the overlay
// were not there, marks and all. Windows calls such a window layered - and can leave layered windows out of the
// plainest way there is of copying the screen (Windows 10 does), which some programs that take screenshots still use.
// It is in every other kind of picture. This is the kind the overlay starts as: it gets in nobody's way.
//
// The other is an ordinary window. It is in every picture of the screen, however taken. But where it has a mark it is
// a window like any other: a click that falls exactly on a line of a box or on a number stops there, and so does the
// wheel - and where print stands in close lines, the lines of the boxes fill most of the room between them.
//
// Either way, no mark is ever drawn on, or within two pixels of, a point the overlay names: a click sent to a number
// on the screen lands on the thing itself.
//
// And neither kind covers the whole screen. A window that does is, to Windows, a program running full screen: the
// taskbar gets out of its way, and out of everybody's for as long as that window is the one on top. So the overlay's
// window stops one row of pixels short of the foot of the screen, and nothing is drawn on that row.
//
// While a recording or a run is on the overlay stands aside - it comes down, and the camera waits until it is out of
// the picture before the first frame of the recording is taken - and it comes back when that is over.
//
// And while the mouse is on the move the overlay is out of its way: nothing is drawn. That is a shutter and no more -
// the overlay is as much on as before. The reader goes on reading, every mark is kept, and each is watched as it was
// while it stood: where the screen changes, it falls. When the mouse has come to rest what stands is drawn again, at
// once and with no reading to wait for. On the move means carried, the way a hand carries a mouse: found somewhere
// new three times in a fifth of a second. A pointer set down somewhere in one go - which is how most programs place
// it - is not on the move, and the overlay stays where it is: it is there for such a program to look at. Nor is a
// pointer that trembles where it stands, a pixel this way and a pixel that, as some do.
package main

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	overlayMost   = 1500                   // zones in one reading that get a mark: any beyond that go without
	overlayGap    = 1                      // pixels left clear between a box and the ring drawn round it
	overlayAround = 4                      // how far beyond its ring a mark watches the screen for a change
	overlaySpill  = 1                      // the camera puts back this much more than a mark's own pixels, all round it
	overlayClear  = 2                      // no mark comes nearer than this to a point the overlay names
	overlayFew    = 48                     // pixels: a change of no more than this in and round a box leaves its mark standing
	overlaySettle = 60 * time.Millisecond  // a change made to the overlay has reached the screen this long after it was made
	overlayLinger = 800 * time.Millisecond // a mark that was told to go and still seems to be in the picture is given up on after this
	overlaySelf   = 3                      // the overlay's own marks in a reading, or in a picture long after they were taken down: this many, and the camera cannot be kept from them
	overlayShort  = 1                      // rows at the foot of the screen that the overlay keeps off, and its window stops short by: see above
	overlayRun    = 200 * time.Millisecond // the pointer found somewhere new three times within this: the mouse is on the move,
	overlayRest   = 300 * time.Millisecond // and it has come to rest when it has not been found on the move for this long
	overlayPeek   = 600 * time.Millisecond // how long the legend stays out of the way after anything is pressed, typed, turned or moved: time for the camera to look twice
	overlayStir   = 2                      // pixels from where it was last found: a pointer nearer than that has not gone anywhere - some tremble where they stand
	overlayKMin   = 0                      // how large the print is: the smallest of the sizes type.go has,
	overlayKMax   = 5                      // and the largest
	overlayName   = 28                     // letters of a name that are printed: a longer one is cut short
)

// LINCE's own colour for each kind of zone, as its page draws them: red, green, blue.
var overlayInk = map[string][3]byte{
	"text": {0xB3, 0x26, 0x1E}, "link": {0x1D, 0x4E, 0xD8}, "button": {0x1F, 0x7A, 0x33}, "field": {0x1F, 0x7A, 0x33},
	"icon": {0xB4, 0x53, 0x09}, "swatch": {0x6D, 0x28, 0xD9}, "box": {0x6D, 0x28, 0xD9}, "image": {0x55, 0x55, 0x55},
}

var overlayWhite = [3]byte{0xFF, 0xFF, 0xFF}

// Where there is not room for every number, the things most likely to be pressed get theirs first.
var overlayFirst = map[string]int{"button": 0, "link": 0, "field": 0, "icon": 1, "box": 1, "swatch": 1, "text": 2, "image": 3}

func overlayColour(kind string) [3]byte {
	if c, ok := overlayInk[kind]; ok {
		return c
	}
	return overlayInk["image"]
}

// One thing the platform side draws: a rectangle of one colour or - where Pix is set - a small picture: a number on
// its plate. The overlay's window is the shape of all of them together, and of nothing else.
type overlayItem struct {
	X, Y, W, H int
	Col        [3]byte // red, green, blue
	Pix        []byte  // blue, green, red and a spare byte to the pixel, top row first, as the camera's frames are kept
}

// What the platform side is to have on the screen. It asks many times a second and draws when Gen has changed.
type overlayView struct {
	Gen   int
	Up    bool          // there is something to show
	Solid bool          // the kind of window: one that is in every picture of the screen (true), or one that lets every click through
	W, H  int           // the window: the screen the marks were read off, less the row at its foot
	Items []overlayItem // what to draw, in this order
	Rects [][4]int      // and the shape of all of it together - x, y, wide, high - in rows, no two sharing a pixel
}

// A zone as the page hands it over: its box - left, top, right, bottom, the last pixel on each side - the point LINCE
// gives for it, its kind and - only where what it reads is two numbers with a comma between them - what it reads.
type overlayZone struct {
	B [4]int `json:"b"`
	P [2]int `json:"p"`
	T string `json:"t"`
	N string `json:"n"`
	S int    `json:"s"` // 1 where there is print in it
	X string `json:"x"` // and, only while SCOPE is on (kit.go), that print: a thing that prints its own name has said what it is

	name string // what the software calls it, where that is known (names.go)
}

// A mark: one zone of the newest reading, as the overlay shows it.
type overlayMark struct {
	Box  [4]int `json:"box"` // left, top, right, bottom, as LINCE has it
	X    int    `json:"x"`   // the point its number names: the middle of the box, in real pixels of the screen
	Y    int    `json:"y"`
	Type string `json:"type"` // the kind of zone
	Text string `json:"text"` // its number, as it is written: x,y
	Name string `json:"name"` // what the software calls it: "" where that is not known, or it has no name, or prints its own
	Says string `json:"says"` // what its plate says: its number, and its name where there was room for both
	Tag  [4]int `json:"tag"`  // where the number stands - x, y, wide, high - and all zero where there was no room for it
	Live bool   `json:"live"` // it stands on the screen: nothing has changed there since it was read

	ring  [4]int // the ring round the box, to its outer edge: x, y, wide, high
	watch [4]int // the stretch of screen it stands or falls by
	says  bool   // there is print in it
	spot  int    // which of the places a plate may stand in its plate has
	wait  bool   // read, and not up yet: the camera's next look says whether the screen is still as it was read
}

// A patch: a rectangle of the screen that is under a mark, or may still be - a side of a ring, or a number.
type overlayPatch struct {
	key   patchKey
	probe [4]int    // a strip of it that is one flat colour: by that it is known in a picture
	born  int       // the generation it came up with,
	going bool      // it has been told to go,
	gone  int       // with this generation,
	since time.Time // then - or, while it stands, since when it has
	shown bool      // it has been seen in the camera's picture,
	here  bool      // and was there at the last look
	again bool      // it was told to go and then wanted after all: what is seen of it proves nothing about how far the screen has got
	at, n int       // the things drawn for it: where they begin in the list of them, and how many they are
	pix   []byte    // a plate: what is drawn there, pixel for pixel - by that it is known in a picture beyond doubt
}

type patchKey struct {
	x, y, w, h int
	col        [3]byte
	text       string
}

var overlay struct {
	solid   bool            // the kind of window it is: false, one that lets every click through; true, one that is in every picture of the screen
	on      bool            // the user has switched it on
	dark    bool            // SCOPE has it on (kit.go): it reads, names and walks as ever, and nothing of it is drawn
	k       int             // the size of the print, as type.go counts sizes: what suits the display,
	kOK     bool            // once it has first been wanted
	dpi     int             // dots to the inch of the display: 96 at 100%
	stand   bool            // it is to stand on the screen just now: on, and nothing else going on
	dirty   bool            // the marks have changed since what is drawn was last worked out
	gen     int             // counts every change in what is to be on the screen
	marks   []overlayMark   // the newest reading
	w, h    int             // the screen it was read off
	read    int64           // the frame it was read from
	fresh   int64           // a reading of a frame no newer than this was made before the overlay was switched on
	sent    *frame          // the frame the page was last handed to read
	base    *frame          // the screen as the camera last saw it clean: what stands under the marks
	items   []overlayItem   // what is drawn,
	rects   [][4]int        // and the shape of it
	keys    []patchKey      // the same, as a list to tell one drawing from the next by
	cover   []*overlayPatch // every patch of the screen that is, or may still be, under a mark
	mask    []byte          // one byte to the pixel: 1 where a mark stands
	maskW   int
	drawn   int       // the generation the platform side has put on the screen,
	drawnAt time.Time // and when
	reached int       // the newest generation the camera's own picture has proved to be on the screen
	ref     *frame    // the frame the marks that are waiting were read from
	err     string    // why it is not on the screen, when the platform side cannot put it there
	quit    string    // why it switched itself off, when it has
	seen    int       // whether the camera's own picture has the overlay in it: -1 not known yet, 0 no, 1 yes
	numbers int       // marks of the newest reading that have their number,
	bare    int       // and those there was no room to number
	plates  map[string][]byte
	told    int          // how many marks stood when the log last said
	shut    bool         // the mouse is on the move: the marks are kept, and watched, and not drawn
	ptr     [2]int       // where the pointer was when the platform side last asked what to show,
	ptrOK   bool         // once it has asked;
	hops    [2]time.Time // the last two times the pointer was found somewhere new, the earlier first;
	travel  time.Time    // and when it was last found to be on the move
	peek    bool         // something has just been pressed, typed, turned or moved: the legend is out of the way of what comes of it
	tick    uint32       // the platform side's count of such things, as last seen,
	inputAt time.Time    // and when it last went up
	held    bool         // a plate is waiting for another, in its place, to be off the screen

	texts      bool           // the newest reading came from a page that knows HOVER is on (hover.go), and with it:
	news       []hoverLine    // the print found in what has changed on the screen since the picture
	newsBase   int64          // of this number,
	flood      bool           // or the word that too much of the screen has changed to say
	zones      []overlayZone  // the newest reading as the page handed it over,
	zkeys      []nameKey      // what each zone of it looks like,
	zlooks     []hoverLook    // and, near enough, what each looks like to the eye;
	zpics      []bool         // and whether it is one of a set of things that stand to other things on the screen as a picture of them does
	look       int64          // the newest picture the page has looked at - read whole, or, in a round of HOVER's, only where it was no longer as the round began with -
	lookAt     time.Time      // and when that picture was taken
	zf         *frame         // and the frame it was read from: to lay it out again when names come in
	legend     *overlayLegend // the legend, when there is one (legend.go)
	legendMode int            // 0, none; 1, A to Z; 2, in the order the things stand on the screen
	legendPix  []byte         // the legend as it was last drawn,
	legendText string         // and what it said
	said       string         // what the page was last told of the legend and the names
}

/* ---------------------------------------------------------------- the plates ---------------------------------------------------------------- */

// How big a plate is: an edge one pixel wide, the print, and a little room round the print inside the edge. No more
// than that: where lines of print stand close, a plate that is small gets in beside more of them.
func overlayPlateSize(text string, step int) (int, int) {
	_, k := typeOf(step)
	w, h := typeSize(text, step)
	return w + 2 + 4*k, h + 2 + 2*k
}

// A line of print on its plate: white on the colour of its box, with a white edge so that it shows on a dark ground
// too. The print is the program's own, pixel for pixel (type.go).
func overlayPlate(text string, col [3]byte, step int) []byte {
	id := text + "|" + strconv.Itoa(step) + "|" + string(col[:])
	if p := overlay.plates[id]; p != nil {
		return p
	}
	w, h := overlayPlateSize(text, step)
	px := make([]byte, w*h*4)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := col
			if x == 0 || y == 0 || x == w-1 || y == h-1 {
				c = overlayWhite
			}
			i := (y*w + x) * 4
			px[i], px[i+1], px[i+2] = c[2], c[1], c[0]
		}
	}
	_, k := typeOf(step)
	typeDraw(px, w*4, 1+2*k, 1+k, text, step, overlayWhite)
	if overlay.plates == nil || len(overlay.plates) > 4000 { // every plate ever shown would be too many to keep
		overlay.plates = map[string][]byte{}
	}
	overlay.plates[id] = px
	return px
}

/* ---------------------------------------------------------------- where everything goes ---------------------------------------------------------------- */

// How thick a ring is on this display: its band of colour, and the white edge outside that.
func overlayRing(dpi int) (band, edge int) {
	return max(2, (2*dpi+48)/96), max(1, (dpi+48)/96)
}

// what suits a display: digits ten pixels tall at 100%, and in step with it from there
func overlayKFor(dpi int) int { return typeFor(dpi) }

// how tall the digits of each size stand, smallest size first
var overlayPxs = func() []int {
	out := make([]int, len(typeSteps))
	for i := range out {
		out[i] = typePx(i)
	}
	return out
}()

func meet(a, b [4]int) bool { // two rectangles - x, y, wide, high - share a pixel
	return a[0] < b[0]+b[2] && b[0] < a[0]+a[2] && a[1] < b[1]+b[3] && b[1] < a[1]+a[3]
}

func grown(r [4]int, by int) [4]int { return [4]int{r[0] - by, r[1] - by, r[2] + 2*by, r[3] + 2*by} }

func clipped(r [4]int, w, h int) [4]int {
	x0, y0, x1, y1 := max(r[0], 0), max(r[1], 0), min(r[0]+r[2], w), min(r[1]+r[3], h)
	if x1 <= x0 || y1 <= y0 {
		return [4]int{}
	}
	return [4]int{x0, y0, x1 - x0, y1 - y0}
}

// A reading becomes marks: for each zone its box, the point in the middle of it, and a place for its number - against
// the ring where there is room: above it, under it, beside it; inside the box, in a corner, where the box is big
// enough to spare one; and nowhere, where every place is taken. A number never stands on another zone, on another
// number, or near any point the overlay names. This is a first way of doing it: where things stand close together -
// a row of icons - some go without their number.
//
// Every number is placed first. Then, where the software has a name for a thing, the name is written after its number
// if there is room left for the longer plate: a name never costs any mark its number - its own, or a neighbour's.
func overlayLayout(zs []overlayZone, sw, sh, k, dpi int) []overlayMark {
	if len(zs) > overlayMost {
		zs = zs[:overlayMost]
	}
	band, edge := overlayRing(dpi)
	foot := overlayGap + band + edge
	ms := make([]overlayMark, 0, len(zs))
	for _, z := range zs {
		b := z.B
		if b[2] < b[0] || b[3] < b[1] || b[2] < 0 || b[3] < 0 || b[0] >= sw || b[1] >= sh {
			continue
		}
		m := overlayMark{Box: b, X: z.P[0], Y: z.P[1], Type: z.T, Name: z.name, says: z.S != 0}
		if m.X < b[0] || m.X > b[2] || m.Y < b[1] || m.Y > b[3] { // no point of LINCE's came with it: the middle, as LINCE works it out
			m.X, m.Y = (b[0]+b[2]+2)/2, (b[1]+b[3]+2)/2
		}
		m.X, m.Y = max(0, min(m.X, sw-1)), max(0, min(m.Y, sh-1))
		m.Text = strconv.Itoa(m.X) + "," + strconv.Itoa(m.Y)
		m.ring = [4]int{b[0] - foot, b[1] - foot, b[2] - b[0] + 1 + 2*foot, b[3] - b[1] + 1 + 2*foot}
		m.watch = clipped(grown(m.ring, overlayAround), sw, sh)
		ms = append(ms, m)
	}
	order := make([]int, len(ms))
	for i := range order {
		order[i] = i
	}
	rank := func(kind string) int {
		if r, ok := overlayFirst[kind]; ok {
			return r
		}
		return 3
	}
	sort.SliceStable(order, func(a, b int) bool { return rank(ms[order[a]].Type) < rank(ms[order[b]].Type) })
	box := func(m *overlayMark) [4]int { // a box as a rectangle, with the little room every box keeps round it
		return [4]int{m.Box[0] - overlayGap, m.Box[1] - overlayGap, m.Box[2] - m.Box[0] + 1 + 2*overlayGap, m.Box[3] - m.Box[1] + 1 + 2*overlayGap}
	}
	inside := func(a, b *overlayMark) bool { // a's box lies wholly within b's
		return a.Box[0] >= b.Box[0] && a.Box[1] >= b.Box[1] && a.Box[2] <= b.Box[2] && a.Box[3] <= b.Box[3]
	}
	// Where a plate of that size may stand by a mark, best place first; and whether it may stand there: on the screen,
	// on no zone, on no other plate - skip is this mark's own, when it is being tried for a longer one - and near no
	// point the overlay names.
	spots := func(m *overlayMark, tw, th int) [][2]int {
		r, bw, bh := m.ring, m.Box[2]-m.Box[0]+1, m.Box[3]-m.Box[1]+1
		out := [][2]int{
			{r[0], r[1] - th},               // on top of the ring, at its left end
			{r[0], r[1] + r[3]},             // under it
			{r[0] + r[2], m.Y - th/2},       // to the right of it
			{r[0] - tw, m.Y - th/2},         // to the left
			{r[0] + r[2] - tw, r[1] - th},   // on top, at the right end
			{r[0] + r[2] - tw, r[1] + r[3]}, // under, at the right end
		}
		if tw*3 <= bw && th*3 <= bh {
			out = append(out, [2]int{m.Box[0] + 1, m.Box[1] + 1}) // inside the box, in its corner
		}
		return out
	}
	var placed [][4]int
	owner := map[int]int{} // which of the placed plates is which mark's
	free := func(i, n int, t [4]int, skip int) bool {
		m := &ms[i]
		if t[0] < 0 || t[1] < 0 || t[0]+t[2] > sw || t[1]+t[3] > sh-overlayShort {
			return false
		}
		near := grown(t, overlayClear)
		for j := range ms {
			o := &ms[j]
			if o.X >= near[0] && o.X < near[0]+near[2] && o.Y >= near[1] && o.Y < near[1]+near[3] {
				return false // it would stand on, or by, a point the overlay names
			}
			if j == i && n < 6 {
				continue // beside its own box: there by the way it is placed
			}
			if j != i && inside(m, o) && !inside(o, m) && !o.says {
				continue // a zone that holds this one, and has no print of its own to cover - a picture: the number may stand on that
			}
			if j != i && meet(t, box(o)) {
				return false
			}
		}
		for j, p := range placed {
			if j != skip && meet(t, p) {
				return false
			}
		}
		return true
	}
	for _, i := range order { // first every number: nothing is to cost a mark that
		m := &ms[i]
		tw, th := overlayPlateSize(m.Text, k)
		for n, s := range spots(m, tw, th) {
			if t := [4]int{s[0], s[1], tw, th}; free(i, n, t, -1) {
				m.Tag, m.Says, m.spot = t, m.Text, n
				owner[i] = len(placed)
				placed = append(placed, t)
				break
			}
		}
	}
	for _, i := range order { // then, where a mark has a name and there is room left for it, the name beside its number
		m := &ms[i]
		if m.Name == "" || m.Tag[2] == 0 {
			continue
		}
		short := m.Name // on a plate a long name is cut shorter than in the legend
		if len(short) > overlayName {
			short = strings.TrimSpace(short[:overlayName-2]) + ".."
		}
		line := m.Text + " " + short
		tw, th := overlayPlateSize(line, k)
		all := spots(m, tw, th)
		try := make([]int, 0, len(all)+1)
		if m.spot < len(all) {
			try = append(try, m.spot) // where its number stands already, if it can: the plate grows, and does not jump
		}
		for n := range all {
			if n != m.spot {
				try = append(try, n)
			}
		}
		for _, n := range try {
			if t := [4]int{all[n][0], all[n][1], tw, th}; free(i, n, t, owner[i]) {
				m.Tag, m.Says, m.spot = t, line, n
				placed[owner[i]] = t
				break
			}
		}
	}
	return ms
}

// The marks that stand, as things to draw, and as patches of the screen for the camera to put right. Every ring first,
// then every number: a number is never under a line.
func overlayDrawing(ms []overlayMark, lg *overlayLegend, sw, sh, k, dpi int) ([]overlayItem, []*overlayPatch) {
	band, edge := overlayRing(dpi)
	var items []overlayItem
	var patches []*overlayPatch
	side := func(m *overlayMark, r, in [4]int) { // one side of a ring: its white, and the colour laid on that
		r, in = clipped(r, sw, sh-overlayShort), clipped(in, sw, sh-overlayShort)
		if r[2] == 0 || in[2] == 0 {
			return
		}
		near := grown(r, overlayClear)
		for j := range ms {
			if o := &ms[j]; o.X >= near[0] && o.X < near[0]+near[2] && o.Y >= near[1] && o.Y < near[1]+near[3] {
				return // a point the overlay names lies on this side, or by it: the side is left out
			}
		}
		col := overlayColour(m.Type)
		items = append(items, overlayItem{X: r[0], Y: r[1], W: r[2], H: r[3], Col: overlayWhite}, overlayItem{X: in[0], Y: in[1], W: in[2], H: in[3], Col: col})
		patches = append(patches, &overlayPatch{key: patchKey{r[0], r[1], r[2], r[3], col, ""}, probe: in, at: len(items) - 2, n: 2})
	}
	t := band + edge
	for i := range ms {
		m := &ms[i]
		if !m.Live {
			continue
		}
		x, y, w, h := m.ring[0], m.ring[1], m.ring[2], m.ring[3]
		side(m, [4]int{x, y, w, t}, [4]int{x + edge, y + edge, w - 2*edge, band})              // the top,
		side(m, [4]int{x, y + h - t, w, t}, [4]int{x + edge, y + h - t, w - 2*edge, band})     // the bottom,
		side(m, [4]int{x, y + t, t, h - 2*t}, [4]int{x + edge, y + t, band, h - 2*t})          // the left
		side(m, [4]int{x + w - t, y + t, t, h - 2*t}, [4]int{x + w - t, y + t, band, h - 2*t}) // and the right
	}
	for i := range ms {
		m := &ms[i]
		if !m.Live || m.Tag[2] == 0 {
			continue
		}
		col, g := overlayColour(m.Type), m.Tag
		pix := overlayPlate(m.Says, col, k)
		items = append(items, overlayItem{X: g[0], Y: g[1], W: g[2], H: g[3], Col: col, Pix: pix})
		patches = append(patches, &overlayPatch{key: patchKey{g[0], g[1], g[2], g[3], col, m.Says}, probe: [4]int{g[0] + 1, g[1] + 1, g[2] - 2, 1}, at: len(items) - 1, n: 1, pix: pix})
	}
	if lg != nil { // the legend: a line for every named mark that stands
		var rows []legendRow
		said := "legend"
		for _, r := range lg.Rows {
			if r.mark < len(ms) && ms[r.mark].Live {
				rows = append(rows, r)
				said += "|" + r.Name + "@" + ms[r.mark].Text + r.Type
			}
		}
		if len(rows) > 0 {
			if said != overlay.legendText || len(overlay.legendPix) != lg.Rect[2]*lg.Rect[3]*4 {
				overlay.legendPix, overlay.legendText = lg.draw(rows), said
			}
			g := lg.Rect
			items = append(items, overlayItem{X: g[0], Y: g[1], W: g[2], H: g[3], Col: lg.edge, Pix: overlay.legendPix})
			patches = append(patches, &overlayPatch{key: patchKey{g[0], g[1], g[2], g[3], lg.edge, said}, probe: [4]int{g[0] + 1, g[1], g[2] - 2, 1}, at: len(items) - 1, n: 1})
		}
	}
	return items, patches
}

// A plate is not put up where another is still on its way down. The camera knows a patch by a strip of its colour, and
// by which patches it sees it knows how far the screen has got; two plates of one colour in one place, one going and
// one coming, it could not tell apart. So the newcomer waits: it is left out until the other has been seen off the
// screen, which takes a look of the camera's or two.
func overlayHoldLocked(items []overlayItem, patches []*overlayPatch) ([]overlayItem, []*overlayPatch) {
	overlay.held = false
	if len(overlay.cover) == 0 {
		return items, patches
	}
	want := make(map[patchKey]bool, len(patches))
	for _, p := range patches {
		want[p.key] = true
	}
	stands := map[patchKey]bool{}
	var leaving []*overlayPatch
	for _, q := range overlay.cover {
		if !q.going && want[q.key] {
			stands[q.key] = true
		} else if q.key.text != "" {
			leaving = append(leaving, q)
		}
	}
	if len(leaving) == 0 {
		return items, patches
	}
	keptI, keptP := make([]overlayItem, 0, len(items)), make([]*overlayPatch, 0, len(patches))
	for _, p := range patches {
		hold := false
		if p.key.text != "" && !stands[p.key] {
			r := [4]int{p.key.x, p.key.y, p.key.w, p.key.h}
			for _, q := range leaving {
				if q.key != p.key && meet(r, [4]int{q.key.x, q.key.y, q.key.w, q.key.h}) {
					hold = true
					break
				}
			}
		}
		if hold {
			overlay.held = true
			continue
		}
		at := len(keptI)
		keptI = append(keptI, items[p.at:p.at+p.n]...)
		p.at = at
		keptP = append(keptP, p)
	}
	return keptI, keptP
}

// The shape of everything drawn, taken together, as Windows likes a shape best: rows of rectangles, top to bottom and
// left to right, no two of them sharing a pixel. The things drawn lie over one another - a number on a ring, two rings
// crossing - and a list of rectangles that overlap is not a shape every Windows takes.
func overlayBands(items []overlayItem) [][4]int {
	if len(items) == 0 {
		return nil
	}
	ys := make([]int, 0, 2*len(items))
	byTop := make([]int, len(items))
	for i := range items {
		ys = append(ys, items[i].Y, items[i].Y+items[i].H)
		byTop[i] = i
	}
	sort.Ints(ys)
	sort.Slice(byTop, func(a, b int) bool { return items[byTop[a]].Y < items[byTop[b]].Y })
	var out [][4]int
	var active []int
	var row, was [][2]int // what one row of the shape covers, from left to right: where each stretch begins and ends
	next, wasAt, wasEnd := 0, 0, 0
	for b := 0; b+1 < len(ys); b++ {
		y0, y1 := ys[b], ys[b+1]
		if y1 == y0 {
			continue
		}
		for next < len(byTop) && items[byTop[next]].Y <= y0 {
			active = append(active, byTop[next])
			next++
		}
		keep := active[:0]
		row = row[:0]
		for _, i := range active {
			if it := &items[i]; it.Y+it.H > y0 {
				keep = append(keep, i)
				row = append(row, [2]int{it.X, it.X + it.W})
			}
		}
		active = keep
		if len(row) == 0 {
			was = was[:0]
			continue
		}
		sort.Slice(row, func(a, b int) bool { return row[a][0] < row[b][0] })
		n := 0
		for _, s := range row[1:] { // stretches that touch or overlap are one
			if s[0] <= row[n][1] {
				row[n][1] = max(row[n][1], s[1])
			} else {
				n++
				row[n] = s
			}
		}
		row = row[:n+1]
		same := wasEnd == y0 && len(was) == len(row)
		for i := 0; same && i < len(row); i++ {
			same = was[i] == row[i]
		}
		if same { // the row above covers the same: one taller row
			for i := wasAt; i < len(out); i++ {
				out[i][3] += y1 - y0
			}
		} else {
			wasAt = len(out)
			for _, s := range row {
				out = append(out, [4]int{s[0], y0, s[1] - s[0], y1 - y0})
			}
			was = append(was[:0], row...)
		}
		wasEnd = y1
	}
	return out
}

/* ---------------------------------------------------------------- what stands, and when ---------------------------------------------------------------- */

// The overlay is to be on the screen: it is switched on, nothing else is going on, and the bar has had its say.
func overlayStandLocked(now time.Time) bool {
	return overlay.on && mode == "idle" && !now.Before(barUntil)
}

// What is to be on the screen is worked out afresh: after a reading, after a mark has come down, when a recording or a
// run begins or ends. Where that is a different drawing from the one before, the platform side has a new generation
// to draw, and the camera a new list of what it has to put right: the patches still there, the new ones, and - until
// they are out of the picture - the ones that have just been told to go.
func overlayBuildLocked(now time.Time) {
	stand := overlayStandLocked(now)
	if stand == overlay.stand && !overlay.dirty {
		return
	}
	overlay.dirty = false
	if !stand {
		overlay.marks, overlay.ref, overlay.numbers, overlay.bare = nil, nil, 0, 0 // read for a screen that will not be the same when it is next wanted
		overlay.legend, overlay.zones, overlay.zkeys, overlay.zlooks, overlay.zf = nil, nil, nil, nil, nil
	}
	if stand && !overlay.stand {
		touchLocked() // the page is to hand over its newest reading
	}
	overlay.stand = stand
	var items []overlayItem
	var patches []*overlayPatch
	if !overlay.shut { // a mouse on the move: the marks are all still there, and none of them is drawn
		lg := overlay.legend
		if lg != nil && (!lg.Live || overlay.peek) {
			lg = nil // not up yet - or stepped aside, to let the camera see what the last thing pressed has done
		}
		items, patches = overlayDrawing(overlay.marks, lg, overlay.w, overlay.h, overlay.k, overlay.dpi)
		items, patches = overlayHoldLocked(items, patches)
	}
	same := len(patches) == len(overlay.keys)
	for i := 0; same && i < len(patches); i++ {
		same = patches[i].key == overlay.keys[i]
	}
	if same {
		return
	}
	overlay.gen++
	overlay.items, overlay.rects, overlay.keys = items, overlayBands(items), make([]patchKey, len(patches))
	was := make(map[patchKey]*overlayPatch, len(overlay.cover))
	for _, p := range overlay.cover {
		was[p.key] = p
	}
	next := make([]*overlayPatch, 0, len(patches)+len(was))
	for i, p := range patches {
		overlay.keys[i] = p.key
		if q := was[p.key]; q != nil { // it stood already, or was on its way out and is wanted after all
			if q.going {
				q.going, q.again, q.shown, q.since = false, true, false, now
			}
			p = q
			delete(was, p.key)
		} else {
			p.born, p.since = overlay.gen, now
		}
		next = append(next, p)
	}
	for _, q := range was { // what is no longer wanted: told to go, and watched until it has
		if !q.going {
			q.going, q.gone, q.since = true, overlay.gen, now
		}
		next = append(next, q)
	}
	overlay.cover = next
	overlayMaskLocked()
	live := 0
	for i := range overlay.marks {
		if overlay.marks[i].Live {
			live++
		}
	}
	if live > 0 && overlay.told == 0 || live == 0 && overlay.told > 0 { // said once as the marks go up, not every time the mouse stops
		overlay.told = live
		if live > 0 {
			log.Printf("  overlay: %d boxes on the screen, %d of them with their numbers", live, overlay.numbers)
		}
	}
}

// Where the pointer is, each time the platform side asks what to show - many times a second. From that: whether the
// mouse is on the move, and with it whether anything is to be drawn just now.
func overlayPointerLocked(x, y int, tick uint32, now time.Time) {
	if tick != overlay.tick {
		overlay.tick, overlay.inputAt = tick, now
	}
	if peek := overlay.on && overlay.legend != nil && now.Sub(overlay.inputAt) < overlayPeek; peek != overlay.peek {
		overlay.peek, overlay.dirty = peek, true
		overlayBuildLocked(now)
		overlayTellLocked()
	}
	if at := [2]int{x, y}; !overlay.ptrOK {
		overlay.ptr, overlay.ptrOK = at, true
	} else if abs(x-overlay.ptr[0]) >= overlayStir || abs(y-overlay.ptr[1]) >= overlayStir {
		if !overlay.hops[0].IsZero() && now.Sub(overlay.hops[0]) <= overlayRun {
			overlay.travel = now // somewhere new for the third time in so short a while: it is being carried
		}
		overlay.ptr, overlay.hops[0], overlay.hops[1] = at, overlay.hops[1], now
	}
	// nothing is drawn while a hand carries the mouse - nor, from the moment a round's marks are told down until the
	// round is over, while HUELLA goes round the things that have no name
	if shut := overlay.on && (overlay.dark || hover.down || !overlay.travel.IsZero() && now.Sub(overlay.travel) < overlayRest); shut != overlay.shut {
		overlay.shut, overlay.dirty = shut, true
		overlayBuildLocked(now)
		touchLocked() // the page says which it is
	}
}

// one byte to the pixel: 1 where a mark stands, with the little more the camera puts back round it
func overlayMaskLocked() {
	w, h := overlay.w, overlay.h
	if w <= 0 || h <= 0 {
		overlay.mask, overlay.maskW = nil, 0
		return
	}
	if len(overlay.mask) != w*h {
		overlay.mask = make([]byte, w*h)
	} else {
		clear(overlay.mask)
	}
	overlay.maskW = w
	for _, p := range overlay.cover {
		if p.going {
			continue
		}
		r := clipped(grown([4]int{p.key.x, p.key.y, p.key.w, p.key.h}, overlaySpill), w, h)
		for y := r[1]; y < r[1]+r[3]; y++ {
			row := overlay.mask[y*w+r[0] : y*w+r[0]+r[2]]
			for i := range row {
				row[i] = 1
			}
		}
	}
}

// The platform side asks what it is to have on the screen. That is also when the pointer is looked for: the answer
// depends on whether the mouse is on the move.
func overlayWanted() overlayView {
	x, y := cursorPos()
	tick := lastInput()
	mu.Lock()
	defer mu.Unlock()
	now := time.Now()
	overlayPointerLocked(x, y, tick, now)
	overlayBuildLocked(now)
	return overlayView{Gen: overlay.gen, Up: overlay.stand && len(overlay.items) > 0, Solid: overlay.solid, W: overlay.w, H: overlay.h - overlayShort, Items: overlay.items, Rects: overlay.rects}
}

// The platform side reports: this generation is what it has put on the screen - or, with a reason, that it cannot put
// the overlay on the screen at all.
func overlayShown(gen int, why string) {
	mu.Lock()
	defer mu.Unlock()
	if why != overlay.err {
		if why != "" {
			log.Printf("  the overlay could not be put up: %s", why)
		}
		overlay.err = why
		touchLocked()
	}
	if gen != overlay.drawn {
		overlay.drawn, overlay.drawnAt = gen, time.Now()
	}
}

/* ---------------------------------------------------------------- the camera's side ---------------------------------------------------------------- */

// Two pictures show the same in and round a mark - or as good as the same: a few pixels inside a box, a caret
// blinking, are let pass.
func overlaySame(a, b []byte, w int, m *overlayMark) bool {
	most := max(overlayFew, (m.Box[2]-m.Box[0]+1)*(m.Box[3]-m.Box[1]+1)/40)
	n := 0
	look := func(r [4]int) bool {
		for y := r[1]; y < r[1]+r[3]; y++ {
			i := (y*w + r[0]) * 4
			ra, rb := a[i:i+r[2]*4], b[i:i+r[2]*4]
			if bytes.Equal(ra, rb) {
				continue
			}
			for j := 0; j < len(ra); j += 4 {
				if ra[j] != rb[j] || ra[j+1] != rb[j+1] || ra[j+2] != rb[j+2] {
					if n++; n > most {
						return false
					}
				}
			}
		}
		return true
	}
	if !look(m.watch) {
		return false
	}
	if m.Tag[2] > 0 {
		return look(clipped(grown(m.Tag, 2), w, len(a)/4/w))
	}
	return true
}

// How much of a patch is in a picture: of the pixels of its strip of flat colour, how many are that colour there. For
// a patch that has been told to go, what lies under another mark that still stands is not counted - it would say yes
// for the wrong mark.
func overlayProbe(buf []byte, w, h int, p *overlayPatch) (n, hit int) {
	r := clipped(p.probe, w, h)
	near := func(a, b byte) bool { return a >= b-min(b, 8) && a <= b+min(255-b, 8) }
	for y := r[1]; y < r[1]+r[3]; y++ {
		for x := r[0]; x < r[0]+r[2]; x++ {
			if p.going && overlay.maskW == w && len(overlay.mask) == w*h && overlay.mask[y*w+x] != 0 {
				continue
			}
			n++
			if i := (y*w + x) * 4; near(buf[i], p.key.col[2]) && near(buf[i+1], p.key.col[1]) && near(buf[i+2], p.key.col[0]) {
				hit++
			}
		}
	}
	return n, hit
}

// Is a plate in a picture, print and all? Its strip of flat colour says only that its colour is there, and so would a
// banner of that colour; this holds the whole of it against what was drawn, pixel for pixel.
func overlayThere(buf []byte, w, h int, p *overlayPatch) bool {
	k := &p.key
	if len(p.pix) != k.w*k.h*4 || k.x < 0 || k.y < 0 || k.x+k.w > w || k.y+k.h > h {
		return false
	}
	near := func(a, b byte) bool { return a >= b-min(b, 8) && a <= b+min(255-b, 8) }
	off := 0
	for y := 0; y < k.h; y++ {
		for x := 0; x < k.w; x++ {
			i, j := ((k.y+y)*w+k.x+x)*4, (y*k.w+x)*4
			if !near(buf[i], p.pix[j]) || !near(buf[i+1], p.pix[j+1]) || !near(buf[i+2], p.pix[j+2]) {
				if off++; off*50 > k.w*k.h {
					return false
				}
			}
		}
	}
	return true
}

// The overlay switches itself off, and says why: its own camera could not be kept from it.
func overlayQuitLocked(now time.Time, why string, n int) {
	overlay.on, overlay.dirty, overlay.marks, overlay.sent, overlay.ref, overlay.legend = false, true, nil, nil, nil, nil
	overlayBuildLocked(now)
	overlay.quit = why
	log.Printf("overlay off, of its own accord: %s (%d of its marks)", why, n)
	touchLocked()
}

// The camera has taken a picture, and the overlay may be in it. Before it is anybody's frame:
//
// What is in the picture is looked at, for what it proves. A patch that has never been on the screen before and is
// in the picture now: the screen has got at least as far as the generation that put it up. A patch that was in the
// picture and is gone: at least as far as the generation that took it away. A patch that was told to go is forgotten
// once the screen is proved to have got that far - not before: not being in the picture is no proof, it may not have
// got there yet.
//
// Under every patch that is left - a mark that stands, or one not proved gone - the screen is put back as it was last
// seen clean.
//
// The screen round every standing mark is held against that last clean sight of it: where it has changed, the mark is
// told to go. The marks that are waiting - read off a frame, and not up yet - are held against the frame they were
// read from: where the screen is still as it was read, the mark goes up. And so is a mark that came down, when the
// screen round it has gone back to what was read.
//
// The picture is fit to be a frame - true is said - only when no patch is on its way out: until then there may be a
// mark in it that nothing has been put back under.
func overlayCleanLocked(buf []byte, w, h int, shot time.Time) bool {
	if len(overlay.cover) == 0 && overlay.ref == nil && !(overlay.shut && len(overlay.marks) > 0) { // no mark to put right, none waiting - and none kept back out of the mouse's way, to be watched all the same
		if !overlay.on {
			overlay.base, overlay.sent = nil, nil
		}
		return true
	}
	base := overlay.base
	fits := base != nil && base.w == w && base.h == h && overlay.w == w && overlay.h == h
	saw := func(seen int) {
		if seen != overlay.seen {
			overlay.seen = seen
			log.Printf("  overlay: the camera's own picture %s", map[int]string{0: "does not have it in it", 1: "has it in it: what stands under each mark is put back"}[seen])
			touchLocked()
		}
	}
	lost := 0                                                                           // patches that have stood a second and more and are not in the picture
	asked := overlay.drawn >= overlay.gen && shot.Sub(overlay.drawnAt) >= overlaySettle // the screen has been asked for all there is to ask, and not just now
	for _, p := range overlay.cover {
		p.here = false
		if !asked || p.shown && !p.going {
			continue // nothing to be learnt just now - or, of a patch that stands and has been seen, nothing more
		}
		n, hit := overlayProbe(buf, w, h, p)
		switch there, away := n >= 4 && hit*10 >= n*9, n >= 4 && hit*10 <= n; {
		case there && !p.going:
			p.shown = true
			overlay.reached = max(overlay.reached, p.born)
			saw(1)
		case there:
			p.shown, p.here = true, true
		case away && p.going && p.shown && !p.again:
			overlay.reached = max(overlay.reached, p.gone)
		case away && !p.going && shot.Sub(p.since) > time.Second:
			lost++
		}
	}
	if lost >= 3 && overlay.seen < 0 {
		saw(0)
	}
	stuck := 0 // plates told to go long since, given up on now - and in this very picture still, print and all
	keep := overlay.cover[:0]
	for _, p := range overlay.cover {
		if p.going && (overlay.seen == 0 || overlay.reached >= p.gone && !p.here || shot.Sub(p.since) > overlayLinger) {
			if overlay.seen != 0 && p.here && overlayThere(buf, w, h, p) {
				stuck++
			}
			continue // off the screen: proved so - or this camera's picture never has the overlay in it - or given up on
		}
		keep = append(keep, p)
	}
	for i := len(keep); i < len(overlay.cover); i++ {
		overlay.cover[i] = nil
	}
	if overlay.held && len(keep) < len(overlay.cover) {
		overlay.dirty = true // something is off the screen: a plate that was waiting for its place may have it now
	}
	overlay.cover = keep
	if stuck >= overlaySelf && overlay.on {
		// The screen was told to take those down, and has not: whatever is asked of it, it keeps what it has. Nothing
		// more can be put right under them - there is no knowing what stands there now - and the reader would box
		// them as things on the screen. So the overlay stops, with the reason, sooner than box its own boxes.
		overlayQuitLocked(shot, "marks it had taken down would not leave the screen: this program's camera could not be kept from them", stuck)
	}
	if !fits { // nothing to put back from - the screen has changed its size: every mark goes, and the camera waits them out
		for i := range overlay.marks {
			overlay.marks[i].Live, overlay.marks[i].wait = false, false
		}
		overlay.ref, overlay.legend, overlay.dirty = nil, nil, true
		overlayBuildLocked(shot)
		return len(overlay.cover) == 0
	}
	for _, p := range overlay.cover {
		r := clipped(grown([4]int{p.key.x, p.key.y, p.key.w, p.key.h}, overlaySpill), w, h)
		for y := r[1]; y < r[1]+r[3]; y++ {
			i := (y*w + r[0]) * 4
			copy(buf[i:i+r[2]*4], base.px[i:i+r[2]*4])
		}
	}
	turned := false
	if !bytes.Equal(buf, base.px) {
		for i := range overlay.marks {
			if m := &overlay.marks[i]; m.Live && !overlaySame(buf, base.px, w, m) {
				m.Live, turned = false, true
			}
		}
		if lg := overlay.legend; lg != nil && lg.Live && !legendSame(buf, base.px, w, lg.watch) {
			lg.Live, turned = false, true // the screen has changed where the legend stands, or beside it: it comes down until a place is found for it anew
		}
	}
	if ref := overlay.ref; ref != nil {
		overlay.ref = nil
		for i := range overlay.marks {
			m := &overlay.marks[i]
			if !m.wait {
				continue
			}
			m.wait = false
			if ref.w == w && ref.h == h && overlaySame(buf, ref.px, w, m) && (ref == base || overlaySame(buf, base.px, w, m)) {
				m.Live, turned = true, true
			}
		}
		if lg := overlay.legend; lg != nil && lg.wait {
			lg.wait = false
			if ref.w == w && ref.h == h && legendSame(buf, ref.px, w, lg.watch) && (ref == base || legendSame(buf, base.px, w, lg.watch)) {
				lg.Live, turned = true, true
			}
		}
	}
	// A mark that came down because the screen changed round it goes up again when the screen there is once more as
	// it was read: a thing that was drawn afresh and looks as it did, a label that came up over it and went. A screen
	// that has gone back to what it was is no new frame, so there is no new reading to put the mark back: it would
	// stay down until something else changed. The legend the same.
	if zf := overlay.zf; zf != nil && zf.w == w && zf.h == h && zf.id == overlay.read {
		for i := range overlay.marks {
			if m := &overlay.marks[i]; !m.Live && !m.wait && overlaySame(buf, zf.px, w, m) && (zf == base || overlaySame(buf, base.px, w, m)) {
				m.Live, turned = true, true
			}
		}
		if lg := overlay.legend; lg != nil && !lg.Live && !lg.wait && legendSame(buf, zf.px, w, lg.watch) && (zf == base || legendSame(buf, base.px, w, lg.watch)) {
			lg.Live, turned = true, true
		}
	}
	if turned || overlay.dirty {
		overlay.dirty = true
		overlayBuildLocked(shot)
		overlayTellLocked()
	}
	for _, p := range overlay.cover {
		if p.going {
			return false
		}
	}
	return true
}

/* ---------------------------------------------------------------- the page's side ---------------------------------------------------------------- */

// How the legend is - "" not wanted; "up"; "wait" for a place, or for names; "aside" for what was just pressed; "no
// room" - and how many of the marks have a name.
func overlayTableLocked() (string, int) {
	named := 0
	for i := range overlay.marks {
		if overlay.marks[i].Name != "" {
			named++
		}
	}
	legend := ""
	if lg := overlay.legend; overlay.legendMode != 0 {
		switch {
		case lg != nil && lg.Live && (overlay.peek || overlay.shut):
			legend = "aside"
		case lg != nil && lg.Live:
			legend = "up"
		case lg == nil && named > 0 && overlay.zf != nil:
			legend = "no room"
		default:
			legend = "wait"
		}
	}
	return legend, named
}

// The page says how the legend is and how many names there are: it is told when either has changed.
func overlayTellLocked() {
	legend, named := overlayTableLocked()
	if t := legend + " " + strconv.Itoa(named); t != overlay.said {
		overlay.said = t
		touchLocked()
	}
}

func overlayStateLocked(dpi int) map[string]any {
	k := overlay.k
	if !overlay.kOK {
		k = overlayKFor(dpi)
	}
	live := 0
	for i := range overlay.marks {
		if overlay.marks[i].Live {
			live++
		}
	}
	legend, named := overlayTableLocked()
	walk, walkAt, walkOf := hoverStateLocked(time.Now())
	var seen any // whether the camera's own picture has the overlay in it, once that is known
	if overlay.seen >= 0 && overlay.on {
		seen = overlay.seen == 1
	}
	return map[string]any{"on": overlay.on, "dark": overlay.dark, "solid": overlay.solid, "stand": overlay.stand, "size": k, "min": overlayKMin, "max": overlayKMax, "px": typePx(k), "pxs": overlayPxs,
		"names": names.on, "named": named, "nameless": names.err, "legend": overlay.legendMode, "table": legend,
		"hover": hover.on, "walk": walk, "walkAt": walkAt, "walkOf": walkOf, "walkBase": hover.baseID, "learnt": hover.found, "alike": hover.same, "pics": hover.pics,
		"boxes": len(overlay.marks), "live": live, "numbers": overlay.numbers, "bare": overlay.bare, "frame": overlay.read, "err": overlay.err, "quit": overlay.quit, "seen": seen, "shut": overlay.shut}
}

// The overlay is switched on, or off: by the page, or by its key on the halo.
func overlayTurnLocked(on bool) {
	if on == overlay.on {
		return
	}
	overlay.on, overlay.dirty = on, true
	overlay.marks, overlay.ref, overlay.numbers, overlay.bare, overlay.told = nil, nil, 0, 0, 0
	overlay.legend, overlay.zones, overlay.zkeys, overlay.zlooks, overlay.zf = nil, nil, nil, nil, nil
	if on {
		overlay.fresh, overlay.seen, overlay.quit = frameSeq, -1, ""
		if mode == "idle" {
			latest, before = nil, nil // the camera has been off: what it last saw is not this screen
		}
		log.Printf("overlay on   every zone the reader finds is boxed on the screen, with the x,y of its middle")
	} else {
		overlay.sent, overlay.dark = nil, false
		log.Printf("overlay off")
	}
}

// The same from the halo, which has no page behind it to have said first what the display is like.
func overlaySwitchLocked(on bool, dpi int, now time.Time) {
	overlay.dpi = dpi
	if !overlay.kOK {
		overlay.k, overlay.kOK = overlayKFor(dpi), true
	}
	overlayTurnLocked(on)
	overlayBuildLocked(now)
	touchLocked()
}

// The page switches the overlay on or off, or says how large its numbers are to be. Whoever asks is told how the
// overlay stands, mark by mark - asked with nothing, that is all that happens.
func handleOverlay(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	dpi := screenDPI()
	mu.Lock()
	defer mu.Unlock()
	overlay.dpi = dpi
	if !overlay.kOK {
		overlay.k, overlay.kOK = overlayKFor(dpi), true
	}
	if scope.on || scope.arming {
		// SCOPE (kit.go) has the overlay to itself until it is done: it has put these switches where it needs them,
		// and puts them back. Asked for meanwhile, they are left as they are.
		for _, k := range []string{"on", "names", "legend", "hover"} {
			q.Del(k)
		}
	}
	again := false // what is on the screen is to be laid out once more: with names or without, with a legend or without
	if q.Has("names") {
		if on := q.Get("names") == "1"; on != names.on {
			names.on, again = on, true
		}
	}
	if q.Has("legend") {
		if m, _ := strconv.Atoi(q.Get("legend")); m >= 0 && m <= 2 && m != overlay.legendMode {
			overlay.legendMode, again = m, true
		}
	}
	if again {
		defer func() { go overlayRelayout(true) }()
	}
	if q.Has("hover") { // the pointer walked over what has no name: on, or off - and whoever pressed that had a hand on the mouse
		if on := q.Get("hover") == "1"; on != hover.on {
			hover.on, hover.hand = on, time.Now()
			// Switched off or on, it forgets where it has been: switched on again it goes round afresh. That is the way
			// to have a place looked at a second time with nothing pressed in between.
			hoverForgetLocked()
			if on {
				log.Printf("hover on   with the hands off the mouse and the keys, the pointer goes round what has no name and what comes up is read     nothing is pressed")
			} else {
				log.Printf("hover off")
			}
		}
	}
	if q.Has("size") {
		k, err := strconv.Atoi(q.Get("size"))
		if err != nil {
			http.Error(w, "not a size", http.StatusBadRequest)
			return
		}
		if k = max(overlayKMin, min(k, overlayKMax)); k != overlay.k {
			overlay.k = k
			for i := range overlay.marks { // laid out for numbers of another size: the page hands the reading over again
				overlay.marks[i].Live, overlay.marks[i].wait = false, false
			}
			overlay.ref, overlay.legend, overlay.dirty = nil, nil, true
		}
	}
	if q.Has("solid") { // the other kind of window: the platform side makes it anew, with the same marks on it
		overlay.solid = q.Get("solid") == "1"
	}
	if q.Has("on") {
		overlayTurnLocked(q.Get("on") == "1")
	}
	overlayBuildLocked(time.Now())
	if q.Has("on") || q.Has("size") || q.Has("solid") || q.Has("names") || q.Has("legend") || q.Has("hover") {
		touchLocked()
	}
	st := overlayStateLocked(dpi)
	st["marks"] = overlay.marks
	if overlay.marks == nil {
		st["marks"] = []overlayMark{}
	}
	if lg := overlay.legend; lg != nil {
		st["key"] = lg // the legend: where it stands and what it lists
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(st)
}

// The page hands over a reading: the zones LINCE found on one frame. They become the marks - each of them standing
// only if the screen round it is still as it was on that frame.
func handleZones(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Frame int64         `json:"frame"`
		Zones []overlayZone `json:"zones"`
		Texts bool          `json:"texts"` // HOVER is on, and - once a round is - with it:
		News  []struct {    // the print found in the parts of the picture that are not as they were in the picture
			B [4]int `json:"b"`
			W string `json:"w"`
		} `json:"news"`
		Base  int64 `json:"base"`  // of this number, the one the round began with;
		Flood bool  `json:"flood"` // or the word that too much has changed for that
		Quick bool  `json:"quick"` // and that is all of it: the picture was not read whole
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<22)).Decode(&in) != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	held := func() *frame { // the frame the reading was made from, if this program still has it
		for _, f := range []*frame{overlay.sent, latest} {
			if f != nil && f.id == in.Frame {
				return f
			}
		}
		return nil
	}
	news := func() { // what the page found in the parts of the picture that have changed since the round began
		overlay.news, overlay.newsBase, overlay.flood = nil, in.Base, in.Flood
		for _, n := range in.News {
			if t := strings.TrimSpace(n.W); t != "" && len(overlay.news) < 64 {
				overlay.news = append(overlay.news, hoverLine{n.B, t})
			}
		}
	}
	if in.Quick {
		// A round of HOVER's is on, and the page has not read this picture whole: it has held it against the picture
		// the round began with and read what is no longer the same. That is all a round wants of a picture, and on a
		// large screen it is the difference between a walk and a crawl. The marks stay as they were read.
		mu.Lock()
		defer mu.Unlock()
		f := held()
		if f == nil || !hover.going || in.Base != hover.baseID {
			http.Error(w, "not now", http.StatusConflict)
			return
		}
		overlay.look, overlay.lookAt = f.id, f.at
		news()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"quick": true})
		return
	}
	mu.Lock()
	f := held()
	ok := overlayStandLocked(time.Now()) && f != nil && in.Frame > overlay.fresh
	mu.Unlock()
	if !ok {
		http.Error(w, "not now", http.StatusConflict)
		return
	}
	if len(in.Zones) > overlayMost {
		in.Zones = in.Zones[:overlayMost]
	}
	for i := range in.Zones {
		in.Zones[i].X = clipTo(strings.Join(strings.Fields(in.Zones[i].X), " "), 80)
	}
	keys := nameKeys(in.Zones, f) // the long part - this, and the laying out - is done with nothing held up
	mu.Lock()
	k, dpi, mode, stood := overlay.k, overlay.dpi, overlay.legendMode, overlayLegendAtLocked()
	mu.Unlock()
	looks := hoverLooks(in.Zones, keys, f, dpi)
	var pics []bool
	if in.Texts {
		pics = hoverPictures(in.Zones, looks)
	}
	mu.Lock()
	nameResolveLocked(in.Zones, keys, looks)
	mu.Unlock()
	marks := overlayLayout(in.Zones, f.w, f.h, k, dpi)
	lg := overlayLegendPlace(marks, f, k, dpi, mode, stood)
	mu.Lock()
	defer mu.Unlock()
	now := time.Now()
	if !overlayStandLocked(now) || overlay.k != k || overlay.legendMode != mode || held() != f || latest == nil || latest.w != f.w || latest.h != f.h {
		http.Error(w, "not now", http.StatusConflict)
		return
	}
	// Is the reader reading the overlay itself? It should never see it: the camera takes every mark out of the
	// picture. Two things say that it has. A zone found where one of the overlay's own numbers stands: a number is
	// only ever put where no zone was. And a zone that reads as two numbers which are, to the pixel, the middle of
	// another zone of the same reading: that is one of the overlay's numbers, read off the screen. A few of either,
	// and the overlay is switched off, with the reason: boxes drawn round its own boxes are worse than none.
	self := 0
	for i := range overlay.marks {
		if overlay.dark {
			break // nothing of it is on the screen: there is nothing of its own to be read
		}
		if m := &overlay.marks[i]; m.Live && m.Tag[2] > 0 {
			for j := range marks {
				if o := &marks[j]; o.X >= m.Tag[0] && o.X < m.Tag[0]+m.Tag[2] && o.Y >= m.Tag[1] && o.Y < m.Tag[1]+m.Tag[3] {
					self++
					break
				}
			}
		}
	}
	for i, z := range in.Zones {
		xs, ys, two := strings.Cut(z.N, ",")
		x, e1 := strconv.Atoi(xs)
		y, e2 := strconv.Atoi(ys)
		if !two || e1 != nil || e2 != nil || overlay.dark {
			continue
		}
		for j := range marks {
			if o := &marks[j]; j != i && abs(o.X-x) <= 2 && abs(o.Y-y) <= 2 {
				self++
				break
			}
		}
	}
	if self >= overlaySelf {
		overlayQuitLocked(now, "the reader began to read the overlay's own marks: this program's camera could not be kept from them", self)
		http.Error(w, overlay.quit, http.StatusConflict)
		return
	}
	overlay.zones, overlay.zkeys, overlay.zlooks, overlay.zpics, overlay.zf, overlay.texts = in.Zones, keys, looks, pics, f, in.Texts
	overlay.look, overlay.lookAt = f.id, f.at
	news()
	overlayApplyLocked(marks, lg, f, now)
	nameAskLocked(in.Zones, keys, looks)
	live := 0
	for i := range marks {
		if marks[i].Live {
			live++
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"boxes": len(marks), "live": live, "numbers": overlay.numbers, "bare": overlay.bare})
}

// The marks of a layout go up in place of those that were there - and the legend with them.
//
// A mark that stands, for a zone the new layout has in the same place, goes on standing: the camera has watched the
// screen under it all the while. Every other mark waits for the camera's next look. So with the legend: where it
// stood and stands again it stays up, and anywhere else it waits.
func overlayApplyLocked(marks []overlayMark, lg *overlayLegend, f *frame, now time.Time) {
	stood := make(map[[4]int]string, len(overlay.marks))
	for i := range overlay.marks {
		if m := &overlay.marks[i]; m.Live {
			stood[m.Box] = m.Type
		}
	}
	overlay.numbers, overlay.bare, overlay.ref = 0, 0, nil
	for i := range marks {
		m := &marks[i]
		if m.Live = stood[m.Box] == m.Type; !m.Live {
			m.wait, overlay.ref = true, f
		}
		if m.Tag[2] > 0 {
			overlay.numbers++
		} else {
			overlay.bare++
		}
	}
	if lg != nil {
		if was := overlay.legend; was != nil && was.Live && was.Rect == lg.Rect {
			lg.Live = true
		} else {
			lg.wait, overlay.ref = true, f
		}
	}
	overlay.legend = lg
	overlay.marks, overlay.w, overlay.h, overlay.read, overlay.base, overlay.dirty = marks, f.w, f.h, f.id, latest, true
	overlayBuildLocked(now)
	overlayTellLocked()
}

// where the legend stands, if it stands: a new one is put in the same place where it can be
func overlayLegendAtLocked() [4]int {
	if lg := overlay.legend; lg != nil && lg.Live {
		return lg.Rect
	}
	return [4]int{}
}

// What is on the screen is laid out once more from the reading it came from: names have come in, or are no longer
// wanted, or the legend is. Nothing is read again, and a mark that stands and keeps its place goes on standing. With
// ask set - names have just been asked for, on the page - whatever of the reading has no name yet is asked after.
func overlayRelayout(ask bool) {
	mu.Lock()
	f := overlay.zf
	if f == nil || !overlay.on || !overlayStandLocked(time.Now()) || overlay.read != f.id {
		mu.Unlock()
		return
	}
	zs := append([]overlayZone(nil), overlay.zones...)
	looks := overlay.zlooks
	nameResolveLocked(zs, overlay.zkeys, looks)
	k, dpi, mode, stood := overlay.k, overlay.dpi, overlay.legendMode, overlayLegendAtLocked()
	mu.Unlock()
	marks := overlayLayout(zs, f.w, f.h, k, dpi)
	lg := overlayLegendPlace(marks, f, k, dpi, mode, stood)
	mu.Lock()
	defer mu.Unlock()
	now := time.Now()
	if !overlay.on || !overlayStandLocked(now) || overlay.zf != f || overlay.read != f.id || overlay.k != k || overlay.legendMode != mode || latest == nil || latest.w != f.w || latest.h != f.h {
		return
	}
	overlayApplyLocked(marks, lg, f, now)
	if ask {
		nameAskLocked(zs, overlay.zkeys, looks)
	}
	touchLocked()
}
