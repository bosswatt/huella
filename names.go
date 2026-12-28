// names.go - what the software itself calls the things on the screen.
//
// A program tells Windows what its buttons are called - it is what a screen reader reads out, and what the small label
// says that comes up when the mouse rests on one. A picture of a pencil says nothing to the reader; Windows, asked what
// stands at that point of the screen, says "Pencil". The overlay prints that beside the number.
//
// Only the zones with no print of their own are asked after: a button that has its name written on it has said it
// already. The asking is the platform side's (nameAt), and it can be slow - it goes to another program and back - so it
// is done apart from everything else, one zone at a time, and nothing waits for it: a reading is laid out with the names
// that are known, and laid out once more when the rest have come in. What is answered is kept by what the zone looks
// like - its box and the pixels in it - so that a thing seen before has its name at once.
//
// A name is taken only where the thing Windows names is about the size of the zone. The name of something much larger -
// the window, the page - is not the zone's name.
package main

import (
	"log"
	"strings"
	"time"
)

// What the platform side says stands at a point of the screen.
type named struct {
	Name string // what it is called,
	Keys string // the keys that work it, where it has any,
	Rect [4]int // where it lies: x, y, wide, high
	Role int    // and what kind of thing it is, as Windows numbers the kinds: 43 a button, 10 the inside of a window
}

// The kinds of thing that hold other things: a window, a pane, a tool bar, a list. Where the point of a zone turns out
// to lie on nothing nearer than one of these, its name is the name of the place the zone is in - not the zone's.
var nameHolds = map[int]bool{1: true, 2: true, 3: true, 9: true, 14: true, 15: true, 16: true, 18: true, 20: true, 22: true, 23: true, 24: true, 33: true, 35: true, 60: true}

// A zone as it looks: where it is, what kind it is, and a number made of its pixels. The same again, and it is the
// same thing.
type nameKey struct {
	box  [4]int
	kind string // "" for a zone that is not asked after
	hash uint64
}

type nameAsk struct {
	key  nameKey
	x, y int
}

var names = struct {
	on    bool                // the user wants them
	known map[nameKey]nameVal // what has been answered: "" where there was no name to be had
	asked map[nameKey]bool    // asked after, and not answered yet
	queue []nameAsk           // still to ask
	wake  chan struct{}       // there is something to ask
	late  bool                // an answer has come in that the marks on the screen were laid out without
	err   string              // why there are no names to be had, when the platform side cannot get them
	asks  int                 // how many times the platform side has been asked
	going bool                // the asker has been started
}{on: true, known: map[nameKey]nameVal{}, asked: map[nameKey]bool{}, wake: make(chan struct{}, 1)}

// An answer, and when it was given. A name is kept; "no name" is believed only for a while - a program that has just
// started, or a browser that builds its list of what is on the page only once somebody has asked for it, says nothing
// the first time and knows better the next.
type nameVal struct {
	name string
	at   time.Time
}

const (
	nameMost  = 6000             // answers kept: more, and the oldest go with all the rest
	nameQueue = 400              // zones of one reading that are asked after: a screen of thousands of pictures is not asked through
	nameAgain = 10 * time.Second // a thing that had no name is asked after again when it is read this long after
)

// The zones of a reading that are to be asked after, each with what it looks like in the frame it was read from. Done
// with nothing held up: it reads the pixels of every such zone.
func nameKeys(zs []overlayZone, f *frame) []nameKey {
	keys := make([]nameKey, len(zs))
	for i, z := range zs {
		b := z.B
		if z.S != 0 || b[0] < 0 || b[1] < 0 || b[2] >= f.w || b[3] >= f.h || b[2]-b[0] < 3 || b[3]-b[1] < 3 || b[2]-b[0] >= f.w/2 || b[3]-b[1] >= f.h/2 {
			continue // it has print of its own - or it is too small to be anything, or so large that it is no one thing
		}
		keys[i] = nameKey{b, z.T, nameHash(f, b)}
	}
	return keys
}

// The number made of the pixels of one part of a frame: all of them, or - of a large part - a sample.
func nameHash(f *frame, b [4]int) uint64 {
	if b[0] < 0 || b[1] < 0 || b[2] >= f.w || b[3] >= f.h {
		return 0
	}
	h := uint64(14695981039346656037)
	sx, sy := (b[2]-b[0])/48+1, (b[3]-b[1])/48+1
	for y := b[1]; y <= b[3]; y += sy {
		for x := b[0]; x <= b[2]; x += sx {
			o := (y*f.w + x) * 4
			h = (h ^ uint64(f.px[o]) ^ uint64(f.px[o+1])<<8 ^ uint64(f.px[o+2])<<16) * 1099511628211
		}
	}
	return h
}

// Each zone is given the name that is known for it.
func nameResolveLocked(zs []overlayZone, keys []nameKey, looks []hoverLook) {
	now := time.Now()
	for i := range zs {
		zs[i].name = nameOfLocked(zs[i], keys[i], looks, i, now)
	}
}

// The name of one zone: what is known for a thing that looks just like this - or, failing that, what was read under the
// pointer in this place off a thing that looks all but like it, while nothing has been pressed since.
func nameOfLocked(z overlayZone, k nameKey, looks []hoverLook, i int, now time.Time) string {
	if k.kind == "" || !names.on {
		return ""
	}
	if v := names.known[k]; v.name != "" || i >= len(looks) {
		return v.name
	}
	return hoverKeptLocked(z, looks[i], now)
}

// A reading has been laid out and is on its way to the screen: now every zone of it whose name is not known is put
// down to be asked after; so is one that had no name when it was last asked after, if that is a while ago. What was
// waiting from an earlier reading and is not in this one is not asked: that screen has gone.
//
// This comes after the reading is in place, not before. The asker is quick - it may have its answers before a slow
// laying-out is done - and what it does with them is lay the reading out again: there has to be one.
func nameAskLocked(zs []overlayZone, keys []nameKey, looks []hoverLook) {
	var queue []nameAsk
	now := time.Now()
	for i := range zs {
		k := keys[i]
		if k.kind == "" || !names.on {
			continue
		}
		v, ok := names.known[k]
		if nameOfLocked(zs[i], k, looks, i, now) != zs[i].name {
			names.late = true // answered while this reading was being laid out: it was laid out without
		}
		if len(queue) < nameQueue && (!ok || v.name == "" && now.Sub(v.at) > nameAgain) {
			queue = append(queue, nameAsk{k, zs[i].P[0], zs[i].P[1]})
		}
	}
	names.queue, names.asked = queue, make(map[nameKey]bool, len(queue))
	for _, a := range queue {
		names.asked[a.key] = true
	}
	if len(queue) > 0 || names.late {
		if !names.going {
			names.going = true
			go nameLoop()
		}
		select {
		case names.wake <- struct{}{}:
		default:
		}
	}
}

// The asker: one zone at a time, for as long as the program runs. When there is nothing left to ask and something has
// been learnt, what is on the screen is laid out again with it.
func nameLoop() {
	for {
		mu.Lock()
		if len(names.queue) == 0 {
			again := names.late
			names.late = false
			mu.Unlock()
			if again {
				overlayRelayout(false)
				continue
			}
			<-names.wake
			continue
		}
		a := names.queue[0]
		names.queue = names.queue[1:]
		on, dpi := names.on && overlay.on, overlay.dpi
		mu.Unlock()
		if !on {
			continue
		}
		got, err := nameAt(a.x, a.y)
		mu.Lock()
		names.asks++
		why := ""
		if err != nil {
			why = err.Error()
		}
		if why != names.err {
			if names.err = why; why != "" {
				log.Printf("  overlay: no names to be had: %s", why)
			}
			touchLocked()
		}
		if names.asked[a.key] { // still wanted: the screen it was asked for has not gone meanwhile
			delete(names.asked, a.key)
			if len(names.known) >= nameMost {
				names.known = map[nameKey]nameVal{}
			}
			if err == nil { // what was not answered is not kept as nameless: it is asked after again when it is next read
				name := nameFor(a.key.box, got, dpi)
				if name != names.known[a.key].name {
					names.late = true
				}
				names.known[a.key] = nameVal{name, time.Now()}
			}
		}
		mu.Unlock()
	}
}

// The name a zone is given, of what the platform side found at its point: none, where what was found is no name, or is
// a thing that holds other things, or is much larger than the zone, or lies somewhere else.
func nameFor(box [4]int, n named, dpi int) string {
	name := n.Name
	if i := strings.IndexAny(name, "\r\n"); i >= 0 {
		name = name[:i] // a name of more than one line: its first
	}
	name = typeFit(name)
	zw, zh, room := box[2]-box[0]+1, box[3]-box[1]+1, 32*max(dpi, 96)/96
	cx, cy := (box[0]+box[2])/2, (box[1]+box[3])/2
	mw, mh := 3*zw+room, 3*zh+room // as large as the thing named may be, and the name still be the zone's
	if n.Role == 10 {
		// "The inside of a window": what Windows says of a part that tells it no more about itself - a button of a
		// program's own making, and just as well the whole of a small window. Its name is taken only where it is
		// hardly larger than the zone.
		mw, mh = zw*3/2+room/2, zh*3/2+room/2
	}
	if name == "" || nameHolds[n.Role] || n.Rect[2] <= 0 || n.Rect[3] <= 0 || n.Rect[2] > mw || n.Rect[3] > mh ||
		cx < n.Rect[0] || cx >= n.Rect[0]+n.Rect[2] || cy < n.Rect[1] || cy >= n.Rect[1]+n.Rect[3] {
		return ""
	}
	if k := typeFit(n.Keys); k != "" && len(k) <= 12 && !strings.Contains(strings.ToLower(name), "("+strings.ToLower(k)+")") {
		name += " (" + k + ")"
	}
	if len(name) > overlayName {
		name = strings.TrimSpace(name[:overlayName-2]) + ".."
	}
	return name
}

// how long the platform side is given to say what stands at a point, before it is taken to have stopped
const nameWait = 1500 * time.Millisecond
