//go:build !windows

// A stand-in for the screen, the mouse, the keyboard and the hands, so that everything else can be run and tested on a
// machine with no Windows on it. The screen is a PNG; a test presses the mouse and the keys and reads back what the
// hands were told to do. As on the real thing, the ears hear the hands: a key or a button the hands hold reads as down.
//
//	/sim/screen?png=path         put this picture on the stand-in screen
//	/sim/down?x=&y=&vk=1&ms=&n=  press a key or mouse button (vk 1 = left, 2 = right, 4 = the wheel pressed down) at x,y for ms; with n it is held until the
//	                             keyboard repeats it, going down n times in all; with swap=path the screen first
//	                             changes to that picture, and the press comes the moment the camera has taken it;
//	                             with then=x,y the pointer is at x,y the moment a button of the mouse comes up: a
//	                             hand that does not stop when it lets go - the stand-in's hook hears each button of
//	                             the mouse go down and come up, there and then, as the hook of a real Windows does;
//	                             with late=ms the ears hear of the press only that long after it was made - and,
//	                             where that is as long as the press itself, not at all; with echo=1 a key of the
//	                             halo's is handed to the program each of the n times it goes down, not once
//	/sim/title?t=                the window title reported under the cursor and for the window that has the keyboard
//	/sim/log                     every click and key the hands were asked for, in order; /sim/log?clear=1 empties it;
//	                             /sim/log?t=1 gives each with when it was done, on the clock /sim/walk goes by
//
// The row: a key of F1..F11 pressed through /sim/down while the program has taken the row goes to the program and to
// nobody else, whatever modifiers are down. Any other press of F1..F12 goes to the window in front, which here is a list.
//
//	/sim/taken?vk=&on=1          another program has this key of the row: the program cannot take it
//	/sim/app                     what of F1..F12 reached the window in front, in order; /sim/app?clear=1 empties it
//
// A selection: a button pressed through /sim/down stays down for ms; /sim/move while it is down makes it a drag. The
// hands' own selection is logged as a press and a release, with how many moves the cursor made in between.
//
//	/sim/move?x=&y=              the cursor goes there
//	/sim/ear?off=1               from now on this is a Windows whose hook says nothing of the buttons of the mouse: a press
//	                             is put where the pointer is when the ears find it, as it was up to r29; ?off=0 undoes it
//
// The wheel: it is heard only while the program is listening - on the real thing, while its hook is on the mouse. A
// turn of the hands' own is logged with "wheel": true and how far it went.
//
//	/sim/wheel?x=&y=&dy=&dx=&n=&ms=  turn the stand-in wheel with the cursor at x,y: n moves of dy (and dx) each, spread over ms
//	/sim/wheel                   the wheel as it stands: is the program listening, how many moves it has heard
//	/sim/wheel?fail=why          from now on the wheel cannot be listened to, for that reason; ?fail= undoes it
//
// A page: a tall picture seen through a window on the stand-in screen. The wheel - the stand-in's own or the hands' -
// turned with the cursor inside the window moves it, as a program moves its page: so far for a notch, smoothly or at
// once, a line at a time if it is that kind of program, and no further than the page goes.
//
//	/sim/page?png=path&x=&y=&w=&h=   put this picture behind a window at x,y, w wide and h high
//	/sim/page?per=&ease=&line=       how many pixels one notch is worth (100), how many ms the page takes to get there
//	                                 (0: at once), and how many pixels one line is, for a page that only stands on whole lines
//	/sim/page?deaf=ms                for that long from now the wheel does nothing to the page: it is not there yet
//	/sim/page?reach=&grow=ms         only so many rows of the picture can be reached - the page is that long - until
//	                                 ms from now, when the rest has "loaded"
//	/sim/page?film=x,y,w,h           a film plays on the page: that rectangle of the picture is different every time
//	                                 the camera looks; ?film= stops it
//	/sim/page?off=                   put the page at this many pixels down, there and then
//	/sim/page                        the page as it stands; /sim/page?clear=1 takes it away
//
// The measure on its own:
//
//	/sim/shift?a=path&b=path&x=      how far the band around x has gone from picture a to picture b, and the votes behind that
//	/sim/odo                         the odometer as it stands: going or not, for which step, how far, how sure
//
// The bar: a rectangle on the stand-in screen, with what it would show. The left button pressed through /sim/down on
// one of its buttons presses that button. A click of the hands that lands on it is logged with "bar": true.
//
//	/sim/bar                     the bar as it stands: up or not, where, what is on it, which buttons
//	/sim/bar?seen=1              from now on the camera "sees" the bar (as on a Windows that cannot hide it); ?seen=0
//	/sim/bar?fail=why            from now on the bar cannot be made, for that reason; ?fail= undoes it
//
// The overlay: its marks are painted into every picture the stand-in camera takes, as the real camera has the real
// overlay in its pictures - not at once, but as long after main asked for them as a real screen takes.
//
//	/sim/overlay                 the overlay as it stands: up or not, how much is drawn, every mark main has,
//	                             whether the shape main hands over covers the same pixels as the things it draws,
//	                             and how large a window main asks for
//	/sim/overlay?seen=0          from now on the camera does not have the overlay in its pictures; ?seen=1 it has
//	/sim/overlay?lag=ms          a change to the overlay takes this long to reach the picture (30)
//	/sim/overlay?fail=why        from now on the overlay cannot be made, for that reason; ?fail= undoes it
//	/sim/overlay?png=path        write the screen as another program would photograph it, overlay and all, to this file
//	/sim/overlay?at=x,y          one pixel, twice: as another program would photograph it ("other"), and as it stands
//	                             in the newest frame this program's own camera has handed on ("own")
//	/sim/overlay?items=1         every rectangle that is on the screen just now, as well
//	/sim/overlay?shift=n         from now on the overlay stands n pixels to the right of where main thinks it does
//	/sim/overlay?stuck=1         from now on the screen keeps the overlay it has, whatever main asks for next: a
//	                             machine on which the camera cannot be kept from it; ?stuck=0 undoes it
//
// The names: what "Windows" says stands at a point of the stand-in screen, when main asks.
//
//	/sim/names                   POST a list of {X,Y,W,H,Name,Keys,Role}: the named things of the screen, from now
//	                             on - the smallest of them that holds the point is the answer; GET says how many
//	                             times main has asked
//	/sim/names?slow=ms           every answer takes that long
//	/sim/names?fail=why          from now on the asking comes to nothing, for that reason; ?fail= undoes it
//	/sim/names?forget=1          main forgets every answer it has had, and every thing its pointer has rested on
//
// The labels: what comes up on the stand-in screen when the pointer rests on a thing, and where the hands have put it.
//
//	/sim/tips                    POST a list of {X,Y,W,H,Png,Delay,At,Linger,Dull}: with the pointer at rest on the
//	                             thing for Delay ms (500) the picture Png comes up by the pointer - or at At, x and
//	                             y, the line at the foot of a window - and stays Linger ms after the pointer has
//	                             left; the thing itself lights up under the pointer at once, unless it is Dull
//	/sim/tips?win=x,y,w,h        the window everything is in is not the whole screen; ?win= undoes it
//	                             asked with nothing: how many there are, which of them was up in the newest
//	                             picture of the screen - counted from 0; -1, none - and where
//	/sim/walk                    every place the hands have put the pointer with no button down, with the time of
//	                             each, and where the pointer is now; ?clear=1 forgets them
//
// The halo: its three pictures stand on the stand-in screen where main puts them. The eye sees them there; a camera -
// this program's own, or another program's - only where they are not left out of pictures. While main says the
// keyboard is the halo's, a key pressed through /sim/down that the halo takes goes to the program and to nobody else.
//
//	/sim/halo                    the halo as it stands: each picture - box, ring, keys: up or not, where, how big - whether it is
//	                             left out of pictures, whether the keyboard is its own, how often a picture was
//	                             drawn afresh and how often only moved, and what of the keyboard has reached the
//	                             window in front; ?clear=1 forgets that last
//	/sim/halo?hides=0            from now on this is a Windows that cannot leave the halo out of pictures; ?hides=1
//	/sim/halo?fail=why           from now on the halo cannot be put on the screen, for that reason; ?fail= undoes it
//	/sim/halo?png=path           write the screen as the eye has it, halo and all, to this file
//	/sim/halo?at=x,y             one pixel as the eye has it ("eye"), how solid the halo is there ("solid"), and
//	                             what each of its pictures has there - box, ring, keys ("each")
//
// The clipboard, and what the hands type as letters: LOAD takes a list off the one, and a list that is sent types by
// the other (kit.go). A letter the hands type is logged as {"char": "a"}.
//
//	/sim/clip                    POST: this is on the stand-in clipboard from now on; GET: what is on it
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"image"
	"image/draw"
	"image/png"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var sim struct {
	sync.Mutex
	w, h    int
	px      []byte
	x, y    int
	until   map[int]time.Time   // a key is down until then
	spot    [6]simSpot          // where each button of the mouse last went down and last came up, and when: what the hook of a real Windows hears
	settled map[int]time.Time   // the coming up of a button that has been taken note of: the moment it was to come up
	then    map[int][2]int      // where the pointer is to be the moment a button comes up: a hand that does not stop when it lets go
	earOff  bool                // a "Windows" whose hook says nothing of the buttons
	from    map[int]time.Time   // and, where the ears are slow to hear of it, only from then
	hit     map[int]bool        // it went down since the ears last looked
	again   map[int][]time.Time // and goes down again at these moments: the keyboard's own repeat
	title   string
	clip    string // what is on the clipboard
	log     []map[string]any
	logAt   []int64          // when each of those was done, in ms since the stand-in began
	claimed bool             // the program has taken the row
	taken   map[int]bool     // keys of the row that another program has
	app     []string         // what of F1..F12 reached the window in front
	moves   int              // moves of the cursor the hands have made since they last pressed a button
	walk    []map[string]any // every place the hands have put the pointer without a button down, and when
	tips    []simTip         // the labels that come up under a resting pointer
	tipPtr  [2]int           // where the pointer was when the camera last looked,
	tipRest time.Time        // and since when it has been there
	tipOn   int              // which label is up - or was, and has not gone yet; -1, none
	tipAt   [2]int           // where it came up,
	tipLast time.Time        // and when the pointer was last on its thing with it up
	tipCame time.Time        // when it came up
	glass   []simGlass       // pictures of the screen, on the screen
	win     [4]int           // the window everything is in, when a test says it is not the whole screen
	wheel   struct {         // the stand-in wheel
		on    bool   // the program is listening to it
		heard int    // moves of it that reached the program
		fail  string // a test says it cannot be listened to, and why
	}
	page struct { // the stand-in page
		on           bool
		px           []byte    // the picture, as the screen's is kept
		w, h         int       // and its size
		x, y, vw, vh int       // the window onto it
		off, to      float64   // how far down the picture the window stands, and where it is going
		per          float64   // pixels for one notch
		ease         float64   // ms to get most of the way there: 0 is at once
		line         float64   // a page that stands only on whole lines: this many pixels each
		carry        float64   // and what of the wheel has not made up a line yet
		deaf         time.Time // until then the wheel does nothing
		reach        int       // rows of the picture that can be reached,
		growAt       time.Time // until the rest can be
		got          int       // how much of the wheel has reached the page
		last         time.Time // when it was last moved along
		film         [4]int    // a rectangle of the picture - x, y, wide, high - that a film plays in: all zero for none
		reel         int       // how many times the camera has looked at it
	}
	bar struct { // the stand-in bar
		up             bool     // it is on the stand-in screen,
		x, y, w, h     int      // here,
		view           barView  // showing this,
		keys           []barKey // with these buttons
		seen, seenTold bool     // a test says the camera sees it; and whether main has been told
		fail, failTold string   // a test says it cannot be made, and why; and whether main has been told
		shows          int      // how many times it has been put up
	}
	over struct { // the stand-in overlay
		gen   int           // the generation of main's that was last asked for,
		told  string        // and what main was last told about it
		seen  bool          // the camera has it in its pictures
		lag   time.Duration // a change takes this long to reach the picture
		fail  string        // a test says it cannot be made, and why
		asked []simOverlay  // what has been asked for, in order: the last of them that is old enough is what the screen shows
		shape bool          // the shape main handed over last covers the same pixels as the things to draw, and none of them lies outside the window
		win   [2]int        // how wide and how high a window main last asked for
		draws int           // how many times it has been drawn afresh
		shift int           // a test says it stands this many pixels to the right of where main thinks it does
		stuck bool          // a test says the screen keeps the overlay it has, whatever is asked for
		solid bool          // the kind of window main last asked for
		kinds int           // how many times the window has been made anew as the other kind
	}
	blink struct { // a caret: a small bar that is there and gone by turns, as one blinks in a window that has the keyboard
		on       bool
		x, y, ms int
	}
	halo struct { // the stand-in halo
		pics         [3]haloSprite // its three pictures, as main last asked for them
		hide         bool          // main wants them left out of pictures of the screen,
		hides        bool          // and this is a Windows that can do that
		lies         bool          // or one that says it can, and leaves the halo in every picture all the same
		hold         bool          // the keyboard is the halo's
		fail         string        // a test says it cannot be put on the screen, and why
		draws, moves int           // how often a picture was drawn afresh, and how often one was only moved
		through      []string      // what of the keyboard has reached the window in front
	}
}

// A picture of a part of the screen, shown at half its size in another part of it - as a preview does, or a screen
// that is being shared. What is on the screen there is in the picture: the overlay's marks too.
type simGlass struct{ X, Y, W, H, DX, DY int }

// the overlay as it was asked for at one moment
type simOverlay struct {
	at    time.Time
	up    bool
	items []overlayItem
}

// a picture off the disk, as a frame the camera might have taken
func simFrame(path string) (*frame, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
	b := img.Bounds()
	n := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(n, n.Bounds(), img, b.Min, draw.Src)
	px := make([]byte, len(n.Pix))
	for i := 0; i < len(px); i += 4 { // RGBA -> BGRA, as GDI would hand it over
		px[i], px[i+1], px[i+2], px[i+3] = n.Pix[i+2], n.Pix[i+1], n.Pix[i], 0
	}
	return &frame{w: b.Dx(), h: b.Dy(), px: px, at: time.Now()}, nil
}

func simLoad(path string) error {
	f, err := simFrame(path)
	if err != nil {
		return err
	}
	sim.Lock()
	sim.w, sim.h, sim.px = f.w, f.h, f.px
	sim.Unlock()
	return nil
}

func platInit() {
	sim.until = map[int]time.Time{}
	sim.settled, sim.then = map[int]time.Time{}, map[int][2]int{}
	sim.from = map[int]time.Time{}
	sim.hit = map[int]bool{}
	sim.again = map[int][]time.Time{}
	sim.taken = map[int]bool{}
	sim.title = "Sim Window"
	sim.tipOn = -1
	sim.over.seen, sim.over.lag, sim.over.shape = true, 30*time.Millisecond, true
	sim.halo.hides = true
	sim.w, sim.h, sim.px = 640, 360, make([]byte, 640*360*4)
	if p := os.Getenv("HUELLA_SIM"); p != "" {
		if err := simLoad(p); err != nil {
			log.Fatalf("sim screen %s: %v", p, err)
		}
	}
}

func screenSize() (int, int) { sim.Lock(); defer sim.Unlock(); return sim.w, sim.h }
func screenDPI() int         { return 96 }
func cursorPos() (int, int) {
	sim.Lock()
	defer sim.Unlock()
	simSettleLocked(time.Now())
	return sim.x, sim.y
}

// A place and a moment: where a button of the mouse went down, or came up.
type simSpot struct {
	x, y int
	at   time.Time
}

var simButtons = map[int]string{vkLButton: "left", vkRButton: "right", vkMButton: "middle"}

// A button of the mouse that has come up since anybody last looked. The stand-in notes where the pointer was at that
// moment, as the hook of a real Windows hears it - and, where the press asked for it (then=x,y), has the pointer be
// somewhere else by now: the hand that does not stop when it lets go. Called with the stand-in locked, before anything
// reads where the pointer is or moves it.
func simSettleLocked(now time.Time) {
	for vk, button := range simButtons {
		u := sim.until[vk]
		if u.IsZero() || u.Equal(sim.settled[vk]) || now.Before(u) {
			continue
		}
		sim.settled[vk] = u
		if i, ok := spotIndex(button, false); ok {
			sim.spot[i] = simSpot{sim.x, sim.y, u}
		}
		if to, ok := sim.then[vk]; ok {
			sim.x, sim.y = to[0], to[1]
			delete(sim.then, vk)
		}
	}
}

// Where the stand-in's hook heard that button go down, or come up, and when: while a recording is on, a moment ago,
// and once. Told to be deaf (/sim/ear?off=1) it has nothing to say, and the place is where the pointer has got to.
func buttonSpot(button string, down bool) (int, int, time.Time, bool) {
	i, ok := spotIndex(button, down)
	if !ok {
		return 0, 0, time.Time{}, false
	}
	sim.Lock()
	defer sim.Unlock()
	simSettleLocked(time.Now())
	s := sim.spot[i]
	sim.spot[i] = simSpot{}
	if sim.earOff || !recOn.Load() || s.at.IsZero() || time.Since(s.at) > spotFresh {
		return 0, 0, time.Time{}, false
	}
	return s.x, s.y, s.at, true
}

// Everything that is pressed, turned or moved through the test hooks is counted: the count stands in for Windows' own
// word on when anything was last done at the mouse or the keyboard.
var simInputs atomic.Uint32

// the helper that asks Windows for names: the stand-in has none, and is asked through /sim/names
func nameServe() {}

func lastInput() uint32 { return simInputs.Load() }

// The stand-in for what the software calls its things: a list a test sets, of rectangles of the screen and the name
// each goes by. The thing at a point is the smallest of those that hold it.
type simName struct {
	X, Y, W, H int
	Name, Keys string
	Role       int
}

var simNames struct {
	sync.Mutex
	list []simName
	asks int           // how many times the program has asked
	slow time.Duration // each answer takes this long
	fail string        // and, when this is set, is no answer but this complaint
}

func nameAt(x, y int) (named, error) {
	simNames.Lock()
	simNames.asks++
	list, slow, fail := simNames.list, simNames.slow, simNames.fail
	simNames.Unlock()
	time.Sleep(slow)
	if fail != "" {
		return named{}, errors.New(fail)
	}
	var got named
	for _, n := range list {
		if x >= n.X && x < n.X+n.W && y >= n.Y && y < n.Y+n.H && (got.Rect[2] == 0 || n.W*n.H < got.Rect[2]*got.Rect[3]) {
			got = named{Name: n.Name, Keys: n.Keys, Rect: [4]int{n.X, n.Y, n.W, n.H}, Role: n.Role}
		}
	}
	return got, nil
}

// the same two answers GetAsyncKeyState gives: down now; went down since the last look
func keyPoll(vk int) (bool, bool) {
	sim.Lock()
	defer sim.Unlock()
	now := time.Now()
	simSettleLocked(now)
	for a := sim.again[vk]; len(a) > 0 && !now.Before(a[0]); a = sim.again[vk] {
		sim.again[vk] = a[1:]
		sim.hit[vk] = true
	}
	hit := sim.hit[vk]
	sim.hit[vk] = false
	return !now.Before(sim.from[vk]) && now.Before(sim.until[vk]), hit
}

// the title of the window under a point: the bar where it stands, the stand-in window everywhere else
func windowTitleAt(x, y int) string {
	sim.Lock()
	defer sim.Unlock()
	if _, on := barAt(x, y); on {
		return pageMark + " run"
	}
	return sim.title
}

// the title of the window that has the keyboard
func focusTitle() string {
	sim.Lock()
	defer sim.Unlock()
	return sim.title
}

// the key a mouse button reads as
func buttonVK(button string) int {
	switch button {
	case "right":
		return vkRButton
	case "middle":
		return vkMButton
	}
	return vkLButton
}

func captureInto(buf []byte, w, h int) bool {
	sim.Lock()
	defer sim.Unlock()
	if w != sim.w || h != sim.h || len(buf) != len(sim.px) {
		return false
	}
	copy(buf, sim.px)
	if pg := &sim.page; pg.on {
		pageAlong(time.Now())
		top := int(math.Round(pg.off))
		for r := 0; r < pg.vh && pg.y+r < h; r++ {
			src := top + r
			if src < 0 || src >= pg.h || pg.y+r < 0 {
				continue
			}
			n := min(pg.vw, pg.w, w-pg.x)
			if n > 0 {
				copy(buf[((pg.y+r)*w+pg.x)*4:((pg.y+r)*w+pg.x+n)*4], pg.px[src*pg.w*4:(src*pg.w+n)*4])
			}
			if f := pg.film; f[2] > 0 && src >= f[1] && src < f[1]+f[3] { // the film: never the same picture twice
				for x := max(0, f[0]); x < min(f[0]+f[2], n); x++ {
					v := byte((src*31 + x*17 + pg.reel*97 + (src*x)%13*pg.reel) % 251)
					i := ((pg.y+r)*w + pg.x + x) * 4
					buf[i], buf[i+1], buf[i+2] = v, byte(255-v), v/2
				}
			}
		}
		pg.reel++
	}
	tipPaint(buf, w, h, time.Now())
	blinkPaint(buf, w, h, time.Now())
	if sim.over.seen {
		overlayPaint(buf, w, h, time.Now())
	}
	haloPaint(buf, w, h, false)
	for _, g := range sim.glass { // last: it shows what is on the screen, whatever put it there
		for y := 0; y < g.H/2; y++ {
			for x := 0; x < g.W/2; x++ {
				sx, sy, dx, dy := g.X+2*x, g.Y+2*y, g.DX+x, g.DY+y
				if sx < 0 || sy < 0 || sx+1 >= w || sy+1 >= h || dx < 0 || dy < 0 || dx >= w || dy >= h {
					continue
				}
				a, b, d := (sy*w+sx)*4, ((sy+1)*w+sx)*4, (dy*w+dx)*4
				for c := 0; c < 3; c++ {
					buf[d+c] = byte((int(buf[a+c]) + int(buf[a+4+c]) + int(buf[b+c]) + int(buf[b+4+c])) / 4)
				}
			}
		}
	}
	return true
}

// What the screen shows of the overlay at this moment is painted into a picture of it: the last thing asked for that
// is old enough to have reached the screen. Called with the stand-in locked.
func overlayPaint(buf []byte, w, h int, now time.Time) {
	o := &sim.over
	for len(o.asked) > 1 && !now.Before(o.asked[1].at.Add(o.lag)) {
		o.asked = o.asked[1:]
	}
	if len(o.asked) == 0 || now.Before(o.asked[0].at.Add(o.lag)) || !o.asked[0].up {
		return
	}
	for _, it := range o.asked[0].items {
		for y := max(it.Y, 0); y < min(it.Y+it.H, h); y++ {
			for x := max(it.X+o.shift, 0); x < min(it.X+o.shift+it.W, w); x++ {
				i := (y*w + x) * 4
				if it.Pix != nil {
					j := ((y-it.Y)*it.W + x - o.shift - it.X) * 4
					buf[i], buf[i+1], buf[i+2] = it.Pix[j], it.Pix[j+1], it.Pix[j+2]
				} else {
					buf[i], buf[i+1], buf[i+2] = it.Col[2], it.Col[1], it.Col[0]
				}
			}
		}
	}
}

// A caret that blinks: there for so many thousandths of a second, and gone for as many. A screen with one on it is
// never the same for long - and where it blinks faster than the reader reads, there is always a newer picture than
// the one that has been read. Called with the stand-in locked.
func blinkPaint(buf []byte, w, h int, now time.Time) {
	b := &sim.blink
	if !b.on || (now.UnixMilli()/int64(max(b.ms, 1)))%2 != 0 {
		return
	}
	for y := max(b.y, 0); y < b.y+14 && y < h; y++ {
		for x := max(b.x, 0); x < b.x+2 && x < w; x++ {
			i := (y*w + x) * 4
			buf[i], buf[i+1], buf[i+2] = 0, 0, 0
		}
	}
}

// The halo is painted into a picture of the screen, where that picture would have it: the eye always has it; a
// camera - this program's own, or another program's - only where it is not left out of pictures. Each pixel goes on
// as solid as main made it. Called with the stand-in locked.
func haloPaint(buf []byte, w, h int, eye bool) {
	hl := &sim.halo
	if !eye && hl.hide && hl.hides && !hl.lies {
		return
	}
	for i := range hl.pics { // each over the one before it
		s := &hl.pics[i]
		if !s.Up || len(s.Pix) < s.W*s.H*4 {
			continue
		}
		for y := max(0, -s.Y); y < min(s.H, h-s.Y); y++ {
			for x := max(0, -s.X); x < min(s.W, w-s.X); x++ {
				j := (y*s.W + x) * 4
				a := int(s.Pix[j+3])
				if a == 0 {
					continue
				}
				i := ((s.Y+y)*w + s.X + x) * 4
				for c := 0; c < 3; c++ {
					buf[i+c] = byte(min(255, int(s.Pix[j+c])+int(buf[i+c])*(255-a)/255))
				}
			}
		}
	}
}

// One look at the halo, every round of the keeper: what main wants on the screen is put there, and main is told what
// this "Windows" can do.
func haloRound() {
	v := haloWanted()
	sim.Lock()
	hl := &sim.halo
	why := hl.fail
	for i := range v.Pics {
		was, now := &hl.pics[i], &v.Pics[i]
		if why != "" {
			now.Up = false
		}
		switch {
		case now.Up && (!was.Up || now.Gen != was.Gen):
			hl.draws++
		case now.Up && (now.X != was.X || now.Y != was.Y):
			hl.moves++
		}
		*was = *now
	}
	hl.hide, hl.hold = v.Hide, v.Hold
	hides, hold := hl.hides, hl.hold
	sim.Unlock()
	haloShown(hides, why, 0, hold)
}

// One look at the overlay, every round of the keeper: what main wants on the screen is asked for, and main is told.
// The stand-in also holds the shape main hands over against the things it is to draw: they must cover the same pixels.
func overlayRound() {
	v := overlayWanted()
	sim.Lock()
	o := &sim.over
	why := o.fail
	if v.Solid != o.solid {
		o.solid = v.Solid
		o.kinds++
	}
	if v.Gen == o.gen && why == o.told {
		sim.Unlock()
		return
	}
	up := v.Up && why == ""
	if !o.stuck || len(o.asked) == 0 || !o.asked[len(o.asked)-1].up {
		o.asked = append(o.asked, simOverlay{time.Now(), up, v.Items})
	}
	if up {
		o.draws++
		o.win = [2]int{v.W, v.H}
		for _, it := range v.Items {
			if it.X < 0 || it.Y < 0 || it.X+it.W > v.W || it.Y+it.H > v.H { // a thing to draw where the window does not reach
				o.shape = false
			}
		}
		a, b := make([]byte, v.W*v.H), make([]byte, v.W*v.H)
		fill := func(m []byte, x, y, w, h int) {
			for yy := max(y, 0); yy < min(y+h, v.H); yy++ {
				for xx := max(x, 0); xx < min(x+w, v.W); xx++ {
					m[yy*v.W+xx]++
				}
			}
		}
		for _, it := range v.Items {
			fill(a, it.X, it.Y, it.W, it.H)
		}
		for _, r := range v.Rects {
			fill(b, r[0], r[1], r[2], r[3])
		}
		for i := range a {
			if (a[i] != 0) != (b[i] == 1) { // every pixel of a thing drawn is in the shape once, and no other pixel is in it at all
				o.shape = false
			}
		}
	}
	o.gen, o.told = v.Gen, why
	sim.Unlock()
	overlayShown(v.Gen, why)
}

// how far down the page can go just now
func pageEnd(now time.Time) float64 {
	pg := &sim.page
	rows := pg.h
	if pg.reach > 0 && (pg.growAt.IsZero() || now.Before(pg.growAt)) {
		rows = min(pg.reach, pg.h)
	}
	return float64(max(0, rows-pg.vh))
}

// the page moves on toward where it is going
func pageAlong(now time.Time) {
	pg := &sim.page
	dt := float64(now.Sub(pg.last).Milliseconds())
	pg.last = now
	if pg.ease <= 0 || math.Abs(pg.to-pg.off) < 0.6 {
		pg.off = pg.to
		return
	}
	pg.off += (pg.to - pg.off) * (1 - math.Exp(-dt/(pg.ease/3)))
}

// The wheel turns with the cursor at x,y: by is what Windows would pass on, 120 to a notch, minus down the page.
func pageWheel(x, y, by int) {
	pg := &sim.page
	now := time.Now()
	if !pg.on || x < pg.x || y < pg.y || x >= pg.x+pg.vw || y >= pg.y+pg.vh || now.Before(pg.deaf) {
		return
	}
	pageAlong(now)
	pg.got += by
	d := -float64(by) / 120 * pg.per
	if pg.line > 0 { // a page that goes by lines: what does not make up a line is kept for the next move of the wheel
		pg.carry += d
		whole := math.Trunc(pg.carry / pg.line)
		pg.carry -= whole * pg.line
		d = whole * pg.line
	}
	pg.to = math.Max(0, math.Min(pg.to+d, pageEnd(now)))
}

// A click of the hands that lands on the bar is a fault - the bar is to be out of their way - and is logged as one.
// It does what a click there would do all the same: it presses the button it lands on. As on the real thing, the ears
// hear the hands' click: the button reads as having gone down.
func injectClick(x, y int, button string, count int) {
	if !pressOK() {
		return
	}
	vk := buttonVK(button)
	sim.Lock()
	sim.x, sim.y = x, y
	sim.until[vk], sim.hit[vk] = time.Now().Add(50*time.Millisecond), true
	e := map[string]any{"x": x, "y": y, "button": button, "count": count}
	name, on := barAt(x, y)
	if on {
		e["bar"] = true
	}
	simLogged(e)
	sim.Unlock()
	if name != "" && button == "left" {
		barPressed(name)
	}
}

func injectKey(vk int, down bool) {
	if down && !pressOK() {
		return
	}
	sim.Lock()
	if down {
		sim.until[vk] = time.Now().Add(time.Hour)
		sim.hit[vk] = true
	} else {
		sim.until[vk] = time.Time{}
	}
	simLogged(map[string]any{"vk": vk, "key": keyName(vk), "down": down})
	sim.Unlock()
}

// As on the real thing, a move of the hands counts as something done at the mouse.
func injectMove(x, y int) {
	simInputs.Add(1)
	sim.Lock()
	sim.x, sim.y = x, y
	sim.moves++
	sim.walk = append(sim.walk, map[string]any{"x": x, "y": y, "t": time.Since(simBegan).Milliseconds()})
	sim.Unlock()
}

var simBegan = time.Now()

// one more thing the hands did, and when: called with the stand-in locked
func simLogged(e map[string]any) {
	sim.log = append(sim.log, e)
	sim.logAt = append(sim.logAt, time.Since(simBegan).Milliseconds())
}

// the window in front: the stand-in has the one
func frontBox() [4]int { return windowBox(0, 0) }

func doubleClickTime() time.Duration { return 500 * time.Millisecond }

// what is on the stand-in clipboard
func clipText() string {
	sim.Lock()
	defer sim.Unlock()
	return sim.clip
}

// a letter, typed by the hands as itself: logged, and - as with any key of theirs - only while a run is on
func injectChar(r rune) {
	if !pressOK() {
		return
	}
	sim.Lock()
	simLogged(map[string]any{"char": string(r)})
	sim.Unlock()
}

// the window a point is in: the stand-in has the one, and it is the whole screen unless a test has said otherwise
func windowBox(x, y int) [4]int {
	sim.Lock()
	defer sim.Unlock()
	if sim.win[2] > 0 {
		return sim.win
	}
	return [4]int{0, 0, sim.w, sim.h}
}

// A label that comes up when the pointer rests on a thing: the stand-in's own tooltips.
type simTip struct {
	X, Y, W, H int    // the thing
	Png        string // the label, as a picture
	Delay      int    // how long the pointer has to rest on the thing before it comes up, in ms: 500 if not said
	At         []int  // where it comes up, if not by the pointer: the line at the foot of a window
	Linger     int    // how long it stays once the pointer has left, in ms
	Gone       int    // it goes again this long after it came up, pointer or no pointer, in ms: 0, it stays
	Dull       bool   // the thing does not light up under the pointer

	f *frame
}

// What a resting pointer brings up is painted into a picture of the screen: the thing under it lit, and - once it has
// rested long enough - its label by it, where it stays until the pointer has left. Called with the stand-in locked.
func tipPaint(buf []byte, w, h int, now time.Time) {
	if len(sim.tips) == 0 {
		return
	}
	if p := [2]int{sim.x, sim.y}; p != sim.tipPtr {
		sim.tipPtr, sim.tipRest = p, now
	}
	blit := func(t *simTip, x, y int) {
		for r := 0; r < t.f.h && y+r < h; r++ {
			if n := min(t.f.w, w-x); y+r >= 0 && n > 0 {
				copy(buf[((y+r)*w+x)*4:((y+r)*w+x+n)*4], t.f.px[r*t.f.w*4:(r*t.f.w+n)*4])
			}
		}
	}
	on := -1
	for i := range sim.tips {
		if t := &sim.tips[i]; sim.x >= t.X && sim.x < t.X+t.W && sim.y >= t.Y && sim.y < t.Y+t.H {
			on = i
			break
		}
	}
	if on >= 0 {
		t := &sim.tips[on]
		if !t.Dull { // lit: what was white round it is pale blue
			for y := max(t.Y-3, 0); y < min(t.Y+t.H+3, h); y++ {
				for x := max(t.X-3, 0); x < min(t.X+t.W+3, w); x++ {
					if i := (y*w + x) * 4; buf[i] >= 240 && buf[i+1] >= 240 && buf[i+2] >= 240 {
						buf[i], buf[i+1], buf[i+2] = 0xFF, 0xEC, 0xD6
					}
				}
			}
		}
		delay := 500
		if t.Delay > 0 {
			delay = t.Delay
		}
		if now.Sub(sim.tipRest) >= time.Duration(delay)*time.Millisecond {
			if sim.tipOn != on {
				x, y := sim.x+14, sim.y+20
				if len(t.At) == 2 {
					x, y = t.At[0], t.At[1]
				}
				sim.tipOn, sim.tipAt, sim.tipCame = on, [2]int{max(0, min(x, w-t.f.w)), max(0, min(y, h-t.f.h))}, now
			}
			sim.tipLast = now
		}
	}
	if sim.tipOn >= 0 && sim.tipOn < len(sim.tips) {
		t := &sim.tips[sim.tipOn]
		if sim.tipOn != on && now.Sub(sim.tipLast) >= time.Duration(t.Linger)*time.Millisecond {
			sim.tipOn = -1 // the pointer has left its thing, and it has stayed as long as it stays
			return
		}
		if t.Gone > 0 && now.Sub(sim.tipCame) >= time.Duration(t.Gone)*time.Millisecond {
			return // it came, and went
		}
		blit(t, sim.tipAt[0], sim.tipAt[1])
	}
}

// as on the real thing, the ears hear the hands: a button the hands hold reads as down
func injectButton(button string, down bool, x, y int) {
	if down && !pressOK() {
		return
	}
	vk := buttonVK(button)
	sim.Lock()
	sim.x, sim.y = x, y
	if down {
		sim.until[vk] = time.Now().Add(time.Hour)
		sim.hit[vk] = true
		sim.moves = 0
	} else {
		sim.until[vk] = time.Time{}
	}
	e := map[string]any{"x": sim.x, "y": sim.y, "button": button, "press": down, "moves": sim.moves}
	if _, on := barAt(x, y); on {
		e["bar"] = true
	}
	simLogged(e)
	sim.Unlock()
}

// One move of the hands on the wheel, where the cursor stands. Logged; the stand-in screen does not move for it.
func injectWheel(by int, sideways bool) {
	if !pressOK() {
		return
	}
	sim.Lock()
	e := map[string]any{"wheel": true, "x": sim.x, "y": sim.y, "dy": by, "dx": 0}
	if sideways {
		e["dy"], e["dx"] = 0, by
	} else {
		pageWheel(sim.x, sim.y, by)
	}
	if _, on := barAt(sim.x, sim.y); on {
		e["bar"] = true
	}
	simLogged(e)
	sim.Unlock()
}

// The stand-in for the wheel's ear: it listens while main wants it to - unless a test says it cannot, which is found out
// the way it is on the real thing: when a recording begins and the hook is to go on.
func wheelEar() {
	have, tried := false, false
	for {
		time.Sleep(5 * time.Millisecond)
		want := wheelWanted()
		sim.Lock()
		fail := sim.wheel.fail
		sim.Unlock()
		switch {
		case want && !have && !tried && fail != "":
			tried = true
			wheelHeard(false, fail)
		case want && !have && !tried:
			have, tried = true, true
			sim.Lock()
			sim.wheel.on = true
			sim.Unlock()
			wheelHeard(true, "")
		case !want && (have || tried):
			have, tried = false, false
			sim.Lock()
			sim.wheel.on = false
			sim.Unlock()
			wheelHeard(false, "")
		}
	}
}

// The stand-in for the keeper: hot keys and the bar. The row is the program's while main wants it, less whatever
// "another program" has. The bar is a rectangle on the stand-in screen that cannot have the keyboard.
func keeper() {
	have := false
	for {
		time.Sleep(5 * time.Millisecond)
		if want := rowWanted(); want != have {
			var missed []string
			sim.Lock()
			sim.claimed = want
			if want {
				for vk := vkRowLo; vk <= vkRowHi; vk++ {
					if sim.taken[vk] {
						missed = append(missed, rowName(0, vk))
					}
				}
			}
			sim.Unlock()
			have = want
			rowClaimed(want, missed)
		}
		barRound()
		overlayRound()
		haloRound()
	}
}

const barGap = 12 // the stand-in bar keeps this far from the edge of the stand-in screen

// One look at the bar, every round of the keeper: the same rules as the real one. The stand-in bar is a rectangle on
// the stand-in screen with what it would show; a test reads it, and presses the stand-in mouse on its buttons.
func barRound() {
	v := barWanted()
	sw, sh := screenSize()
	one := func(n int) int { return n }
	sim.Lock()
	b := &sim.bar
	if v.On && b.fail != "" { // a test says: on this machine the bar cannot be made
		why, told := b.fail, b.failTold == b.fail
		b.up, b.failTold = false, b.fail
		sim.Unlock()
		if !told {
			barShown([4]int{}, nil, false, why)
		}
		return
	}
	if !v.On {
		was, seen := b.up, b.seen
		b.up = false
		sim.Unlock()
		if was {
			barShown([4]int{}, nil, seen, "")
		}
		return
	}
	w, h := barSize(sw, one)
	x, y := barPlace(v, [4]int{0, 0, sw, sh}, w, h, barGap)
	if b.up && v == b.view && x == b.x && y == b.y && w == b.w && b.seen == b.seenTold {
		sim.Unlock()
		return
	}
	if !b.up {
		b.shows++
	}
	b.up, b.view, b.keys, b.x, b.y, b.w, b.h, b.seenTold = true, v, barKeys(v, w, h, one), x, y, w, h, b.seen
	keys, seen := map[string][4]int{}, b.seen
	for _, k := range b.keys {
		keys[k.Name] = [4]int{x + k.X, y + k.Y, k.W, k.H}
	}
	sim.Unlock()
	barShown([4]int{x, y, w, h}, keys, seen, "")
}

// The button of the bar that stands at a point of the stand-in screen ("" for none), and whether the point is on the
// bar at all. Called with the stand-in locked.
func barAt(x, y int) (string, bool) {
	b := &sim.bar
	if !b.up || x < b.x || x >= b.x+b.w || y < b.y || y >= b.y+b.h {
		return "", false
	}
	for _, k := range b.keys {
		if x >= b.x+k.X && x < b.x+k.X+k.W && y >= b.y+k.Y && y < b.y+k.Y+k.H {
			return k.Name, true
		}
	}
	return "", true
}

func openBrowser(url string) {}

func platRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/sim/screen", func(w http.ResponseWriter, r *http.Request) {
		if err := simLoad(r.URL.Query().Get("png")); err != nil {
			http.Error(w, err.Error(), 400)
		}
	})
	mux.HandleFunc("/sim/down", func(w http.ResponseWriter, r *http.Request) {
		simInputs.Add(1)
		q := r.URL.Query()
		vk, _ := strconv.Atoi(q.Get("vk"))
		ms, _ := strconv.Atoi(q.Get("ms"))
		n, _ := strconv.Atoi(q.Get("n"))
		late, _ := strconv.Atoi(q.Get("late"))
		if ms <= 0 {
			ms = 80
		}
		hold := time.Duration(ms) * time.Millisecond
		if png := q.Get("swap"); png != "" { // the screen changes, the camera takes the new one, and at once the press comes
			if err := simLoad(png); err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			for end := time.Now().Add(2 * time.Second); time.Now().Before(end); time.Sleep(time.Millisecond) {
				mu.Lock()
				f := latest
				mu.Unlock()
				sim.Lock()
				taken := f != nil && bytes.Equal(f.px, sim.px)
				sim.Unlock()
				if taken {
					break
				}
			}
		}
		sim.Lock()
		simSettleLocked(time.Now())
		if q.Get("x") != "" {
			sim.x, _ = strconv.Atoi(q.Get("x"))
			sim.y, _ = strconv.Atoi(q.Get("y"))
		}
		now := time.Now()
		if button, is := simButtons[vk]; is { // a button of the mouse: the hook hears it go down, there and then
			if i, ok := spotIndex(button, true); ok {
				sim.spot[i] = simSpot{sim.x, sim.y, now}
			}
			delete(sim.then, vk)
			if to := strings.Split(q.Get("then"), ","); len(to) == 2 {
				tx, _ := strconv.Atoi(to[0])
				ty, _ := strconv.Atoi(to[1])
				sim.then[vk] = [2]int{tx, ty}
			}
		}
		onBar := "" // the left button pressed on a button of the bar presses that button
		if vk == vkLButton {
			onBar, _ = barAt(sim.x, sim.y)
		}
		swallow := inRow(vk) && sim.claimed && !sim.taken[vk]
		name, chord := "", false // the modifier keys that are down just now; and whether Ctrl, Alt or Win is among them
		for _, p := range mods {
			if now.Before(sim.until[p.l]) || now.Before(sim.until[p.r]) {
				name += strings.ToUpper(p.name) + "+"
				chord = chord || p.name != "shift"
			}
		}
		if vk >= vkRowLo && vk <= 0x7B && !swallow { // F1..F12 that the program has not taken: the window in front gets it
			sim.app = append(sim.app, name+keyName(vk))
		}
		// A key of the halo's, while the keyboard is the halo's: "Windows" hands it to the program and to nobody else -
		// alone or under Shift. Every other key of the keyboard goes to the window in front.
		kept := !swallow && vk >= 0x08 && vk <= 0xFF && sim.halo.hold && haloTakes[vk] && !chord
		if vk >= 0x08 && !swallow && !kept && modOf(vk) == "" {
			sim.halo.through = append(sim.halo.through, name+keyName(vk))
		}
		switch from := now.Add(time.Duration(late) * time.Millisecond); {
		case late <= 0:
			sim.from[vk], sim.until[vk], sim.hit[vk], sim.again[vk] = time.Time{}, now.Add(hold), true, nil // the ears hear it either way, as on the real thing
		case late < ms: // "Windows" knows of the press at once, and its table of keys - which is all the ears have - a little later
			sim.from[vk], sim.until[vk], sim.hit[vk], sim.again[vk] = from, now.Add(hold), false, []time.Time{from}
		default: // a press the ears never hear of at all
		}
		for i := 1; i < n; i++ {
			sim.again[vk] = append(sim.again[vk], now.Add(hold*time.Duration(i)/time.Duration(n)))
		}
		sim.Unlock()
		if swallow {
			rowPressed(vk)
		}
		if kept {
			shift := strings.Contains(name, "SHIFT+")
			haloOwnKey(vk, shift)
			if q.Get("echo") != "" { // a "Windows" that hands a held key over every time the keyboard repeats it
				go func() {
					for i := 1; i < n; i++ {
						time.Sleep(hold / time.Duration(n))
						haloOwnKey(vk, shift)
					}
				}()
			}
		}
		if onBar != "" {
			barPressed(onBar)
		}
	})
	mux.HandleFunc("/sim/clip", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			b, _ := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
			sim.Lock()
			sim.clip = string(b)
			sim.Unlock()
		}
		sim.Lock()
		defer sim.Unlock()
		json.NewEncoder(w).Encode(map[string]any{"text": sim.clip})
	})
	mux.HandleFunc("/sim/move", func(w http.ResponseWriter, r *http.Request) {
		simInputs.Add(1)
		q := r.URL.Query()
		sim.Lock()
		simSettleLocked(time.Now())
		sim.x, _ = strconv.Atoi(q.Get("x"))
		sim.y, _ = strconv.Atoi(q.Get("y"))
		sim.Unlock()
	})
	mux.HandleFunc("/sim/ear", func(w http.ResponseWriter, r *http.Request) { // off=1: a "Windows" whose hook says nothing of the buttons; off=0: one whose hook does
		sim.Lock()
		sim.earOff = r.URL.Query().Get("off") == "1"
		sim.Unlock()
	})
	mux.HandleFunc("/sim/wheel", func(w http.ResponseWriter, r *http.Request) {
		simInputs.Add(1)
		q := r.URL.Query()
		num := func(k string) int { v, _ := strconv.Atoi(q.Get(k)); return v }
		sim.Lock()
		if q.Has("fail") {
			sim.wheel.fail = q.Get("fail")
		}
		if q.Has("x") {
			sim.x, sim.y = num("x"), num("y")
		}
		x, y := sim.x, sim.y
		sim.Unlock()
		dy, dx, n, ms := num("dy"), num("dx"), max(num("n"), 1), num("ms")
		if dy != 0 || dx != 0 {
			for i := 0; i < n; i++ { // each move reaches the program only while it is listening, as with the hook
				sim.Lock()
				on := sim.wheel.on
				if on {
					sim.wheel.heard++
				}
				sim.Unlock()
				if on { // the hook hears the wheel before the program under the cursor does
					wheelTurned(x, y, dy, dx, time.Now())
				}
				if dy != 0 {
					sim.Lock()
					pageWheel(x, y, dy)
					sim.Unlock()
				}
				if i < n-1 {
					time.Sleep(time.Duration(ms/n) * time.Millisecond)
				}
			}
		}
		sim.Lock()
		b, _ := json.Marshal(map[string]any{"on": sim.wheel.on, "heard": sim.wheel.heard, "fail": sim.wheel.fail})
		sim.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.Write(b)
	})
	mux.HandleFunc("/sim/page", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		num := func(k string) int { v, _ := strconv.Atoi(q.Get(k)); return v }
		var pic *frame
		if q.Get("png") != "" {
			f, err := simFrame(q.Get("png"))
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			pic = f
		}
		sim.Lock()
		pg := &sim.page
		now := time.Now()
		if q.Has("clear") {
			pg.on, pg.px = false, nil
		}
		if pic != nil {
			pg.on, pg.px, pg.w, pg.h = true, pic.px, pic.w, pic.h
			pg.off, pg.to, pg.carry, pg.got, pg.last = 0, 0, 0, 0, now
			pg.per, pg.ease, pg.line, pg.reach, pg.deaf, pg.growAt, pg.film = 100, 0, 0, 0, time.Time{}, time.Time{}, [4]int{}
		}
		if q.Has("w") {
			pg.x, pg.y, pg.vw, pg.vh = num("x"), num("y"), num("w"), num("h")
		}
		if q.Has("per") {
			pg.per, _ = strconv.ParseFloat(q.Get("per"), 64)
		}
		if q.Has("ease") {
			pg.ease = float64(num("ease"))
		}
		if q.Has("line") {
			pg.line, pg.carry = float64(num("line")), 0
		}
		if q.Has("deaf") {
			pg.deaf = now.Add(time.Duration(num("deaf")) * time.Millisecond)
		}
		if q.Has("reach") {
			pg.reach, pg.growAt = num("reach"), time.Time{}
		}
		if q.Has("grow") {
			pg.growAt = now.Add(time.Duration(num("grow")) * time.Millisecond)
		}
		if q.Has("film") {
			pg.film = [4]int{}
			for i, v := range strings.Split(q.Get("film"), ",") {
				if i < 4 {
					pg.film[i], _ = strconv.Atoi(v)
				}
			}
		}
		if q.Has("off") {
			pg.off = math.Max(0, math.Min(float64(num("off")), pageEnd(now)))
			pg.to, pg.carry, pg.got = pg.off, 0, 0
		}
		if pg.on {
			pageAlong(now)
		}
		b, _ := json.Marshal(map[string]any{"on": pg.on, "off": int(math.Round(pg.off)), "to": int(math.Round(pg.to)), "per": pg.per, "got": pg.got, "end": int(pageEnd(now))})
		sim.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.Write(b)
	})
	// the odometer as it stands
	mux.HandleFunc("/sim/odo", func(w http.ResponseWriter, r *http.Request) {
		odo.Lock()
		b, _ := json.Marshal(map[string]any{"on": odo.on, "owner": odo.owner, "moved": odo.moved, "lost": odo.lost, "blank": odo.blank, "any": odo.any, "looks": odo.looks, "seen": odo.seen, "rested": odo.rested})
		odo.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.Write(b)
	})
	// the measure on its own: how far the band around x has gone from picture a to picture b
	mux.HandleFunc("/sim/shift", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		x, _ := strconv.Atoi(q.Get("x"))
		a, err := simFrame(q.Get("a"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		b, err := simFrame(q.Get("b"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		t0 := time.Now()
		sa, sb := bandOf(a, x), bandOf(b, x)
		var why [6]int
		by, how, _ := bandMove(sa, sb, &why)
		out, _ := json.Marshal(map[string]any{"by": by, "how": [...]string{"blank", "same", "moved", "lost"}[how], "busy": [2]int{sa.busy, sb.busy}, "ms": time.Since(t0).Milliseconds(), "why": why})
		w.Header().Set("Content-Type", "application/json")
		w.Write(out)
	})
	mux.HandleFunc("/sim/bar", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		sim.Lock()
		b := &sim.bar
		if q.Has("seen") {
			b.seen = q.Get("seen") == "1"
		}
		if q.Has("fail") {
			b.fail, b.failTold = q.Get("fail"), ""
		}
		names := []string{}
		for _, k := range b.keys {
			names = append(names, k.Name)
		}
		out, _ := json.Marshal(map[string]any{"up": b.up, "rect": [4]int{b.x, b.y, b.w, b.h}, "side": b.view.Side, "tone": b.view.Tone, "tag": b.view.Tag,
			"line": b.view.Line, "hint": b.view.Hint, "keys": names, "seen": b.seen, "shows": b.shows, "placed": b.view.Placed, "spot": b.view.Spot})
		sim.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.Write(out)
	})
	mux.HandleFunc("/sim/overlay", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		sim.Lock()
		o := &sim.over
		if q.Has("seen") {
			o.seen = q.Get("seen") == "1"
		}
		if q.Has("lag") {
			ms, _ := strconv.Atoi(q.Get("lag"))
			o.lag = time.Duration(ms) * time.Millisecond
		}
		if q.Has("fail") {
			o.fail = q.Get("fail")
		}
		if q.Has("shift") {
			o.shift, _ = strconv.Atoi(q.Get("shift"))
		}
		if q.Has("stuck") {
			o.stuck = q.Get("stuck") == "1"
		}
		now := time.Now()
		ax, ay, other := -1, -1, []int{}
		if xy := strings.Split(q.Get("at"), ","); len(xy) == 2 {
			ax, _ = strconv.Atoi(xy[0])
			ay, _ = strconv.Atoi(xy[1])
			if ax >= 0 && ay >= 0 && ax < sim.w && ay < sim.h {
				buf := make([]byte, len(sim.px))
				copy(buf, sim.px)
				overlayPaint(buf, sim.w, sim.h, now)
				haloPaint(buf, sim.w, sim.h, false)
				i := (ay*sim.w + ax) * 4
				other = []int{int(buf[i+2]), int(buf[i+1]), int(buf[i])}
			}
		}
		var shot *image.NRGBA
		if q.Get("png") != "" { // the screen as another program would photograph it: the overlay is in that picture whatever this program's own camera sees
			buf := make([]byte, len(sim.px))
			copy(buf, sim.px)
			tipPaint(buf, sim.w, sim.h, now)
			overlayPaint(buf, sim.w, sim.h, now)
			haloPaint(buf, sim.w, sim.h, false)
			shot = image.NewNRGBA(image.Rect(0, 0, sim.w, sim.h))
			for i := 0; i < len(buf); i += 4 {
				shot.Pix[i], shot.Pix[i+1], shot.Pix[i+2], shot.Pix[i+3] = buf[i+2], buf[i+1], buf[i], 255
			}
		}
		for len(o.asked) > 1 && !now.Before(o.asked[1].at.Add(o.lag)) {
			o.asked = o.asked[1:]
		}
		up, drawn := false, 0
		rects := [][4]int{}
		if len(o.asked) > 0 && !now.Before(o.asked[0].at.Add(o.lag)) && o.asked[0].up {
			up, drawn = true, len(o.asked[0].items)
			if q.Has("items") {
				for _, it := range o.asked[0].items {
					rects = append(rects, [4]int{it.X, it.Y, it.W, it.H})
				}
			}
		}
		out := map[string]any{"up": up, "items": drawn, "seen": o.seen, "lag": o.lag.Milliseconds(), "shape": o.shape, "win": o.win, "draws": o.draws, "fail": o.fail, "shift": o.shift, "solid": o.solid, "kinds": o.kinds}
		if q.Has("items") {
			out["rects"] = rects
		}
		if len(other) == 3 {
			out["other"] = other
		}
		sim.Unlock()
		if shot != nil {
			f, err := os.Create(q.Get("png"))
			if err == nil {
				err = png.Encode(f, shot)
				f.Close()
			}
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
		}
		mu.Lock()
		marks := overlay.marks
		if marks == nil {
			marks = []overlayMark{}
		}
		going := 0
		for _, p := range overlay.cover {
			if p.going {
				going++
			}
		}
		out["marks"], out["gen"], out["patches"], out["going"], out["frames"] = marks, overlay.gen, len(overlay.cover), going, frameSeq
		out["legend"], out["peek"], out["held"] = overlay.legend, overlay.peek, overlay.held
		if f := latest; len(other) == 3 && f != nil && ax < f.w && ay < f.h {
			i := (ay*f.w + ax) * 4
			out["own"] = []int{int(f.px[i+2]), int(f.px[i+1]), int(f.px[i])}
		}
		b, _ := json.Marshal(out)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.Write(b)
	})
	mux.HandleFunc("/sim/halo", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		sim.Lock()
		hl := &sim.halo
		if q.Has("hides") {
			hl.hides = q.Get("hides") == "1"
		}
		if q.Has("lies") { // it says it leaves the halo out of pictures, and does not
			hl.lies = q.Get("lies") == "1"
		}
		if q.Has("fail") {
			hl.fail = q.Get("fail")
		}
		eye := func() []byte { // the screen as the eye has it: the overlay on it, and the halo over that
			buf := make([]byte, len(sim.px))
			copy(buf, sim.px)
			overlayPaint(buf, sim.w, sim.h, time.Now())
			haloPaint(buf, sim.w, sim.h, true)
			return buf
		}
		one := func(s *haloSprite) map[string]any {
			return map[string]any{"up": s.Up, "gen": s.Gen, "rect": [4]int{s.X, s.Y, s.W, s.H}}
		}
		thru := hl.through
		if thru == nil {
			thru = []string{}
		}
		out := map[string]any{"ring": one(&hl.pics[haloRing]), "plate": one(&hl.pics[haloKeys]), "box": one(&hl.pics[haloBox]), "hide": hl.hide, "hides": hl.hides, "lies": hl.lies, "hold": hl.hold, "fail": hl.fail,
			"draws": hl.draws, "moves": hl.moves, "through": thru, "ptr": [2]int{sim.x, sim.y}}
		if xy := strings.Split(q.Get("at"), ","); len(xy) == 2 {
			ax, _ := strconv.Atoi(xy[0])
			ay, _ := strconv.Atoi(xy[1])
			if ax >= 0 && ay >= 0 && ax < sim.w && ay < sim.h {
				buf := eye()
				i := (ay*sim.w + ax) * 4
				out["eye"] = []int{int(buf[i+2]), int(buf[i+1]), int(buf[i])}
				solid, each := 0, [3][]int{} // how solid the halo is at that point; and what each of its pictures has there: red, green, blue, and how solid
				for i := range hl.pics {
					s := &hl.pics[i]
					if x, y := ax-s.X, ay-s.Y; s.Up && x >= 0 && y >= 0 && x < s.W && y < s.H && len(s.Pix) >= s.W*s.H*4 {
						j := (y*s.W + x) * 4
						solid = max(solid, int(s.Pix[j+3]))
						each[i] = []int{int(s.Pix[j+2]), int(s.Pix[j+1]), int(s.Pix[j]), int(s.Pix[j+3])}
					}
				}
				out["solid"], out["each"] = solid, each
			}
		}
		var shot *image.NRGBA
		if q.Get("png") != "" {
			buf := eye()
			shot = image.NewNRGBA(image.Rect(0, 0, sim.w, sim.h))
			for i := 0; i < len(buf); i += 4 {
				shot.Pix[i], shot.Pix[i+1], shot.Pix[i+2], shot.Pix[i+3] = buf[i+2], buf[i+1], buf[i], 255
			}
		}
		if q.Has("clear") {
			hl.through = nil
		}
		sim.Unlock()
		if shot != nil {
			f, err := os.Create(q.Get("png"))
			if err == nil {
				err = png.Encode(f, shot)
				f.Close()
			}
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(out)
	})
	mux.HandleFunc("/sim/names", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		simNames.Lock()
		defer simNames.Unlock()
		if r.Method == http.MethodPost {
			var list []simName
			if json.NewDecoder(r.Body).Decode(&list) != nil {
				http.Error(w, "bad json", http.StatusBadRequest)
				return
			}
			simNames.list = list
		}
		if q.Has("slow") {
			ms, _ := strconv.Atoi(q.Get("slow"))
			simNames.slow = time.Duration(ms) * time.Millisecond
		}
		if q.Has("fail") {
			simNames.fail = q.Get("fail")
		}
		if q.Has("forget") {
			mu.Lock()
			names.known = map[nameKey]nameVal{}
			hover.felt, hover.duds, hover.shown, hover.spots, hover.watch, hover.selfs, hover.slow = nil, nil, nil, nil, nil, nil, 0
			hover.picDuds, hover.picGood = 0, 0
			mu.Unlock()
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"asks": simNames.asks, "names": len(simNames.list)})
	})
	mux.HandleFunc("/sim/taken", func(w http.ResponseWriter, r *http.Request) {
		vk, _ := strconv.Atoi(r.URL.Query().Get("vk"))
		sim.Lock()
		sim.taken[vk] = r.URL.Query().Get("on") == "1"
		sim.Unlock()
	})
	mux.HandleFunc("/sim/app", func(w http.ResponseWriter, r *http.Request) {
		sim.Lock()
		a := sim.app
		if a == nil {
			a = []string{}
		}
		b, _ := json.Marshal(a)
		if r.URL.Query().Get("clear") != "" {
			sim.app = nil
		}
		sim.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.Write(b)
	})
	mux.HandleFunc("/sim/title", func(w http.ResponseWriter, r *http.Request) {
		sim.Lock()
		sim.title = r.URL.Query().Get("t")
		sim.Unlock()
	})
	mux.HandleFunc("/sim/tips", func(w http.ResponseWriter, r *http.Request) {
		var list []simTip
		if r.Method == http.MethodPost {
			if json.NewDecoder(r.Body).Decode(&list) != nil {
				http.Error(w, "bad json", http.StatusBadRequest)
				return
			}
			for i := range list {
				f, err := simFrame(list[i].Png)
				if err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
				list[i].f = f
			}
		}
		q := r.URL.Query()
		sim.Lock()
		if r.Method == http.MethodPost {
			sim.tips, sim.tipOn = list, -1
		}
		if q.Has("win") { // the window everything is in: x,y,w,h - or nothing, for the whole screen
			sim.win = [4]int{}
			for i, v := range strings.Split(q.Get("win"), ",") {
				if i < 4 {
					sim.win[i], _ = strconv.Atoi(v)
				}
			}
		}
		n, up, at := len(sim.tips), sim.tipOn, sim.tipAt
		if n == 0 {
			up = -1
		}
		sim.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"tips": n, "up": up, "at": at})
	})
	mux.HandleFunc("/sim/blink", func(w http.ResponseWriter, r *http.Request) { // a caret that blinks: at=x,y and ms=, how long it is there and how long gone - or nothing, for none
		q := r.URL.Query()
		sim.Lock()
		sim.blink.on = false
		if xy := strings.Split(q.Get("at"), ","); len(xy) == 2 {
			sim.blink.x, _ = strconv.Atoi(xy[0])
			sim.blink.y, _ = strconv.Atoi(xy[1])
			sim.blink.ms, _ = strconv.Atoi(q.Get("ms"))
			sim.blink.on = sim.blink.ms > 0
		}
		on := sim.blink.on
		sim.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"on": on})
	})
	mux.HandleFunc("/sim/glass", func(w http.ResponseWriter, r *http.Request) { // a picture of one part of the screen in another: from=x,y,w,h and to=x,y - or nothing, for none
		q := r.URL.Query()
		var g []simGlass
		if a, b := strings.Split(q.Get("from"), ","), strings.Split(q.Get("to"), ","); len(a) == 4 && len(b) == 2 {
			var n [6]int
			for i, v := range append(a, b...) {
				n[i], _ = strconv.Atoi(v)
			}
			g = []simGlass{{n[0], n[1], n[2], n[3], n[4], n[5]}}
		}
		sim.Lock()
		sim.glass = g
		sim.Unlock()
		w.Write([]byte("{}"))
	})
	mux.HandleFunc("/sim/zones", func(w http.ResponseWriter, r *http.Request) { // the newest reading as the walker has it: each zone, and what it looks like
		mu.Lock()
		out := make([]map[string]any, 0, len(overlay.zones))
		for i, z := range overlay.zones {
			m := map[string]any{"b": z.B, "p": z.P, "t": z.T, "n": z.N, "s": z.S}
			if i < len(overlay.zkeys) {
				m["kind"] = overlay.zkeys[i].kind
				m["name"] = names.known[overlay.zkeys[i]].name
			}
			if i < len(overlay.zlooks) && overlay.zlooks[i].ok {
				m["hist"], m["grid"] = overlay.zlooks[i].hist, overlay.zlooks[i].grid[:]
			}
			if i < len(overlay.zpics) {
				m["pic"] = overlay.zpics[i]
			}
			out = append(out, m)
		}
		res := map[string]any{"frame": overlay.read, "w": overlay.w, "h": overlay.h, "dpi": overlay.dpi, "zones": out}
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(res)
	})
	mux.HandleFunc("/sim/hover", func(w http.ResponseWriter, r *http.Request) { // what the walker keeps in mind
		mu.Lock()
		now := time.Now()
		spots := make([]map[string]any, 0, len(hover.spots))
		for i := range hover.spots {
			s := &hover.spots[i]
			spots = append(spots, map[string]any{"x": s.x, "y": s.y, "w": s.w, "h": s.h, "hard": s.hard, "pic": s.pic, "name": s.name, "shut": s.shut(now)})
		}
		out := map[string]any{"spots": spots, "watch": len(hover.watch), "selfs": hover.selfs, "picDuds": hover.picDuds, "picGood": hover.picGood, "pics": hover.pics,
			"pressed": !hover.pressed.IsZero(), "sincePress": int(now.Sub(hover.pressed).Milliseconds()), "felt": len(hover.felt), "duds": len(hover.duds)}
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(out)
	})
	mux.HandleFunc("/sim/try", func(w http.ResponseWriter, r *http.Request) { // the hands, told to press, type and turn by nobody the program knows: with no run on they are to refuse, each time
		injectClick(300, 300, "left", 1)
		injectButton("left", true, 300, 300)
		injectKey(65, true)
		injectWheel(-120, false)
		w.Write([]byte("{}"))
	})
	mux.HandleFunc("/sim/walk", func(w http.ResponseWriter, r *http.Request) {
		sim.Lock()
		out := map[string]any{"walk": sim.walk, "ptr": []int{sim.x, sim.y}, "now": time.Since(simBegan).Milliseconds()}
		if sim.walk == nil {
			out["walk"] = []int{}
		}
		b, _ := json.Marshal(out)
		if r.URL.Query().Get("clear") != "" {
			sim.walk = nil
		}
		sim.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.Write(b)
	})
	mux.HandleFunc("/sim/log", func(w http.ResponseWriter, r *http.Request) {
		sim.Lock()
		out := sim.log
		if r.URL.Query().Get("t") != "" { // each with when it was done, on the clock /sim/walk goes by
			out = make([]map[string]any, len(sim.log))
			for i, e := range sim.log {
				m := map[string]any{"t": sim.logAt[i]}
				for k, v := range e {
					m[k] = v
				}
				out[i] = m
			}
		}
		b, _ := json.Marshal(out)
		if r.URL.Query().Get("clear") != "" {
			sim.log, sim.logAt = nil, nil
		}
		sim.Unlock()
		if b == nil || string(b) == "null" {
			b = []byte("[]")
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(b)
	})
}
