// hover.go - the mouse, walked over what has no name.
//
// Most programs keep what a button is for behind the mouse: rest the pointer on it and a small label comes up beside
// it, or a line at the foot of the window says what it does. Windows can be asked what a thing is called (names.go),
// and most of the time it has nothing to say. With HOVER switched on, on the page, HUELLA does what a person would:
// it puts the pointer on each thing that prints nothing and has no name, waits a moment, and reads what comes up.
// What it reads is that thing's name from then on - on its plate where there is room, and in the legend.
//
// This is the one time HUELLA's hands move without a run. So:
//
//   - it is switched on, on the page, each time the program starts: it is never on of itself;
//   - only the pointer moves. No button is pressed, no key, no wheel turned;
//   - only while the user's own hands are off the mouse and the keys, and have been for a little while. The moment
//     the pointer is found anywhere but where HUELLA put it, or anything is pressed, typed or turned, it stops where
//     it is and the mouse is the hand's that took it. A button of the mouse held down is a hand at the mouse for as
//     long as it is held, whether the mouse moves or not;
//   - it goes round a few things at a time. For a round the marks are off the screen - a label is to come up on a
//     screen with nothing in its way - and after it they are back, with what was learnt;
//   - between two rounds the pointer is only put out of the way, where it lies on nothing; when there is nothing left
//     to go round it is put back where it was found;
//   - no place is rested on twice. Where the pointer has rested, that place is done with - whatever came up, and
//     whatever the thing in it looks like from then on - until somebody presses, types or turns something: only that
//     can have put another thing there. A screen nobody touches is gone round once;
//   - a picture is told from a thing. What changes when HUELLA takes its own marks off the screen - and nothing else
//     is done - is a picture of the screen, or a picture that moves: a preview, a film. A few of those are rested on
//     all the same; where none of them shows anything, the rest are left alone.
//
// What comes up is told from what was there by the screen itself. The page keeps the picture the round began with;
// of every later picture it takes the parts that are no longer the same, looks at each of them again at twice the
// size - a label's print is small, and the reader makes more of it larger - and hands over what print it finds
// there. New print by the pointer is the label. Failing that, one new line anywhere else in the same window - the
// line at the foot of it - is taken. A great part of the screen changing at once is neither: the round ends.
package main

import (
	"log"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	hoverIdle   = 2500 * time.Millisecond // the hands have to have been off the mouse and the keys this long before a round begins
	hoverLead   = 120 * time.Millisecond  // a picture taken sooner than this after the pointer came is not gone by: it may be of the screen as it was before
	hoverFade   = 400 * time.Millisecond  // for this long after the pointer came, print where the last thing's label stood is what is left of that label
	hoverWait   = 2500 * time.Millisecond // how long the pointer rests on a thing for something to come up, at the most:
	hoverLeast  = 1800 * time.Millisecond // once a window's labels have been seen to come, three times as long as the slowest of them took - and no less than this
	hoverShow   = 1500 * time.Millisecond // between rounds the marks are on the screen this long, with what was learnt
	hoverStill  = 700 * time.Millisecond  // a round begins with the pointer left where it is this long: a screen that changes by itself is no screen to read labels off
	hoverQuiet  = 20 * time.Second        // and such a screen is left alone for this long
	hoverRound  = 16                      // things to a round
	hoverAgain  = 10 * time.Minute        // a thing that showed nothing is not tried again for this long
	hoverGrace  = 250 * time.Millisecond  // for this long after a move of HUELLA's own has arrived, what Windows counts as done at the mouse is that move
	hoverSettle = 300 * time.Millisecond  // the marks have been told off the screen this long before the screen is taken for what it is without them
	hoverHint   = 1000 * time.Millisecond // a line that comes up elsewhere in the window later than this after the pointer came was not called up by the pointer
	hoverTrial  = 4                       // pictures rested on, every one of which showed nothing, before a picture is passed over unseen
	hoverWatch  = 2 * time.Minute         // a thing that changed with the marks is passed over for good when it does so again within this long
	hoverSpots  = 1024                    // places kept
	overlayLong = 44                      // a name is cut to this many characters in the legend - and to overlayName on a plate
)

// A thing to rest the pointer on: what it looked like when it was chosen, and the point of it.
type hoverAsk struct {
	key  nameKey
	x, y int
	look hoverLook
	pic  bool // a picture, as likely as not: it changed when the marks came down, or
	copy bool // it stands to another thing on the screen as a picture of that thing does
}

// What a thing looks like, near enough for the eye: how large it is, how much of it is of which colour, and what
// colour each ninth of it is. Two things alike in all of that, to within a hair, are the same thing drawn twice - a
// row of empty squares. The hair is narrow on purpose: an empty square on a white ground and a square of white are
// not the same thing, and the second has a name.
type hoverLook struct {
	ok   bool
	w, h int
	kind string
	hist [27]uint16 // of a thousand points of it, how many are of each of twenty-seven colours
	grid [27]uint8  // and the colour of each ninth of it: red, green, blue
}

// A thing the pointer rested on that showed nothing: what it looked like, and when.
type hoverDud struct {
	look hoverLook
	at   time.Time
}

// What each zone of a reading looks like, where it is one the pointer might be rested on. Done with nothing held up:
// it reads the pixels of every such zone, or a sample of them.
func hoverLooks(zs []overlayZone, keys []nameKey, f *frame, dpi int) []hoverLook {
	out := make([]hoverLook, len(zs))
	small, large := 8*max(dpi, 96)/96, 96*max(dpi, 96)/96
	for i, z := range zs {
		w, t := z.B[2]-z.B[0]+1, z.B[3]-z.B[1]+1
		if i >= len(keys) || keys[i].kind == "" || w < small || t < small || w > large || t > large {
			continue
		}
		var hist [27]int
		var sum [27]int
		var n [9]int
		total := 0
		for y, sy := z.B[1], t/48+1; y <= z.B[3]; y += sy {
			for x, sx := z.B[0], w/48+1; x <= z.B[2]; x += sx {
				o := (y*f.w + x) * 4
				b, g, r := int(f.px[o]), int(f.px[o+1]), int(f.px[o+2])
				hist[r/86*9+g/86*3+b/86]++
				c := (y-z.B[1])*3/t*3 + (x-z.B[0])*3/w
				sum[3*c] += r
				sum[3*c+1] += g
				sum[3*c+2] += b
				n[c]++
				total++
			}
		}
		l := hoverLook{ok: true, w: w, h: t, kind: keys[i].kind}
		for j := range hist {
			l.hist[j] = uint16(hist[j] * 1000 / total)
		}
		for j := range sum {
			if n[j/3] > 0 {
				l.grid[j] = uint8(sum[j] / n[j/3])
			}
		}
		out[i] = l
	}
	return out
}

// Whether two things look the same: the same kind of thing, the same size to a pixel or two, the same colours in the
// same measure, and the same colour in each ninth - to four parts in two hundred and fifty-six.
func (a hoverLook) like(b hoverLook) bool {
	return a.kind == b.kind && a.same(b)
}

// The same, whatever kind of thing the reader takes each for: a speck inside a hollow square, and the reader calls it a
// picture where it called it a box before - and it is the square it was.
func (a hoverLook) same(b hoverLook) bool {
	if !a.ok || !b.ok || abs(a.w-b.w) > 2 || abs(a.h-b.h) > 2 {
		return false
	}
	d := 0
	for j := range a.hist {
		d += abs(int(a.hist[j]) - int(b.hist[j]))
	}
	if d > 100 {
		return false
	}
	for j := range a.grid {
		if abs(int(a.grid[j])-int(b.grid[j])) > 4 {
			return false
		}
	}
	return true
}

// Whether one thing might be a picture of the other, made smaller: the colours in much the same measure, and much the
// same colour in each ninth. A picture made smaller is not the thing dot for dot - its lines are thinner and paler,
// its edges fall between the dots - so this is a wide net; what is caught in it is then held against where it stands.
// Also how far apart the two are, ninth for ninth, on the average.
func (a hoverLook) near(b hoverLook) (float64, bool) {
	if !a.ok || !b.ok {
		return 0, false
	}
	d := 0
	for j := range a.hist {
		d += abs(int(a.hist[j]) - int(b.hist[j]))
	}
	if d > 600 {
		return 0, false
	}
	sum := 0
	for j := range a.grid {
		g := abs(int(a.grid[j]) - int(b.grid[j]))
		if g > 64 {
			return 0, false
		}
		sum += g
	}
	return float64(sum) / float64(len(a.grid)), sum <= 18*len(a.grid)
}

// Which zones of a reading are pictures of other zones of it. A picture of the screen on the screen - a preview, a
// screen being shared, a magnifying glass - shows the things of the screen again, each smaller by one and the same
// measure and each where that one measure and one shift put it. So: of all pairs of things of which one might be a
// small picture of the other, to look at, the measure and the shift that most of them agree on are found. Five pairs
// agreeing is a picture, and no accident. Then every thing that stands where that measure and shift put some zone
// of the reading - print as well, which a small picture turns into blots - and is of the size they make of it, is in
// the picture. Up to two pictures are looked for.
//
// Done with nothing held up, on a reading as it comes in.
func hoverPictures(zs []overlayZone, looks []hoverLook) []bool {
	out := make([]bool, len(zs))
	type thing struct{ x, y, w, h float64 }
	all := make([]thing, len(zs))
	var able []int // the zones a pointer might be rested on
	for i, z := range zs {
		all[i] = thing{float64(z.B[0]+z.B[2]) / 2, float64(z.B[1]+z.B[3]) / 2, float64(z.B[2] - z.B[0] + 1), float64(z.B[3] - z.B[1] + 1)}
		if i < len(looks) && looks[i].ok {
			able = append(able, i)
		}
	}
	if len(able) < 6 || len(able) > 1200 {
		return out
	}
	type pair struct {
		s, c int     // the thing, and what might be a picture of it
		d    float64 // how unlike they look
	}
	var pairs []pair
	for _, c := range able {
		for _, s := range able {
			a, b := all[s], all[c]
			rw, rh := b.w/a.w, b.h/a.h
			if s == c || rw < 0.15 || rw > 0.9 || rh < 0.15 || rh > 0.9 || math.Abs(rw-rh) > 0.2*max(rw, rh)+0.08 {
				continue
			}
			if d, ok := looks[s].near(looks[c]); ok {
				pairs = append(pairs, pair{s, c, d})
			}
		}
	}
	sort.SliceStable(pairs, func(i, j int) bool { return pairs[i].d < pairs[j].d })
	if len(pairs) > 200 {
		pairs = pairs[:200]
	}
	fits := func(p pair, s, tx, ty, tol float64) bool {
		return math.Abs(all[p.c].x-(s*all[p.s].x+tx)) <= tol && math.Abs(all[p.c].y-(s*all[p.s].y+ty)) <= tol && math.Abs(all[p.c].w-s*all[p.s].w) <= max(3, 0.3*all[p.c].w) &&
			math.Abs(all[p.c].h-s*all[p.s].h) <= max(3, 0.3*all[p.c].h)
	}
	for pass := 0; pass < 2 && len(pairs) >= 5; pass++ {
		best, bs, bx, by := 0, 0.0, 0.0, 0.0
		for p := 0; p < len(pairs); p++ {
			for q := p + 1; q < len(pairs); q++ {
				a, b := pairs[p], pairs[q]
				if a.s == b.s || a.c == b.c {
					continue
				}
				dx, dy := all[b.s].x-all[a.s].x, all[b.s].y-all[a.s].y
				s, k := 0.0, 0.0
				if math.Abs(dx) >= 60 {
					s, k = s+(all[b.c].x-all[a.c].x)/dx, k+1
				}
				if math.Abs(dy) >= 60 {
					s, k = s+(all[b.c].y-all[a.c].y)/dy, k+1
				}
				if k == 0 || k == 2 && math.Abs((all[b.c].x-all[a.c].x)/dx-(all[b.c].y-all[a.c].y)/dy) > 0.04 {
					continue
				}
				if s /= k; s < 0.15 || s > 0.9 {
					continue
				}
				tx, ty, n := all[a.c].x-s*all[a.s].x, all[a.c].y-s*all[a.s].y, 0
				for _, r := range pairs {
					if fits(r, s, tx, ty, 5) {
						n++
					}
				}
				if n > best {
					best, bs, bx, by = n, s, tx, ty
				}
			}
		}
		if best < 5 {
			break
		}
		// the measure and the shift once more, from all the pairs that agreed: each of them is off by a dot or two
		var n, sx, sy, cx, cy float64
		for _, r := range pairs {
			if fits(r, bs, bx, by, 5) {
				n, sx, sy, cx, cy = n+1, sx+all[r.s].x, sy+all[r.s].y, cx+all[r.c].x, cy+all[r.c].y
			}
		}
		sx, sy, cx, cy = sx/n, sy/n, cx/n, cy/n
		var up, dn float64
		for _, r := range pairs {
			if fits(r, bs, bx, by, 5) {
				up += (all[r.s].x-sx)*(all[r.c].x-cx) + (all[r.s].y-sy)*(all[r.c].y-cy)
				dn += (all[r.s].x-sx)*(all[r.s].x-sx) + (all[r.s].y-sy)*(all[r.s].y-sy)
			}
		}
		if dn > 0 && up/dn >= 0.15 && up/dn <= 0.9 {
			bs = up / dn
			bx, by = cx-bs*sx, cy-bs*sy
		}
		things, copies, keep := map[int]bool{}, map[int]bool{}, pairs[:0]
		in := [4]float64{math.MaxFloat64, math.MaxFloat64, -1, -1} // the part of the screen the pictures stand in: it is all picture
		for _, r := range pairs {
			if fits(r, bs, bx, by, 4) {
				things[r.s], copies[r.c] = true, true
				in = [4]float64{min(in[0], all[r.c].x-all[r.c].w/2), min(in[1], all[r.c].y-all[r.c].h/2), max(in[2], all[r.c].x+all[r.c].w/2), max(in[3], all[r.c].y+all[r.c].h/2)}
			} else {
				keep = append(keep, r)
			}
		}
		pairs = keep
		if len(things) < 5 || len(copies) < 5 {
			continue
		}
		for _, c := range able { // what stands among the pictures is in the picture: a thing of the screen that was read as print, or not read at all, and shows as a blot
			if all[c].x >= in[0] && all[c].x <= in[2] && all[c].y >= in[1] && all[c].y <= in[3] {
				out[c] = true
			}
		}
		for _, c := range able { // every thing that stands where the picture puts some zone, and is of the size the picture makes of it
			for s := range all {
				if s != c && math.Abs(all[c].x-(bs*all[s].x+bx)) <= 4 && math.Abs(all[c].y-(bs*all[s].y+by)) <= 4 &&
					math.Abs(all[c].w-bs*all[s].w) <= max(3, 0.3*all[c].w) && math.Abs(all[c].h-bs*all[s].h) <= max(3, 0.3*all[c].h) {
					out[c] = true
					break
				}
			}
		}
	}
	return out
}

// whether a thing looks the same as one whose label came up
func hoverShownLocked(l hoverLook) bool {
	for _, s := range hover.shown {
		if s.like(l) {
			return true
		}
	}
	return false
}

// whether a thing looks the same as one that showed nothing, not long ago
func hoverDudLocked(l hoverLook, now time.Time) bool {
	for _, d := range hover.duds {
		if !hoverAgainLocked(d.at, now) && d.look.like(l) {
			return true
		}
	}
	return false
}

// Whether what was tried at that moment may be tried again: when it is a good while ago - and something has been
// pressed, typed or turned since. On a screen nobody has touched, what showed nothing shows nothing still.
func hoverAgainLocked(at, now time.Time) bool {
	return now.Sub(at) >= hoverAgain && hover.pressed.After(at)
}

// How long the pointer rests on a thing before the thing is given up. In a window whose labels have been seen to come,
// three times as long as the slowest of them took to begin - within bounds. Anywhere else, the full wait.
func hoverWaitLocked() time.Duration {
	h := &hover
	if h.slow <= 0 || h.slowWin != h.win {
		return hoverWait
	}
	return min(hoverWait, max(hoverLeast, 3*h.slow))
}

// how many letters and figures there are in a line of print
func lettered(s string) int {
	n := 0
	for _, r := range s {
		if r >= '0' && r <= '9' || r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r > 127 {
			n++
		}
	}
	return n
}

// A line of print on the screen: where it stands - left, top, right, bottom - and what it says.
type hoverLine struct {
	box  [4]int
	text string
}

var hover struct {
	on      bool                  // switched on, on the page
	going   bool                  // a round is on: the pointer is HUELLA's
	queue   []hoverAsk            // the things of the round still to come
	done    int                   // how many it has been to,
	of      int                   // out of how many
	cur     *hoverAsk             // the thing in hand
	step    int                   // 0, the pointer has been put beside it; 1, it rests on it
	since   time.Time             // since when it rests
	read    int64                 // the newest reading that has been looked at for it
	best    string                // what has come up for it,
	bestOf  int64                 // the picture that last showed just that,
	bestN   int                   // in how many pictures running it has been there,
	onset   time.Duration         // how long after the pointer came it began to,
	early   bool                  // and whether it was last looked for while the last thing's label might still be going;
	seen    []hoverLine           // and the lines it was read from
	last    []hoverLine           // the lines the thing before was named from: still on the screen, they are that thing's
	old     []hoverLine           // and all the print that had come up when the pointer left that thing: so is that
	baseID  int64                 // the picture the round began with: what is not as it was in that one has come up since
	home    [2]int                // where the pointer was found when the round began
	put     [2]int                // where HUELLA last put the pointer,
	putAt   time.Time             // when,
	from    [2]int                // and where it was before that;
	moving  bool                  // that move has not been seen to arrive yet,
	landed  time.Time             // or when it was
	balks   int                   // rounds running that were stopped before the pointer had rested on one thing
	tick    uint32                // the platform's count of things pressed, typed, turned or moved, as it stood after that
	ptr     [2]int                // where the pointer was at the last look
	hand    time.Time             // when a hand of the user's was last at the mouse or the keys
	next    time.Time             // no round before then: the marks are being shown
	still   time.Time             // until then the round that has just begun only watches
	drawn   bool                  // the round has been drawn up: which things, against which picture
	parked  time.Time             // when the pointer was put out of the way for it, if it was
	win     [4]int                // the window the pointer rests in: x, y, wide, high
	felt    map[nameKey]time.Time // what the pointer has rested on, and when
	found   int                   // names learnt since the program started
	duds    []hoverDud            // what the things that showed nothing looked like
	shown   []hoverLook           // and what the things whose labels came up looked like: no look-alike of one of those is given up unseen
	spots   []hoverSpot           // every place the pointer has rested in, and what came of it
	watch   []hoverSpot           // places where a thing changed when the marks came down: once, so far
	selfs   [][4]int              // where print has been seen to come up by itself
	pressed time.Time             // when anything was last pressed, typed or turned - by a hand, or by a run
	began   time.Time             // when the round in hand was begun
	down    bool                  // the marks have been told off the screen for it,
	downAt  time.Time             // then;
	f0      *frame                // and this is the screen as it was read just before, with the marks still on it,
	first   []hoverAsk            // with what there was to go round on it
	picDuds int                   // pictures rested on that showed nothing,
	picGood int                   // and pictures rested on that had a label after all
	pics    int                   // things on the screen passed over as pictures
	away    bool                  // the pointer is not where it was found: a round is over, there is more to go round, and it was put out of the way
	under   []nameKey             // of the things a round was begun for, those the pointer was lying on: looked for again once it is out of the way
	same    int                   // things on the screen passed over for looking the same as one of those
	slow    time.Duration         // the longest a label has taken to begin to come up
	slowWin [4]int                // in this window
	told    string                // what the page was last told
	why     string                // why the last round was stopped: "" where it came to its own end
}

// The walker: many times a second it looks where the pointer is and whether anything has been done at the mouse or
// the keys, and - in a round - moves the pointer when it is time to. Windows is asked, and the move is made, with
// nothing held up: nothing of this program's waits on an answer of Windows'. And while HOVER is switched off Windows
// is asked nothing at all.
func hoverLoop() {
	for {
		time.Sleep(40 * time.Millisecond)
		mu.Lock()
		off := !hover.on && !hover.going && !hover.away
		mu.Unlock()
		if off {
			continue
		}
		x, y := cursorPos()
		tick := lastInput()
		mu.Lock()
		to := hoverStepLocked(x, y, tick, time.Now())
		mu.Unlock()
		if to != nil {
			injectMove(to[0], to[1])
			box := windowBox(to[0], to[1])
			mu.Lock()
			hover.win = box
			mu.Unlock()
		}
	}
}

// Whether the reading in hand is of the screen as it has stood since a given moment: made from a picture taken
// after it - or from one taken before it that is still the newest, the camera having looked again since. It need
// not be the newest picture there is: on a screen where a clock or a meter runs there is a newer one every second,
// and what a round wants of a reading - which things, where, what each looks like - is in this one.
func hoverReadLocked(since time.Time) bool {
	f := overlay.zf
	return f != nil && (f.at.After(since) || latest != nil && latest.id == f.id && camClean.After(since))
}

// One look. What comes back is where the pointer is to be put now, if anywhere.
func hoverStepLocked(x, y int, tick uint32, now time.Time) *[2]int {
	h := &hover
	defer hoverTellLocked(now)
	defer scopeTickLocked(now) // SCOPE (kit.go) is this walk, asked for once: each look, it sees whether the walk is done
	// Whose hand is at the mouse? HUELLA knows where it put the pointer, and when. Found anywhere else, or with
	// anything pressed, typed or turned since, a hand of the user's is at it - and has it.
	// A move of its own takes a moment to arrive - longer on a machine that is busy, or where another program listens
	// in on the mouse. Until it has, the pointer is where it was or where it is going, and both are HUELLA's doing;
	// and for a moment after, what Windows counts as done at the mouse is that move.
	at := func(p [2]int) bool { return abs(x-p[0]) <= 3 && abs(y-p[1]) <= 3 }
	hand, lost := false, false
	if h.moving {
		switch {
		case at(h.put):
			h.moving, h.landed = false, now
		case !at(h.from):
			hand = true
		case now.Sub(h.putAt) > 2*time.Second:
			h.moving, lost = false, true
		}
	}
	own := h.moving || !h.landed.IsZero() && now.Sub(h.landed) < hoverGrace
	if !h.moving && h.going {
		hand = hand || !at(h.put)
	} else if !own {
		hand = hand || !at(h.ptr)
	}
	if hand || !own && tick != h.tick {
		if !hand && x == h.ptr[0] && y == h.ptr[1] {
			h.pressed = now // Windows counts something done, and the pointer has not moved: a key, the wheel, a button
		}
		h.hand, h.moving, h.away = now, false, false // and where the hand leaves the pointer is where it is found next
		if h.going {
			// Stopped before it had rested on one thing, and that three times running: more likely than a hand each
			// time is a machine on which the pointer does not stay where a program puts it. It is let be a while.
			if h.balks++; h.done > 0 {
				h.balks = 0
			}
			hoverEndLocked(now, "a hand took the mouse")
			if h.balks >= 3 {
				h.balks, h.next = 0, now.Add(hoverQuiet)
				log.Printf("  hover: three rounds running were stopped before they had begun     if no hand was at the mouse, the pointer does not stay where this program puts it")
			}
		}
	}
	if lost && h.going { // Windows did not move the pointer when asked: this is no machine to go round on, for now
		hoverEndLocked(now, "the pointer would not go where it was put")
		h.next = now.Add(hoverQuiet)
	}
	h.tick, h.ptr = tick, [2]int{x, y}
	if mode != "idle" {
		h.pressed = now // a run presses, and under a recording a hand does
	}

	ready := h.on && names.on && overlay.on && overlay.stand && mode == "idle" && overlay.texts &&
		overlay.zf != nil && overlay.zf.id == overlay.read && len(overlay.zkeys) == len(overlay.zones) &&
		!(scope.on && halo.up) // SCOPE waits while the halo is up: whoever put it up has something to say
	move := func(px, py int) *[2]int {
		p := [2]int{max(0, min(px, overlay.w-1)), max(0, min(py, overlay.h-1))}
		h.put, h.putAt, h.from, h.moving = p, now, [2]int{x, y}, true
		return &p
	}
	if !ready {
		was := h.going
		if h.going && !h.on {
			hoverEndLocked(now, "it was switched off")
		} else if h.going {
			hoverEndLocked(now, "something else began")
		}
		// Put out of the way between two rounds, and there is to be no next one: back where it was found. Not while
		// SCOPE is on: it keeps the pointer aside until its legend is taken, and puts it back itself.
		if h.away && !scope.on {
			h.away = false
			if !was && overlay.w > 0 {
				return move(h.home[0], h.home[1])
			}
		}
		return nil
	}
	if !h.going {
		// A round begins only with the hands off, the marks shown a while, Windows done answering for what is on the
		// screen, and the newest picture read: what is on the screen now is what the round is measured against.
		//
		// SCOPE does not hold out for the newest picture. On a screen where something keeps changing - a caret that
		// blinks in another window, a clock, a film - there is a newer picture before the last has been read, as often
		// as the reader is slower than the change: a walk that waited for the newest would never begin, and SCOPE
		// would end with nothing gone round. What SCOPE goes by, here as from here on (scopeSettledLocked), is a
		// reading of the screen as it has stood since the hands came off it, and since the pointer was last put
		// anywhere: which things, where, and what each looks like is in that one, whatever has blinked since.
		fresh := latest != nil && latest.id == overlay.read
		if !fresh && scope.on && latest != nil {
			since := h.hand
			if h.landed.After(since) {
				since = h.landed
			}
			fresh = hoverReadLocked(since)
		}
		if now.Sub(h.hand) < hoverIdleLocked() || now.Before(h.next) || len(names.queue) > 0 || !fresh {
			return nil
		}
		if scope.on {
			// SCOPE (kit.go) has the pointer from here: it is put aside first, and nothing is gone by until the screen
			// has been read as it stands with the pointer there.
			if to, wait := scopeAsideLocked(x, y, now, move); to != nil || wait {
				return to
			}
		}
		first := hoverCandidatesLocked(now)
		if len(first) == 0 {
			if scope.on { // nothing is left to go round: the legend is taken, and then the pointer is put back
				return scopeSpentLocked(x, y, now, move)
			}
			if h.away { // nothing is left to go round after all: the pointer goes back where it was found
				h.away = false
				return move(h.home[0], h.home[1])
			}
			return nil
		}
		h.under = nil
		for _, c := range first { // what the pointer is lying on, of these: see below, where the round is drawn up
			if b := c.key.box; x >= b[0]-4 && x <= b[2]+4 && y >= b[1]-4 && y <= b[3]+4 {
				h.under = append(h.under, c.key)
			}
		}
		h.going, h.drawn, h.queue, h.done, h.of, h.cur, h.last, h.old = true, false, nil, 0, 0, nil, nil, nil
		h.began, h.down, h.f0 = now, false, nil
		if !h.away { // where the pointer is found is where it is put back when all is done - not where it was kept between two rounds
			h.home = [2]int{x, y}
		}
		h.parked = time.Time{}
		h.put, h.from, h.moving = [2]int{x, y}, [2]int{x, y}, false // where the pointer is, is where it is to be found until it is moved
		// A pointer that lies on something may have that thing's label up already, and a label that is up when the
		// round begins would not be seen to come up. So the pointer is first put where there is nothing.
		if px, py, on := hoverClearLocked(x, y); on {
			h.parked = now
			return move(px, py)
		}
	}
	read := hoverReadLocked
	if !h.drawn && !h.down {
		// The pointer is out of the way - or was from the start. Once the screen has had time to show what that did,
		// and has been read, and Windows has said what it has to say of it, the marks come down. They are still on
		// the screen now, and this picture of it is kept: the next will be held against it.
		if !h.parked.IsZero() && (now.Sub(h.parked) < hoverFade+200*time.Millisecond || !read(h.parked.Add(hoverFade+200*time.Millisecond))) || len(names.queue) > 0 {
			if now.Sub(h.began) > 6*time.Second {
				home := h.home
				h.away = false
				hoverEndLocked(now, "the screen would not come to rest")
				h.next = now.Add(hoverQuiet)
				return move(home[0], home[1])
			}
			return nil
		}
		// And the marks are to have been on the screen, as they stand, long enough to be in any picture of the screen
		// that is on it - and the camera to have looked since: only then does this picture show what the marks do to
		// the screen. Where they will not stand still - a picture of the screen that shows them, with marks on what
		// is in the picture, and marks on those - that is waited for a while, and no longer.
		if up := overlay.ref == nil && overlay.drawn >= overlay.gen && now.Sub(overlay.drawnAt) >= hoverSettle && read(overlay.drawnAt.Add(hoverSettle-50*time.Millisecond)); !up && now.Sub(h.began) < 2*time.Second {
			return nil
		}
		if len(h.under) > 0 {
			// A thing under a pointer is lit, as often as not - and lit, it is by its pixels a thing never seen, with
			// no name. If what lay under the pointer when the round was begun is not on the screen now that the pointer
			// is away, it was that: the look of a thing under a pointer, and no thing of its own. It is not gone round
			// for again - or the pointer, put back where it was found, would be sent off and put back for ever.
			here := make(map[nameKey]bool, len(overlay.zkeys))
			for _, k := range overlay.zkeys {
				here[k] = true
			}
			for _, k := range h.under {
				if !here[k] {
					hoverFeltLocked(k, now)
				}
			}
			h.under = nil
		}
		h.down, h.downAt, h.f0, h.first = true, now, overlay.zf, hoverCandidatesLocked(now)
		return nil
	}
	if !h.drawn {
		// The marks have been told off the screen. The round is measured against the screen without them: so it waits
		// until the camera has seen the last of them go, the page has read a picture taken after that, and Windows has
		// been asked about what is new in it.
		if now.Sub(h.downAt) < hoverSettle || len(overlay.cover) > 0 || !read(h.downAt.Add(hoverSettle-50*time.Millisecond)) || len(names.queue) > 0 {
			if now.Sub(h.downAt) > 6*time.Second {
				home := h.home
				h.away = false
				hoverEndLocked(now, "the screen would not come to rest")
				h.next = now.Add(hoverQuiet)
				return move(home[0], home[1])
			}
			return nil
		}
		q := hoverCandidatesLocked(now)
		// What was there to go round while the marks were up, and is not there now that they are down, was there
		// because of the marks: in a picture of this screen HUELLA's marks stand as boxes and blots that the reader
		// takes for things. There is nothing in such a place to rest the pointer on - and it must not be the reason
		// for another round, or the marks would be taken down for it and put up again for ever.
		gone := 0
		for i := range h.first {
			c := &h.first[i]
			b, still := c.key.box, false
			for j := range q {
				if d := q[j].key.box; abs(q[j].x-c.x) <= max(4, min(b[2]-b[0], d[2]-d[0])/2) && abs(q[j].y-c.y) <= max(4, min(b[3]-b[1], d[3]-d[1])/2) {
					still = true
					break
				}
			}
			if !still && hoverShutLocked(c.x, c.y, b[2]-b[0]+1, b[3]-b[1]+1, now) == nil {
				hoverSpotLocked(c, "", true, true, now)
				gone++
			}
		}
		h.first = nil
		if gone > 0 {
			log.Printf("  hover: %d things were on the screen only while the marks were: the marks themselves, in a picture of the screen", gone)
		}
		if len(q) == 0 {
			hoverEndLocked(now, "")
			if scope.on { // SCOPE keeps the pointer aside until its legend is taken, and puts it back itself
				return nil
			}
			home := h.home
			h.away = false
			return move(home[0], home[1])
		}
		// Nothing has been done between that picture and this one but the taking down of HUELLA's own marks, and no
		// thing on a screen changes for that. What has changed all the same is a picture: of this very screen - a
		// preview, a screen shared, a magnifying glass - with the marks in it a moment ago; or one that moves by
		// itself. It looks like a thing, and it does nothing a thing does.
		//
		// The other way a picture is known is by where it stands: see hoverPictures.
		//
		// Neither is taken on trust. The first few are rested on like anything else. If one of them has a label,
		// the screen is one where pictures are things, and they are all gone round. If none has, the rest are passed
		// over: a picture of a thing on this screen for good; what only changed with the marks, for this round the
		// first time and for good when it does it again.
		//
		// A picture of a thing with a mark round it has the mark round it too - beside the thing, not on it. So it is
		// the thing with a little of what stands about it that is held against what was there before.
		f1, pics := overlay.zf, 0
		if f0 := h.f0; f0 != nil && f1 != nil && f0 != f1 && f0.w == f1.w && f0.h == f1.h {
			for i := range q {
				b := q[i].key.box
				m := max(6*max(overlay.dpi, 96)/96, min(b[2]-b[0], b[3]-b[1])/3)
				about := [4]int{max(b[0]-m, 0), max(b[1]-m, 0), min(b[2]+m, f1.w-1), min(b[3]+m, f1.h-1)}
				if nameHash(f0, about) != nameHash(f1, about) {
					q[i].pic = true
				}
			}
		}
		for i := range q {
			if q[i].pic {
				pics++
			}
		}
		h.f0 = nil
		left := 0 // pictures neither tried in this round nor passed over for good
		if pics > 0 && h.picGood == 0 {
			trial := max(0, hoverTrial-h.picDuds) // how many pictures are still to be tried before the rest are passed over
			var first, rest []hoverAsk
			for _, c := range q {
				switch {
				case !c.pic:
					rest = append(rest, c)
				case trial > 0: // tried: what it shows decides about the others
					trial--
					first = append(first, c)
				case h.picDuds < hoverTrial:
					left++ // what pictures are worth on this screen is not known yet: it waits for the next round
				case c.copy || hoverWatchLocked(c, now): // a picture of a thing on this screen - or what has changed with the marks before: passed over, and for good
					hoverSpotLocked(&c, "", true, true, now)
				default:
					left++ // it has changed with the marks this once: passed over for now
				}
			}
			log.Printf("  hover: %d of the things to go round are pictures - of things on this screen, or changing when the marks come down     %d of them are tried", pics, len(first))
			if len(rest) > hoverRound-len(first) {
				rest = rest[:hoverRound-len(first)]
			}
			q = append(rest, first...) // things first, then the pictures that are tried: all in this round
		}
		if len(q) > hoverRound {
			q = q[:hoverRound]
		}
		if len(q) == 0 {
			// Nothing but pictures, and none of them to be tried: the round is over as it begins. Where some are left
			// that have changed with the marks only this once, they are looked at again in a while and not at once: on
			// a screen with a film on it there are new ones at every look, and the marks would go down and up for ever.
			hoverEndLocked(now, "")
			if left > 0 {
				h.next = now.Add(hoverQuiet)
			}
			if scope.on {
				return nil
			}
			home := h.home
			h.away = false
			return move(home[0], home[1])
		}
		h.drawn, h.queue, h.of, h.baseID, h.still = true, q, len(q), overlay.read, now.Add(hoverStill)
		scopeKeepLocked() // the pointer is out of the way and the marks are down: a reading SCOPE can make its legend of
		if scope.on {
			scope.rounds, scope.last = scope.rounds+1, false
		}
		log.Printf("  hover: the pointer goes round %d things that have no name     any touch of the mouse or the keys stops it", len(q))
		return nil
	}
	if h.cur == nil && h.done == 0 && now.Before(h.still) {
		// The marks are down, and the screen is watched a moment with the pointer where it was: what changes now
		// changes by itself, and would be taken for a label. Three lines of words coming up at once are a page still
		// loading, a film with print in it: no screen to read labels off, and it is let be a while. A line or two,
		// or lines with figures in them - a clock, a meter, and the same meter again in every picture of the screen
		// that is on it - are what they are: the round goes on, and print in those places is never a label.
		if overlay.look != h.baseID && overlay.newsBase == h.baseID {
			var fresh []hoverLine
			words := 0
			for _, l := range overlay.news {
				if !hoverSelfLocked(l.box, false) {
					fresh = append(fresh, l)
					if worded(l.text, true) {
						words++
					}
				}
			}
			if overlay.flood || words >= 3 {
				hoverEndLocked(now, "the screen is changing by itself")
				h.next = now.Add(hoverQuiet)
				return nil
			}
			for _, l := range fresh {
				hoverSelfLocked(l.box, true)
			}
		}
		return nil
	}
	if h.cur == nil {
		if len(h.queue) == 0 {
			// The round is over. Where there is more to go round, the pointer is only put out of the way - where it
			// lies on nothing, so that no label stays up - and the next round begins from there. It is put back where
			// it was found when there is nothing left. Going back in between is a journey for nothing; and where it was
			// found may be on a thing, which it would then come back to and rest on after every round.
			//
			// Under SCOPE it is put out of the way after every round, the last one too: the legend is read off the
			// screen with no label up, and only then is the pointer put back (scopeSpentLocked).
			hoverEndLocked(now, "")
			if scope.on {
				h.away = true
				return scopeParkLocked(x, y, move)
			}
			if len(hoverCandidatesLocked(now)) > 0 {
				h.away = true
				if px, py, on := hoverClearLocked(x, y); on {
					return move(px, py)
				}
				return nil
			}
			h.away = false
			return move(h.home[0], h.home[1])
		}
		a := h.queue[0]
		h.queue = h.queue[1:]
		h.cur, h.step, h.best, h.bestOf, h.onset, h.early, h.seen, h.win = &a, 0, "", 0, 0, false, nil, [4]int{}
		return move(a.x+3, a.y+2) // beside it first: a pointer that arrives is noticed, where one that is simply there may not be
	}
	if h.step == 0 {
		h.step, h.since, h.read = 1, now, overlay.look
		return move(h.cur.x, h.cur.y)
	}
	// It rests on the thing. Has anything come up?
	fading := now.Before(h.since.Add(hoverFade)) // what is left of the last thing's label may still be on the screen
	if overlay.look != h.read || h.early && !fading {
		h.read, h.early = overlay.look, fading
		if overlay.lookAt.After(h.since.Add(hoverLead)) {
			name, lines, flood, said, far := hoverNewLocked(h.cur, fading)
			if flood { // the whole screen changes when the pointer rests here: this place is not rested on again
				hoverFeltLocked(h.cur.key, now)
				hoverSpotLocked(h.cur, "", true, false, now)
				home := h.home
				h.away = false
				hoverEndLocked(now, "the screen changed under the pointer")
				return move(home[0], home[1])
			}
			if name != "" && far && h.best == "" && overlay.lookAt.Sub(h.since) > hoverHint {
				// A line somewhere else in the window, and it comes up now: what the pointer calls up there, it calls
				// up as it arrives. This came by itself - and print in that place is never a label again.
				hoverSelfLocked(lines[0].box, true)
				name = ""
			}
			switch {
			case name != "":
				if h.best == "" {
					h.onset, h.bestN = overlay.lookAt.Sub(h.since), 0
				}
				if h.best == "" || alike(name, h.best) {
					h.bestN++
				} else {
					h.bestN = 1
				}
				h.best, h.bestOf, h.seen = name, overlay.look, lines
			case said && h.best != "" && h.bestN < 2:
				h.best, h.bestOf, h.bestN, h.seen = "", 0, 0, nil // there in one picture and gone in the next: a flicker, and no label
			}
		}
	}
	// A label is taken the moment it has stopped changing: the newest picture has been looked at and says what was
	// read, and the camera has looked again since and found the screen the same. One that will not stop changing is
	// taken when its time is up, and a second more. And where nothing has come up when the time is up, the thing is
	// given up - with every thing still to come that looks the same.
	rested, wait, named := now.Sub(h.since), hoverWaitLocked(), ""
	looked := latest != nil && latest.id == overlay.look
	still := looked && (camLooked.After(latest.at) || now.Sub(latest.at) >= 4*camPeriod)
	switch {
	case h.best != "" && (still && h.bestOf == overlay.look || rested >= wait+time.Second):
		if len(names.known) >= nameMost {
			names.known = map[nameKey]nameVal{}
		}
		names.known[h.cur.key], named = nameVal{h.best, now}, h.best
		names.late = true // what is on the screen is laid out again with it
		if !names.going {
			names.going = true
			go nameLoop()
		}
		select {
		case names.wake <- struct{}{}:
		default:
		}
		h.found++
		h.last = h.seen
		if h.slowWin != h.win {
			h.slow, h.slowWin = 0, h.win
		}
		h.slow = max(h.slow, h.onset)
		if l := h.cur.look; l.ok { // a thing that looks like this has a label: none that looks like it is given up unseen
			if len(h.shown) >= 128 {
				h.shown = h.shown[1:]
			}
			h.shown = append(h.shown, l)
			keep := h.duds[:0]
			for _, d := range h.duds {
				if !d.look.like(l) {
					keep = append(keep, d)
				}
			}
			h.duds = keep
		}
	case h.best == "" && rested >= wait && (looked || rested >= wait+time.Second):
		h.last = nil
		if l := h.cur.look; l.ok && !hoverShownLocked(l) {
			if len(h.duds) >= 64 {
				h.duds = h.duds[1:]
			}
			h.duds = append(h.duds, hoverDud{l, now})
			keep := h.queue[:0]
			for _, q := range h.queue {
				if q.look.like(l) {
					h.of--
					h.same++
					continue
				}
				keep = append(keep, q)
			}
			h.queue = keep
		}
	default:
		return nil
	}
	h.old = nil
	if overlay.newsBase == h.baseID {
		h.old = append(h.old, overlay.news...)
	}
	// The place is done with, whatever came of it. A picture that showed nothing is done with for good; one that had a
	// label after all says that on this screen pictures are things.
	if h.cur.pic && named == "" {
		h.picDuds++
	} else if h.cur.pic {
		h.picGood++
	}
	hoverSpotLocked(h.cur, named, h.cur.pic && named == "", h.cur.pic, now)
	hoverFeltLocked(h.cur.key, now)
	h.cur = nil
	h.done++
	return nil
}

// A button of the mouse is down, or was at the ears' last look: they say so many times a second, for as long as it
// is. A hand is at the mouse then, whether it moves it or not - a finger held on the arrow of a scroll bar, a thing
// half dragged and not yet let go - and under such a hand the pointer is not HUELLA's to move. Windows counts a press
// as one thing done at the mouse, and nothing after it however long it lasts: this is what tells a button held down
// from hands off. It is also what hears a click the moment it is made, where the pointer has only just been moved.
func hoverPressLocked(now time.Time) {
	h := &hover
	h.hand, h.moving, h.away = now, false, false // and where the hand leaves the pointer is where it is found next
	h.pressed = now
	if h.going {
		hoverEndLocked(now, "a hand took the mouse")
		hoverTellLocked(now)
	}
}

// A place the pointer has rested in: the middle of the thing that stood there, how large that was, what it looked
// like, and what came up - a name, or nothing.
//
// The place, not the thing. What a thing looks like is not a fixed matter: it is lit or dimmed, a picture of the
// screen inside the screen is never twice the same, a meter moves. Known by its pixels, a thing is a thing never seen
// each time they differ, and is gone to again - and again. Where the pointer has rested is done with, whatever stands
// there and whatever it looks like, until something is pressed, typed or turned: nothing else puts another thing in
// that place. That is a "soft" place. A "hard" one is not opened by a press either, for ten minutes: a picture, or a
// thing that changes the whole screen when the pointer comes to it.
type hoverSpot struct {
	x, y, w, h int
	when       time.Time
	hard, pic  bool
	name       string
	look       hoverLook
}

// Whether a thing with its middle there, of that size, stands in this place: each of the two has its middle inside
// the other.
func (s *hoverSpot) here(x, y, w, t int) bool {
	return abs(s.x-x) <= max(4, min(s.w, w)/2) && abs(s.y-y) <= max(4, min(s.h, t)/2)
}

// whether the place is still done with
func (s *hoverSpot) shut(now time.Time) bool {
	if s.hard {
		return now.Sub(s.when) < hoverAgain
	}
	return !hover.pressed.After(s.when)
}

// The place a thing stands in, if the pointer has rested there and the place is still done with.
func hoverShutLocked(x, y, w, t int, now time.Time) *hoverSpot {
	for i := len(hover.spots) - 1; i >= 0; i-- {
		if s := &hover.spots[i]; s.here(x, y, w, t) {
			if s.shut(now) {
				return s
			}
			return nil
		}
	}
	return nil
}

// The pointer has rested in a place - or a picture there is passed over unseen. One entry to a place: the newest.
func hoverSpotLocked(a *hoverAsk, name string, hard, pic bool, now time.Time) {
	h := &hover
	b := a.key.box
	w, t := b[2]-b[0]+1, b[3]-b[1]+1
	keep := h.spots[:0]
	for i := range h.spots {
		if s := h.spots[i]; !s.here(a.x, a.y, w, t) {
			keep = append(keep, s)
		}
	}
	if len(keep) >= hoverSpots {
		keep = append(keep[:0], keep[1:]...)
	}
	h.spots = append(keep, hoverSpot{a.x, a.y, w, t, now, hard, pic, name, a.look})
}

// A thing has changed when the marks came down. Whether it had done so before, not long ago, in this place: if not,
// it is put down as having done it once.
func hoverWatchLocked(a hoverAsk, now time.Time) bool {
	h := &hover
	b := a.key.box
	w, t := b[2]-b[0]+1, b[3]-b[1]+1
	keep, seen := h.watch[:0], false
	for i := range h.watch {
		s := h.watch[i]
		switch {
		case now.Sub(s.when) > hoverWatch:
		case s.here(a.x, a.y, w, t):
			seen = true
		default:
			keep = append(keep, s)
		}
	}
	h.watch = keep
	if !seen && len(h.watch) < hoverSpots {
		h.watch = append(h.watch, hoverSpot{x: a.x, y: a.y, w: w, h: t, when: now})
	}
	return seen
}

// The name read in this place under the pointer, for the thing that stands in it now: where that is the thing it was
// read off - to a hair of difference in its pixels, which makes it a thing never seen and unnamed - and nothing has
// been pressed since. It is that thing's name still, and the pointer need not go back for it.
func hoverKeptLocked(z overlayZone, l hoverLook, now time.Time) string {
	if !hover.on || !l.ok || len(hover.spots) == 0 {
		return ""
	}
	x, y := hoverPoint(z)
	for i := len(hover.spots) - 1; i >= 0; i-- {
		if s := &hover.spots[i]; s.here(x, y, z.B[2]-z.B[0]+1, z.B[3]-z.B[1]+1) {
			if s.name != "" && s.shut(now) && s.look.same(l) {
				return s.name
			}
			return ""
		}
	}
	return ""
}

// where the pointer is put to rest on a thing: the point the reader gives for it - or, where that lies outside it,
// its middle
func hoverPoint(z overlayZone) (int, int) {
	x, y := z.P[0], z.P[1]
	if x < z.B[0] || x > z.B[2] || y < z.B[1] || y > z.B[3] {
		x, y = (z.B[0]+z.B[2]+2)/2, (z.B[1]+z.B[3]+2)/2
	}
	return x, y
}

// Print has come up in this place by itself - or, asked only, whether it has there before. A line that changes with
// nobody near it is a clock, a meter, a count: it goes on changing, and whatever it says next would be taken for the
// name of the thing the pointer happens to be resting on. The place is the line's height, and a good way to either
// side of where it was seen: such a line grows and shrinks sideways as it changes.
func hoverSelfLocked(b [4]int, put bool) bool {
	h := &hover
	for _, r := range h.selfs {
		tall := max(r[3]-r[1], 1)
		if min(b[3], r[3])-max(b[1], r[1]) >= min(tall, max(b[3]-b[1], 1))/2 && b[2] >= r[0]-8*tall && b[0] <= r[2]+8*tall {
			return true
		}
	}
	if put {
		if len(h.selfs) >= 64 {
			h.selfs = h.selfs[1:]
		}
		h.selfs = append(h.selfs, b)
	}
	return false
}

// the pointer has rested on a thing: it is not rested on again for a good while
func hoverFeltLocked(k nameKey, now time.Time) {
	if hover.felt == nil || len(hover.felt) >= nameMost {
		hover.felt = map[nameKey]time.Time{}
	}
	hover.felt[k] = now
}

// Whether the pointer lies on, or close by, anything the reader found - and if so, the nearest place where it would
// lie on nothing: tried in rings round where it is, a little further out each time.
func hoverClearLocked(x, y int) (int, int, bool) {
	room := 12 * max(overlay.dpi, 96) / 96
	clear := func(px, py int) bool {
		if px < room || py < room || px >= overlay.w-room || py >= overlay.h-room {
			return false
		}
		for _, z := range overlay.zones {
			if px >= z.B[0]-room && px <= z.B[2]+room && py >= z.B[1]-room && py <= z.B[3]+room {
				return false
			}
		}
		return true
	}
	on := false
	for _, z := range overlay.zones {
		if x >= z.B[0]-4 && x <= z.B[2]+4 && y >= z.B[1]-4 && y <= z.B[3]+4 {
			on = true
			break
		}
	}
	if !on {
		return x, y, false
	}
	for r := 4 * room; r <= 48*room; r += 4 * room {
		for _, d := range [][2]int{{0, 1}, {1, 0}, {-1, 0}, {0, -1}, {1, 1}, {-1, 1}, {1, -1}, {-1, -1}} {
			if px, py := x+d[0]*r, y+d[1]*r; clear(px, py) {
				return px, py, true
			}
		}
	}
	return x, y, false
}

// The round is over - it has been round, or a hand took the mouse, or something else began. The pointer is left
// where it is: putting it back is the caller's, and only when nobody has taken it.
func hoverEndLocked(now time.Time, why string) {
	h := &hover
	if why != "" {
		log.Printf("  hover: stopped at %d of %d: %s", h.done, h.of, why)
	}
	h.going, h.drawn, h.cur, h.queue, h.last, h.old = false, false, nil, nil, nil, nil
	h.down, h.f0, h.first, h.why = false, nil, nil, why
	h.next = now.Add(hoverShow)
	if overlay.dark {
		h.next = now.Add(scopeShow) // no marks are drawn: there is nothing to show between two rounds
	}
	overlay.dirty = true
}

// How long the hands have to have been off the mouse and the keys before a round begins. Where the walk was asked for
// - SCOPE (kit.go) - that is not long: whoever asked has just let go.
func hoverIdleLocked() time.Duration {
	if scope.on {
		return scopeIdle
	}
	return hoverIdle
}

// The things of the newest reading that the pointer may be rested on: each prints nothing, is about the size of a
// button, has been asked after and has no name, and has not been tried of late. In the order the reader found them.
func hoverCandidatesLocked(now time.Time) []hoverAsk {
	small, large := 8*max(overlay.dpi, 96)/96, 96*max(overlay.dpi, 96)/96
	var out []hoverAsk
	same, pics := 0, 0
	for i, z := range overlay.zones {
		k := overlay.zkeys[i]
		w, t := z.B[2]-z.B[0]+1, z.B[3]-z.B[1]+1
		if k.kind == "" || w < small || t < small || w > large || t > large || w > 4*t || t > 4*w {
			continue
		}
		if v, ok := names.known[k]; v.name != "" || !ok && names.err == "" {
			continue // it has a name - or Windows has yet to say whether it has one
		}
		x, y := hoverPoint(z)
		if sw := scope.win; scope.on && sw[2] > 0 && (x < sw[0] || x >= sw[0]+sw[2] || y < sw[1] || y >= sw[1]+sw[3]) {
			continue // SCOPE goes over one window, and this is not in it
		}
		if s := hoverShutLocked(x, y, w, t, now); s != nil { // the pointer has rested in this place, and nothing has been pressed since - or it is a picture
			if s.pic && s.hard && i < len(overlay.zpics) && overlay.zpics[i] {
				s.when = now // a picture of a thing on this screen, and still one: the place stays shut for as long as it is
			}
			continue
		}
		if at, ok := hover.felt[k]; ok && !hoverAgainLocked(at, now) {
			continue
		}
		var look hoverLook
		if i < len(overlay.zlooks) {
			look = overlay.zlooks[i]
		}
		if hoverDudLocked(look, now) { // it looks the same as a thing that showed nothing: it is taken to show nothing
			same++
			continue
		}
		copy := i < len(overlay.zpics) && overlay.zpics[i]
		out = append(out, hoverAsk{key: k, x: x, y: y, look: look, pic: copy, copy: copy})
	}
	for i := range hover.spots {
		if s := &hover.spots[i]; s.pic && s.hard && s.shut(now) {
			pics++
		}
	}
	hover.same, hover.pics = same, pics
	return out
}

// Two readings of one line seldom differ by more than a letter or two; two different lines seldom by so little.
func alike(a, b string) bool {
	plain := func(s string) string {
		return strings.Map(func(r rune) rune {
			switch {
			case r >= 'A' && r <= 'Z':
				return r + 32
			case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r > 127:
				return r
			}
			return -1
		}, s)
	}
	x, y := []rune(plain(a)), []rune(plain(b))
	if len(x) > len(y) {
		x, y = y, x
	}
	most := max(1, len(x)/5)
	if len(x) == 0 || len(y)-len(x) > most {
		return len(x) == len(y)
	}
	row := make([]int, len(y)+1) // how many letters would have to change to make the one of the other
	for j := range row {
		row[j] = j
	}
	for i := 1; i <= len(x); i++ {
		diag := row[0]
		row[0] = i
		for j := 1; j <= len(y); j++ {
			keep := row[j]
			if x[i-1] != y[j-1] {
				diag++
			}
			row[j] = min(diag, row[j]+1, row[j-1]+1)
			diag = keep
		}
	}
	return row[len(y)] <= most
}

// What has come up since the pointer came to rest on a thing: the print the page found in the parts of the newest
// picture that are not as they were when the round began, read as that thing's name; the lines it was read from; and
// whether the screen has simply changed.
//
// Also: whether this picture says anything at all - one not held against the picture the round began with does not -
// and whether what came up did so away from the pointer, at the foot of the window.
func hoverNewLocked(a *hoverAsk, fading bool) (name string, lines []hoverLine, flood, said, foot bool) {
	h := &hover
	if overlay.newsBase != h.baseID {
		return "", nil, false, false, false // not held against the picture this round began with: it says nothing either way
	}
	if overlay.flood {
		return "", nil, true, true, false
	}
	var fresh []hoverLine
	for _, l := range overlay.news {
		was := false
		for _, b := range h.last { // the label of the thing before, not gone yet: in the same place, saying the same
			was = was || abs(l.box[0]-b.box[0]) <= 3 && abs(l.box[1]-b.box[1]) <= 3 && alike(l.text, b.text)
		}
		for _, b := range h.old { // so with all the print that had come up when the pointer left that thing - and, for a moment after, with whatever is left of it where it stood
			was = was || abs(l.box[0]-b.box[0]) <= 3 && abs(l.box[1]-b.box[1]) <= 3 && alike(l.text, b.text) ||
				fading && l.box[0] >= b.box[0]-6 && l.box[1] >= b.box[1]-6 && l.box[2] <= b.box[2]+6 && l.box[3] <= b.box[3]+6
		}
		// A thing lights up under the pointer, and the reader may take a small picture newly lit for a letter or two:
		// print of a stroke or two is no label, nor is print that lies wholly within a thing too small to hold one.
		k := a.key.box
		within := l.box[0] >= k[0]-6 && l.box[1] >= k[1]-6 && l.box[2] <= k[2]+6 && l.box[3] <= k[3]+6
		if tiny := k[2]-k[0] < 48*max(overlay.dpi, 96)/96 && k[3]-k[1] < 48*max(overlay.dpi, 96)/96; lettered(l.text) < 2 || within && tiny {
			was = true
		}
		if !was && hoverSelfLocked(l.box, false) {
			was = true // print in a place where print comes up by itself
		}
		if !was {
			fresh = append(fresh, l)
		}
	}
	if len(fresh) == 0 {
		return "", nil, false, true, false
	}
	s := max(overlay.dpi, 96)
	far := func(l hoverLine) (int, int) { // how far a line is from the pointer, across and down
		return max(l.box[0]-a.x, a.x-l.box[2], 0), max(l.box[1]-a.y, a.y-l.box[3], 0)
	}
	var near, away []hoverLine
	for _, l := range fresh {
		if dx, dy := far(l); dx <= 360*s/96 && dy <= 150*s/96 {
			near = append(near, l)
		} else if w := h.win; w[2] == 0 || l.box[0] >= w[0] && l.box[2] < w[0]+w[2] && l.box[1] >= w[1] && l.box[3] < w[1]+w[3] {
			away = append(away, l)
		}
	}
	switch {
	case len(near) > 0:
		// The label: the new line nearest the pointer, with the lines that stand over and under it to the same left
		// edge. Its first line is the name; a second is what the thing does.
		at := 0
		for i, l := range near {
			dx, dy := far(l)
			bx, by := far(near[at])
			if dx+dy < bx+by {
				at = i
			}
		}
		left := near[at].box[0]
		var col []hoverLine
		for _, l := range near {
			if abs(l.box[0]-left) <= 20*s/96 {
				col = append(col, l)
			}
		}
		sort.SliceStable(col, func(i, j int) bool { return col[i].box[1] < col[j].box[1] })
		first := 0
		for i := range col {
			if col[i] == near[at] {
				first = i
			}
		}
		for first > 0 && col[first].box[1]-col[first-1].box[3] <= col[first].box[3]-col[first].box[1]+4 {
			first--
		}
		lines = col[first:]
		for i := 1; i < len(lines); i++ {
			if lines[i].box[1]-lines[i-1].box[3] > lines[i].box[3]-lines[i].box[1]+4 {
				lines = lines[:i]
				break
			}
		}
		if len(lines) > 2 {
			lines = lines[:2]
		}
	case len(away) == 1:
		lines, foot = away, true // one line of print come up somewhere else in the window: what the thing is, said at the foot of it
	default:
		for _, l := range away { // lines of figures come up here and there in the window: meters, and their places are known from now on
			if !worded(l.text, false) {
				hoverSelfLocked(l.box, true)
			}
		}
		return "", nil, false, true, false
	}
	name = typeFit(lines[0].text)
	if len(lines) > 1 {
		if more := typeFit(lines[1].text); more != "" {
			name += " - " + more
		}
	}
	// A name is words. Figures with a letter or two among them are a reading - a meter, a clock, a count, where the
	// pointer is - and a reading goes on changing by itself; so, most of the time, does print that comes up on a
	// picture: and there a figure in it is enough.
	if !worded(name, a.pic) {
		if foot {
			hoverSelfLocked(lines[0].box, true) // and at the foot of the window, that is a place to know
		}
		return "", nil, false, true, false
	}
	if len(name) > overlayLong {
		name = strings.TrimSpace(name[:overlayLong-2]) + ".."
	}
	return name, lines, false, true, foot
}

// Whether a line of print is words: two letters at the least, and no more figures than letters - or, where it is to
// be nothing but words, no figure at all.
func worded(s string, strict bool) bool {
	letters, figures := 0, 0
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
			figures++
		case r >= 'A' && r <= 'Z', r >= 'a' && r <= 'z', r > 127:
			letters++
		}
	}
	return letters >= 2 && figures <= letters && (!strict || figures == 0)
}

// How the walking stands, for the page: "" off; "names", it wants the names switched on; "overlay", the overlay;
// "go", a round is on - with how many things it has been to, out of how many; "hand", a hand has been at the mouse or
// the keys and it is waiting for them to be let be; "spent", nothing on the screen is left to try; "wait", anything
// else - a recording, a reading not in yet, the marks being shown between two rounds.
func hoverStateLocked(now time.Time) (string, int, int) {
	h := &hover
	switch {
	case !h.on:
		return "", 0, 0
	case !names.on:
		return "names", 0, 0
	case !overlay.on:
		return "overlay", 0, 0
	case h.going && h.drawn:
		return "go", h.done, h.of
	case mode == "idle" && now.Sub(h.hand) < hoverIdleLocked():
		return "hand", 0, 0
	case mode == "idle" && overlay.zf != nil && overlay.zf.id == overlay.read && len(overlay.zkeys) == len(overlay.zones) && len(names.queue) == 0 && len(hoverCandidatesLocked(now)) == 0:
		return "spent", 0, 0
	}
	return "wait", 0, 0
}

// the page is told when how the walking stands has changed
func hoverTellLocked(now time.Time) {
	s, n, of := hoverStateLocked(now)
	if t := s + " " + strconv.Itoa(n) + " " + strconv.Itoa(of) + " " + strconv.Itoa(hover.found); t != hover.told {
		hover.told = t
		touchLocked()
	}
}
