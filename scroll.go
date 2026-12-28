// How far the page went. A turn of the wheel is a number of notches; what it does to the page is up to the program under
// the cursor, to a setting of Windows, to how much page there is left and to whether the page is there yet. So the
// turn is not taken at its word: the camera is asked. When a page is scrolled, what was on the screen is still on the
// screen, a whole number of pixels higher or lower, and that number can be read off two frames. While recording it is
// kept with the turn; on a run the wheel is turned until the page has gone as far again.
//
// The measure looks at a band of the screen around the cursor, cut into strips side by side. Each row of each strip is
// boiled down to one number, the same for rows that look the same to the pixel. A row of the later frame that is not
// what stood there before, and that has one twin and only one in the earlier frame, votes for the distance between
// the two. A page that has moved gets one distance that its rows agree on. Rows that tell nothing - one flat colour,
// or the row above over again - have no vote, and neither has a row with several twins: a rule between two cards, an
// icon every card has, cannot say which of them it came from. Whatever stands still inside the band - a header that
// stays put, the next pane - does not vote, and does no harm. Neither does a film playing on the page, so long as
// there is page enough around it: its rows have no twin at all.
//
// A row is known two ways. By everything in it, to the pixel: that is how a photograph is told from the next row of
// the same photograph. And by where along it the picture changes from one pixel to the next, whatever the colours are:
// that is how a line of print is still known when the card it stands on has lit up under the cursor, or gone dark
// again, which changes every pixel of it and none of its shape. A row votes by the first where it can, and by the
// second where the first finds nothing.
//
// A distance is believed when enough rows vote for it, when they are rows of enough different kinds - one line across
// the page is not a page - when no other distance has half as many, and when they are a fair share of everything in
// the band that changed. Anything less is no measure at all, and is said to be none: a number that is wrong would
// have a run put the page in the wrong place, and no number only has it turn the wheel as it was turned.
package main

import (
	"log"
	"sync"
	"time"
)

const (
	bandStrips = 8  // the band is this many strips side by side,
	bandShare  = 4  // and takes up this share of the screen's width: a quarter, the cursor in the middle
	stripMin   = 16 // px: a strip is never narrower than this
	voteMin    = 12 // rows that have to agree on a distance before it is believed - and as many different kinds of row,
	voteLead   = 2  // by how many times they must outnumber the next best distance,
	voteShare  = 10 // and what share of the rows that changed they must be: one in this many
	edgeMin    = 3  // a row has to step at this many places along it before its shape is worth knowing it by,
	edgeFloor  = 96 // its biggest step has to be this big - of 1020, black to white -
	edgeShare  = 2  // and a step counts where it is at least one in this many of the biggest: half

	odoRest  = 300 * time.Millisecond // a page that has not moved for this long has come to rest
	odoNever = 700 * time.Millisecond // and one that has not moved at all this long after the wheel did is not going to
	odoWatch = 2 * time.Second        // while recording, a page at rest is still watched this long for the last of its way
)

// What the band looks like in one frame.
type bandSig struct {
	w, h   int      // the frame it was taken from
	x0, sw int      // the band's left edge, and how wide one strip is
	n      int      // how many strips
	hash   []uint64 // n*h: one number for each row of each strip: everything in it
	edge   []uint64 // and another: only where along it the light steps, whatever the colours. 0 where that says too little
	say    []bool   // whether the row has anything to tell rows apart by
	busy   int      // how many do
}

func bandOf(f *frame, cx int) *bandSig {
	if f == nil || f.w < stripMin || f.h <= 0 || len(f.px) < f.w*f.h*4 {
		return nil
	}
	sw := max(stripMin, f.w/bandShare/bandStrips)
	n := max(1, min(bandStrips, f.w/sw))
	x0 := max(0, min(cx-n*sw/2, f.w-n*sw))
	s := &bandSig{w: f.w, h: f.h, x0: x0, sw: sw, n: n, hash: make([]uint64, n*f.h), edge: make([]uint64, n*f.h), say: make([]bool, n*f.h)}
	step := make([]int32, sw)
	for y := 0; y < f.h; y++ {
		row := f.px[(y*f.w+x0)*4:]
		for k := 0; k < n; k++ {
			p := row[k*sw*4 : (k+1)*sw*4]
			first := uint32(p[0]) | uint32(p[1])<<8 | uint32(p[2])<<16
			h, flat := uint64(14695981039346656037), true
			was, top := int32(p[0])+2*int32(p[1])+int32(p[2]), int32(0) // how light the pixel before was; the biggest step along the row
			for i := 0; i < len(p); i += 4 {
				v := uint32(p[i]) | uint32(p[i+1])<<8 | uint32(p[i+2])<<16 // blue, green, red: the fourth byte is nothing to see
				h = (h ^ uint64(v)) * 1099511628211
				flat = flat && v == first
				l := int32(p[i]) + 2*int32(p[i+1]) + int32(p[i+2])
				d := l - was
				if d < 0 {
					d = -d
				}
				step[i/4], was = d, l
				if d > top {
					top = d
				}
			}
			i := k*f.h + y
			s.hash[i] = h
			if top >= edgeFloor { // the row's shape: where along it the light steps by a good part of its biggest step
				e, edges := uint64(14695981039346656037), 0
				for x, d := range step[:sw] {
					if d*edgeShare >= top {
						e = (e ^ uint64(x)) * 1099511628211
						edges++
					}
				}
				if edges >= edgeMin && edges*2 < sw { // a row that steps at every other pixel is grain, not shape
					s.edge[i] = e | 1
				}
			}
			if !flat && (y == 0 || s.hash[i-1] != h) {
				s.say[i] = true
				s.busy++
			}
		}
	}
	return s
}

type look int

const (
	lookBlank look = iota // there is nothing in the band to go by
	lookSame              // the band stands as it stood
	lookMoved             // it has moved, this far
	lookLost              // it has changed, and not by moving
)

// How far the band of frame a has gone in frame b: a minus sign is up the screen, which is down the page. Where it has
// moved, the rows of b that came along are handed back too: they are the page, as against whatever stands still
// around it or plays on inside it. why, where one is given, is filled with the numbers behind the answer, for whoever
// is testing the measure: the best distance, its votes, the next best's, how many rows could have voted for it, how
// many kinds of row did, and how many rows changed in all.
func bandMove(a, b *bandSig, why *[6]int) (int, look, []bool) {
	if a == nil || b == nil || a.w != b.w || a.h != b.h || a.x0 != b.x0 || a.sw != b.sw {
		return 0, lookLost, nil
	}
	h := a.h
	if a.busy < voteMin && b.busy < voteMin {
		return 0, lookBlank, nil
	}
	votes := make([]int32, 2*h+1)
	changed := make([]int32, h) // rows of b that are not what stood there in a, strip by strip
	total := 0
	type vote struct {
		by   int32
		at   int32 // which row of b, strip and all
		kind uint64
	}
	var cast []vote
	// the earlier frame's rows by what they look like, each to the row it stands in: -1 where more than one looks like that
	index := func(key []uint64, ok func(int) bool) map[uint64]int32 {
		m := make(map[uint64]int32, h)
		for y := 0; y < h; y++ {
			if ok(y) {
				if _, more := m[key[y]]; more {
					m[key[y]] = -1
				} else {
					m[key[y]] = int32(y)
				}
			}
		}
		return m
	}
	for k := 0; k < a.n; k++ {
		ah, bh := a.hash[k*h:(k+1)*h], b.hash[k*h:(k+1)*h]
		ae, be := a.edge[k*h:(k+1)*h], b.edge[k*h:(k+1)*h]
		as, bs := a.say[k*h:(k+1)*h], b.say[k*h:(k+1)*h]
		var whole, shape map[uint64]int32
		for y := 0; y < h; y++ {
			if !bs[y] || ah[y] == bh[y] {
				continue
			}
			changed[y]++
			total++
			if whole == nil { // made only when a row asks
				whole = index(ah, func(y int) bool { return as[y] })
			}
			y2, ok := whole[bh[y]]
			kind := bh[y]
			if !ok && be[y] != 0 { // nothing looks like it to the pixel: is there a row of the same shape?
				if shape == nil {
					shape = index(ae, func(y int) bool { return as[y] && ae[y] != 0 })
				}
				y2, ok = shape[be[y]]
				kind = be[y]
			}
			if ok && y2 >= 0 {
				votes[y-int(y2)+h]++
				cast = append(cast, vote{int32(y - int(y2)), int32(k*h + y), kind})
			}
		}
	}
	best, v1 := 0, int32(0)
	for s, v := range votes {
		if v > v1 {
			best, v1 = s-h, v
		}
	}
	if why != nil {
		*why = [6]int{best, int(v1), 0, 0, 0, total}
	}
	if v1 >= voteMin {
		v2 := int32(0)
		for s, v := range votes {
			if d := s - h - best; (d > 1 || d < -1) && v > v2 {
				v2 = v
			}
		}
		could := int32(0) // the changed rows that would have a twin if the whole band had gone that far
		for y := max(0, best); y < min(h, h+best); y++ {
			could += changed[y]
		}
		kinds := map[uint64]bool{} // how many different rows are among the voters
		came := make([]bool, len(b.say))
		for _, c := range cast {
			if int(c.by) == best {
				kinds[c.kind] = true
				came[c.at] = true
			}
		}
		if why != nil {
			*why = [6]int{best, int(v1), int(v2), int(could), len(kinds), total}
		}
		if v1 >= voteLead*v2 && v1*voteShare >= could && len(kinds) >= voteMin {
			if best == 0 { // the rows are where they were, in other colours: the page has not moved
				return 0, lookSame, nil
			}
			return best, lookMoved, came
		}
	}
	if b.busy >= voteMin && total*10 <= b.busy {
		return 0, lookSame, nil
	}
	return 0, lookLost, nil
}

// The rows that came along when the page last moved: do enough of them still stand where they stood? Then the page has
// not moved since, whatever else in the band has changed - a film playing on it, a picture that has just arrived.
func bandStands(a, b *bandSig, came []bool) bool {
	if a == nil || b == nil || len(came) != len(a.hash) || len(b.hash) != len(a.hash) {
		return false
	}
	all, still := 0, 0
	for i, c := range came {
		if c {
			all++
			if a.hash[i] == b.hash[i] || a.edge[i] != 0 && a.edge[i] == b.edge[i] {
				still++
			}
		}
	}
	return still >= voteMin && still*5 >= all
}

/* ---- the odometer: the measure, kept running from frame to frame. It is set going at a point with the frame that
   was on the screen before the wheel turned, and is handed every frame the camera takes after that. A frame that
   cannot be read as a move is passed over: the page may be halfway through drawing itself, and the next frame is
   held against the last one that could be read. ---- */

var odo struct {
	sync.Mutex
	on     bool
	x      int
	owner  int       // while recording, the step the distance belongs to
	ref    *frame    // the last frame the page was found in
	sig    *bandSig  // and its band,
	came   []bool    // and which rows of that band came along when the page last moved
	seen   int64     // the last frame looked at
	moved  int       // how far the page has gone since it was set going: minus is up the screen
	lost   bool      // the last look could not be read as a move
	blank  bool      // and there was nothing in the band to go by
	any    bool      // the page has moved at all
	armed  time.Time // when it was set going, or the wheel last turned
	stir   time.Time // when the page was last seen to move
	looks  int       // how many frames have been looked at
	rested bool      // it has been found at rest, and said so
}

var odoQ = make(chan *frame, 1)

// The measure is new, and a recorder that falls over is worse than one that does not measure. Should the measure ever
// fail outright on a frame - it has not, on anything it has been shown - it is switched off until the program is next
// started, and says so once: turns are then recorded and played as they were before there was a measure.
var odoOff bool

func odoGuard(where string) {
	if r := recover(); r != nil {
		log.Printf("the measure of how far a page goes failed (%s): %v - it is off until the program is started again", where, r)
		odo.Lock()
		odoOff, odo.on, odo.ref, odo.sig, odo.came = true, false, nil, nil, nil
		odo.Unlock()
	}
}

// the band of a frame and how far it has gone since another, with nothing that goes wrong in there getting out
func bandLook(ref *bandSig, f *frame, x int, came []bool) (sig *bandSig, by int, how look, with []bool) {
	defer odoGuard("a look")
	how = lookLost
	sig = bandOf(f, x)
	by, how, with = bandMove(ref, sig, nil)
	if how == lookLost && bandStands(ref, sig, came) {
		how = lookSame
	}
	return
}

// Set the odometer going at x with f as the screen before the turn, counting on from base. With the odometer already
// going over the same band, nothing is lost: it carries on from the frame it last read.
func odoArm(f *frame, x, owner, base int) {
	defer odoGuard("setting out")
	odo.Lock()
	defer odo.Unlock()
	if odoOff {
		return
	}
	if odo.on && odo.ref != nil {
		f = odo.ref
	}
	sig := bandOf(f, x)
	odo.on, odo.x, odo.owner, odo.ref, odo.sig, odo.came = sig != nil, x, owner, f, sig, nil
	odo.moved, odo.lost, odo.blank, odo.any, odo.looks, odo.rested = base, false, false, false, 0, false
	odo.armed, odo.stir = time.Now(), time.Time{}
	if f != nil {
		odo.seen = f.id
	}
}

// the wheel has turned again: the page is given its time to answer afresh
func odoNudge() {
	odo.Lock()
	odo.armed, odo.rested = time.Now(), false
	odo.Unlock()
}

func odoStop() {
	odo.Lock()
	odo.on, odo.ref, odo.sig, odo.came = false, nil, nil, nil
	odo.Unlock()
}

// The camera hands over a frame. Only the newest matters: one the odometer has not got round to is dropped for it.
func odoFeed(f *frame) {
	odo.Lock()
	on := odo.on
	odo.Unlock()
	if !on || f == nil {
		return
	}
	for {
		select {
		case odoQ <- f:
			return
		default:
			select {
			case <-odoQ:
			default:
			}
		}
	}
}

func odoLook(f *frame) {
	odo.Lock()
	if !odo.on || f.id <= odo.seen {
		odo.Unlock()
		return
	}
	ref, x, came := odo.sig, odo.x, odo.came
	odo.Unlock()
	sig, by, how, with := bandLook(ref, f, x, came)
	odo.Lock()
	defer odo.Unlock()
	if !odo.on || odo.sig != ref { // set going afresh in the meantime: this look was at the old band
		return
	}
	odo.seen = f.id
	odo.looks++
	switch how {
	case lookMoved:
		odo.moved += by
		odo.ref, odo.sig, odo.came, odo.lost, odo.blank = f, sig, with, false, false
		if by != 0 {
			odo.any, odo.stir, odo.rested = true, f.at, false
		}
	case lookSame:
		odo.lost, odo.blank = false, false
	case lookBlank:
		odo.blank = true
	case lookLost:
		if odo.rested { // it had come to rest, and now the screen is something else: there is no more to learn here
			odo.on, odo.ref, odo.sig, odo.came = false, nil, nil, nil
			return
		}
		odo.lost = true
	}
}

// the page has been found at rest, and its distance written down
func odoRested() {
	odo.Lock()
	odo.rested = true
	odo.Unlock()
}

// What the odometer has to say: how far, whether that can be believed, and whether the page is at rest - it has not
// moved for a while, and the camera has looked at the screen since the wheel last turned.
type odoWord struct {
	On, Sure, Rest, Any bool
	Seen                bool // the camera has looked since the wheel last turned, and the odometer at what it saw
	Moved               int
	Owner               int
	Idle                time.Duration // how long since the page moved - or, if it never has, since the wheel last did
}

func odoSay(camLooked time.Time, newest int64) odoWord {
	odo.Lock()
	defer odo.Unlock()
	w := odoWord{On: odo.on, Moved: odo.moved, Owner: odo.owner, Any: odo.any}
	if !odo.on {
		return w
	}
	w.Sure = !odo.lost && !(odo.blank && !odo.any)
	now := time.Now()
	caught := odo.seen >= newest && camLooked.After(odo.armed.Add(camPeriod))
	w.Seen = caught
	w.Idle = now.Sub(odo.armed)
	if odo.any && odo.stir.After(odo.armed) {
		w.Idle = now.Sub(odo.stir)
	}
	switch {
	case !caught:
	case odo.any:
		w.Rest = now.Sub(odo.stir) >= odoRest && now.Sub(odo.armed) >= odoRest
	default:
		w.Rest = now.Sub(odo.armed) >= odoNever
	}
	return w
}
