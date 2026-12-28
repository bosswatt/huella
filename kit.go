// kit.go - what the program hands a chat, what it takes back, and how that is run.
//
// Since r28 the program is worked in four moves, each a key of the halo, and none of them has a model in it.
//
// SCOPE looks one window over. It is the walk HOVER does (hover.go), asked for once: the pointer is put on each thing
// of that window that prints nothing and has no name, and what comes up is read. Nothing is drawn on the screen for it
// - the overlay does its work and shows none of it - and it ends by itself, when there is nothing left to go round.
// What it leaves is the legend: every thing of that window that has a name - the one the software gives it, the one
// that came up under the pointer, or what it prints - with the point that clicks it. The legend is read with the
// pointer put aside, where no label is up for it; then the pointer is put back where it was found. All the while it
// says by the pointer what it is doing, and at the end how it ended: done; nothing new, where the legend came out as
// it was; nothing found to name; or held up, and by what (r29).
//
// LOCK is a recording of one thing a person shows the program how to do. It is kept apart from the macro, each LOCK
// by itself, under a name its user gives it. Each click of it is held against the legend: where it fell on a thing the
// legend has, it is kept as that thing - CLICK PENCIL - and not only as the place the pencil was.
//
// The legend and the routines are one block of print on the page, with a button that copies it. That goes to a chat,
// with what is wanted. What the chat writes back is a list of commands in the same form, one to a line.
//
// LOAD takes such a list in: from the clipboard, or from a box on the page. A line that cannot be read is said, with
// its number, and nothing of the list is kept: half of what was meant is worse than none of it.
//
// SEND runs a list, or a routine. The hands do what the lines say, one after the other, as fast as the program in front
// takes them. No camera, no reading, nothing looked for: the legend has said where things are.
//
// The commands:
//
//	CLICK PENCIL                 the left button on a thing of the legend - or CLICK 640,400 on a point of the screen
//	RCLICK, MCLICK, DCLICK       the right button, the wheel pressed down, the left button twice
//	DRAG 380,300 1500,300        the left button down at the first point, across to each of the others, and up
//	MOVE 640,400                 the pointer put there, and nothing pressed
//	TYPE "what is to be typed"
//	KEY ENTER                    one key, or one under others: KEY CTRL+Z, KEY CTRL+SHIFT+S; KEY BACKSPACE x5
//	WHEEL 640,400 -3             the wheel turned over a point: three notches toward the user - down the page
//	WAIT 500                     that many thousandths of a second with nothing done
//	PACE 30                      from here on, that long between one command and the next
//	SHIFT+DRAG, CTRL+CLICK       any of the first five with Shift, Ctrl, Alt or Win held
//	DO "the name of a routine"   every command of that routine, here
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	kitFile       = "huella-kit.json"
	kitLegendMost = 400  // things a legend holds
	listMost      = 24   // routines kept, and lists
	cmdMost       = 5000 // commands to a list
	nameLong      = 40   // letters of a routine's name
	idLong        = 32   // and of a thing's, as a command writes it

	scopeFade  = 600 * time.Millisecond  // the pointer has been where it is this long - a label takes a moment to go - before the screen is read for what it is without one
	scopeLong  = 6 * time.Second         // nothing left to go round for this long, and the walk has not got round to saying so: it is held up, and ended for that
	scopeDeaf  = 12 * time.Second        // no reading in this long: the page is not reading - its tab is shut, or asleep
	scopeMost  = 5 * time.Minute         // and no SCOPE goes on longer than this
	scopeIdle  = 500 * time.Millisecond  // SCOPE was asked for: the hands need only have been off this long, not HOVER's two and a half seconds
	scopeSlow  = 2500 * time.Millisecond // no reading yet after this long: it says so, and what may be the matter
	scopeHeld  = 4 * time.Second         // nothing has moved on for this long, with no round on: it says what it is waiting for
	scopeStall = 45 * time.Second        // and for this long: it gives up, and says what it was waiting for
	scopeShow  = 250 * time.Millisecond  // and between two rounds there are no marks to show: this long, and on
	scopeParks = 3                       // times the pointer is put somewhere else at the end, for lying on something after all

	sendPace   = 20 * time.Millisecond // between one command and the next,
	sendSettle = 80 * time.Millisecond // and this much more after a click on a thing of the legend: a button may open something
	sendLead   = 10 * time.Millisecond // the pointer is where a press is to fall this long before the press
	sendPress  = 14 * time.Millisecond // a button, or a key, is down this long
	sendGrip   = 24 * time.Millisecond // a button that is to drag is down this long before the pointer moves off
	sendGlide  = 2 * time.Millisecond  // between two moves of a drag,
	sendStride = 12                    // each of about this many pixels
	sendFocus  = 80 * time.Millisecond // a key goes down no sooner than this after the pointer was put somewhere: see sendDo
)

// A thing of the legend.
type legendEntry struct {
	Name string `json:"name"` // as a command writes it: FILL_WITH_COLOR
	Says string `json:"says"` // as the software has it: Fill with color
	X    int    `json:"x"`    // the point that clicks it
	Y    int    `json:"y"`
	Box  [4]int `json:"box"` // left, top, right, bottom
	Kind string `json:"kind"`
}

// One command.
type Cmd struct {
	Op   string   `json:"op"`
	Mods []string `json:"mods,omitempty"` // the modifier keys it is done under: win, ctrl, alt, shift
	Name string   `json:"name,omitempty"` // the thing of the legend it is aimed at, where it is aimed at one
	Pts  [][2]int `json:"pts,omitempty"`  // where: one point, or - a drag - the way it goes
	Text string   `json:"text,omitempty"` // TYPE: what; KEY: which key, by its name
	VK   int      `json:"vk,omitempty"`   // KEY: the key
	N    int      `json:"n,omitempty"`    // KEY: how many times; WHEEL: how many notches; WAIT, PACE: how many ms
}

// A list of commands with a name: a routine a person showed (From "lock"), or a list a chat wrote (From "load").
type cmdList struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	From string `json:"from"`
	At   string `json:"at"`
	Cmds []Cmd  `json:"cmds"`
}

var kit = struct {
	legend   []legendEntry
	screen   [2]int // the screen the legend was made on,
	win      [4]int // the window - x, y, wide, high -
	title    string // and what that window was called
	scopeAt  string // and when
	routines []*cmdList
	lists    []*cmdList
	nextID   int
	said     string   // what LOAD last had to say,
	errs     []string // and the lines it could not read
}{nextID: 1}

// SCOPE, while it is on.
var scope struct {
	on     bool
	arming bool      // asked for on the page: it begins when the wait is over, in the window that is in front then
	began  time.Time // when
	spent  time.Time // since when there has been nothing left to go round
	read   bool      // a reading has come in since it began
	win    [4]int    // the window it was asked for in: x, y, wide, high - all zero for the whole screen
	title  string
	msg    string    // how the last one ended
	parked bool      // it has just put the pointer aside: nothing is gone by until the screen has been read as it stands with it there
	homed  bool      // it has found the pointer once, and knows where to put it back
	parks  int       // how many times it has put the pointer somewhere else at the end
	rounds int       // rounds it has gone: none, and there was nothing to go round
	last   bool      // the walker has found nothing left to go round, and the last reading is being waited for
	step   [9]int    // how far it had got when last looked at - Windows still answering for names counts as getting on -
	stepAt time.Time // and since when it has been no further: a SCOPE that is held up says what by
	heldBy string    // what it was waiting for when it gave up waiting
	found0 int       // how many names the walk had learnt when it began (hover.found): what it has since is this SCOPE's
	said   struct {
		text string
		col  [3]byte
		at   time.Time
	} // what it last said it was doing, and when that was worked out: it is asked many times a second, and worked out ten
	told  string // what the page was last told it is doing: the page is told again each time that is something else
	clean struct {
		ok    bool
		zones []overlayZone
		keys  []nameKey
		looks []hoverLook
		w, h  int
	} // the newest reading taken with the pointer aside: what the legend is made of
	was struct {
		overlay, hover, names bool
		legend                int
	} // how the overlay stood before, and stands again after
}

// LOCK, while it is on: a recording whose steps are not the macro's.
var lock struct {
	on   bool
	from int // how many steps the macro had when it began: what comes after is the routine's
}

// SEND, while it is on.
var send struct {
	on   bool
	tok  int
	list *cmdList
	i    int
	told time.Time
}

/* ---------------------------------------------------------------- names ---------------------------------------------------------------- */

var kitRound = regexp.MustCompile(`\([^)]*\)`)

// A name as a command writes it: capitals and figures, one line between words, and nothing else. What stands in
// brackets - the keys that work the thing - is no part of it: "Paste (Ctrl+V)" is PASTE.
func kitName(s string) string {
	if t := strings.TrimSpace(kitRound.ReplaceAllString(s, " ")); t != "" {
		s = t
	}
	b := make([]byte, 0, len(s))
	for _, r := range strings.ToUpper(s) {
		switch {
		case r >= 'A' && r <= 'Z' || r >= '0' && r <= '9':
			b = append(b, byte(r))
		case len(b) > 0 && b[len(b)-1] != '_':
			b = append(b, '_')
		}
		if len(b) >= idLong {
			break
		}
	}
	return strings.Trim(string(b), "_")
}

// The thing of the legend a point falls on: the smallest that holds it, with a hair to spare.
func legendAtLocked(x, y int) *legendEntry {
	var best *legendEntry
	area := 0
	for i := range kit.legend {
		e := &kit.legend[i]
		if x < e.Box[0]-2 || x > e.Box[2]+2 || y < e.Box[1]-2 || y > e.Box[3]+2 {
			continue
		}
		if a := (e.Box[2] - e.Box[0] + 1) * (e.Box[3] - e.Box[1] + 1); best == nil || a < area {
			best, area = e, a
		}
	}
	return best
}

func legendNamedLocked(name string) *legendEntry {
	for i := range kit.legend {
		if kit.legend[i].Name == name {
			return &kit.legend[i]
		}
	}
	return nil
}

func kitListLocked(id int) *cmdList {
	for _, l := range kit.lists {
		if l.ID == id {
			return l
		}
	}
	for _, l := range kit.routines {
		if l.ID == id {
			return l
		}
	}
	return nil
}

// What can be sent, in the order the halo offers it: the lists a chat wrote, the newest first, and then the routines,
// the newest first.
func kitOfferLocked() []*cmdList {
	var out []*cmdList
	for i := len(kit.lists) - 1; i >= 0; i-- {
		out = append(out, kit.lists[i])
	}
	for i := len(kit.routines) - 1; i >= 0; i-- {
		out = append(out, kit.routines[i])
	}
	return out
}

/* ---------------------------------------------------------------- a command, written and read ---------------------------------------------------------------- */

func ptText(p [2]int) string { return strconv.Itoa(p[0]) + "," + strconv.Itoa(p[1]) }

// One command as one line. A click on a thing of the legend is written by that thing's name alone - the legend has
// the place - unless the legend no longer has it there: then the place is written after the name.
func cmdTextLocked(c *Cmd) string {
	pre := ""
	for _, m := range c.Mods {
		pre += strings.ToUpper(m) + "+"
	}
	switch c.Op {
	case "CLICK", "RCLICK", "MCLICK", "DCLICK", "MOVE":
		if len(c.Pts) == 0 {
			return ""
		}
		if c.Name != "" {
			if e := legendNamedLocked(c.Name); e != nil && e.X == c.Pts[0][0] && e.Y == c.Pts[0][1] {
				return pre + c.Op + " " + c.Name
			}
			return pre + c.Op + " " + c.Name + " " + ptText(c.Pts[0])
		}
		return pre + c.Op + " " + ptText(c.Pts[0])
	case "DRAG":
		s := pre + "DRAG"
		for _, p := range c.Pts {
			s += " " + ptText(p)
		}
		return s
	case "TYPE":
		return "TYPE " + strconv.Quote(c.Text)
	case "KEY":
		s := "KEY " + pre + c.Text
		if c.N > 1 {
			s += " x" + strconv.Itoa(c.N)
		}
		return s
	case "WHEEL":
		if len(c.Pts) == 0 {
			return ""
		}
		return pre + "WHEEL " + ptText(c.Pts[0]) + " " + strconv.Itoa(c.N)
	case "WAIT", "PACE":
		return c.Op + " " + strconv.Itoa(c.N)
	}
	return ""
}

// What the block says of the form a list is written in, to whoever is asked to write one: a chat has nothing else to go
// by. Up to r29 it was one line, and named neither LIST and END, nor PACE, nor DO; a chat that had only the block could
// not know they were there. Every line begins with a #, so the block is still read back as it stands.
const kitHint = `# a list for SEND is written like this: LIST "a name for it", then one command to a line, then END. One list may follow another.
# CLICK name | CLICK x,y | RCLICK | MCLICK | DCLICK | DRAG x,y x,y ... | MOVE x,y | TYPE "text" | KEY ENTER | KEY CTRL+Z | WHEEL x,y notches
# WAIT ms | PACE ms - that long between two commands, from there on | DO "the name of a routine below" - every command of it, there
# a name is one of the legend's, spelled as the legend has it; x,y is a point of this screen. SHIFT+, CTRL+ or ALT+ before a click or a drag holds that key for it.
# a list is sent blind and fast: nothing is looked at between one command and the next. A line that begins with # is a remark.
`

// The block the page shows and copies: the legend, and every routine. It is written in the form LOAD reads, so the
// routines are also the pattern for whatever writes a list back.
func kitTextLocked() string {
	var b strings.Builder
	fmt.Fprintf(&b, "HUELLA %s", rev)
	if kit.screen[0] > 0 {
		fmt.Fprintf(&b, " · SCREEN %dx%d", kit.screen[0], kit.screen[1])
	}
	if kit.title != "" {
		fmt.Fprintf(&b, " · WINDOW %q", kit.title)
		if w := kit.win; w[2] > 0 {
			fmt.Fprintf(&b, " %dx%d AT %d,%d", w[2], w[3], w[0], w[1])
		}
	}
	b.WriteString("\n" + kitHint)
	b.WriteString("\nLEGEND\n")
	if len(kit.legend) == 0 {
		b.WriteString("# none yet: SCOPE makes it\n")
	} else {
		b.WriteString("# name, the point that clicks it, what kind of thing it is\n")
	}
	wide := 0
	for _, e := range kit.legend {
		wide = max(wide, len(e.Name))
	}
	for _, e := range kit.legend {
		fmt.Fprintf(&b, "%-*s %-9s %s\n", wide, e.Name, ptText([2]int{e.X, e.Y}), e.Kind)
	}
	for _, l := range kit.routines {
		fmt.Fprintf(&b, "\nROUTINE %q\n", l.Name)
		for i := range l.Cmds {
			b.WriteString(cmdTextLocked(&l.Cmds[i]))
			b.WriteByte('\n')
		}
		b.WriteString("END\n")
	}
	if len(kit.routines) == 0 {
		b.WriteString("\n# no routines yet: LOCK makes one\n")
	}
	return b.String()
}

var (
	kitVerbs = map[string]string{
		"CLICK": "CLICK", "LCLICK": "CLICK", "LEFTCLICK": "CLICK", "LEFT_CLICK": "CLICK", "TAP": "CLICK",
		"RCLICK": "RCLICK", "RIGHTCLICK": "RCLICK", "RIGHT_CLICK": "RCLICK",
		"MCLICK": "MCLICK", "MIDDLECLICK": "MCLICK", "MIDDLE_CLICK": "MCLICK",
		"DCLICK": "DCLICK", "DBLCLICK": "DCLICK", "DOUBLECLICK": "DCLICK", "DOUBLE_CLICK": "DCLICK",
		"DRAG": "DRAG", "MOVE": "MOVE", "HOVER": "MOVE", "TYPE": "TYPE", "KEY": "KEY", "PRESS": "KEY",
		"WHEEL": "WHEEL", "SCROLL": "WHEEL", "WAIT": "WAIT", "SLEEP": "WAIT", "PAUSE": "WAIT", "PACE": "PACE",
		"DO": "DO", "RUN": "DO", "CALL": "DO",
	}
	kitModNames = map[string]string{"SHIFT": "shift", "CTRL": "ctrl", "CONTROL": "ctrl", "ALT": "alt", "WIN": "win", "WINDOWS": "win"}
	kitFill     = map[string]bool{"AT": true, "TO": true, "FROM": true, "ON": true, "THEN": true, "->": true, "=>": true, "→": true, "-": true, ":": true, "THROUGH": true, "VIA": true}
	kitMark     = regexp.MustCompile(`^(?:[-*•>]+|\d{1,4}[.):])\s+`)
	kitPoint    = regexp.MustCompile(`^\(?\s*(-?\d{1,5})\s*,\s*(-?\d{1,5})\s*\)?`)
	kitTimes    = regexp.MustCompile(`(?i)\s*(?:x|×|\*)\s*(\d{1,3})\s*$`)
	kitInt      = regexp.MustCompile(`-?\d+`)
	kitAnyPoint = regexp.MustCompile(`\d{1,5}\s*,\s*\d{1,5}`)
	kitKeys     = func() map[string]int { // a key by its name, as keyName writes it and as people do
		m := map[string]int{"RETURN": 0x0D, "ESCAPE": 0x1B, "DEL": 0x2E, "INS": 0x2D, "PGUP": 0x21, "PGDN": 0x22, "PAGEUP": 0x21, "PAGEDOWN": 0x22,
			"SPACEBAR": 0x20, "PLUS": 0xBB, "MINUS": 0xBD, "COMMA": 0xBC, "PERIOD": 0xBE, "SLASH": 0xBF, "CONTROL": 0xA2, "WINDOWS": 0x5B}
		squash := func(s string) string {
			return strings.NewReplacer(" ", "", "_", "", "-", "").Replace(strings.ToUpper(s))
		}
		for vk := 0x08; vk <= 0xFE; vk++ {
			n := keyName(vk)
			if strings.HasPrefix(n, "VK ") {
				continue
			}
			if _, have := m[squash(n)]; !have && squash(n) != "" {
				m[squash(n)] = vk
			}
		}
		var printing []int // and by what it prints: KEY CTRL+- . Where two keys print the same, the one in the body of the keyboard
		for vk := range usKeys {
			printing = append(printing, vk)
		}
		sort.Sort(sort.Reverse(sort.IntSlice(printing)))
		for _, vk := range printing {
			if p := usKeys[vk][:1]; p != " " {
				if _, have := m[p]; !have {
					m[p] = vk
				}
			}
		}
		return m
	}()
)

// the key a name stands for: 0 where it stands for none
func kitKey(name string) int {
	n := strings.NewReplacer(" ", "", "_", "", "-", "").Replace(strings.ToUpper(strings.TrimSpace(name)))
	if n == "" && strings.Contains(name, "-") {
		n = "-"
	}
	return kitKeys[n]
}

// What a chat wrote back, read: every list in it, and every line that could not be read - each with its number, and
// why. Where there is one such line, no list is to be kept.
//
// It is read with some give: a list may come wrapped in the marks a chat puts round code, numbered, or with the legend
// it was written from still on top of it; a point may be written 640,400 or (640, 400); a line may end in a remark
// after a #.
func kitParseLocked(text string, sw, sh int) (out []*cmdList, errs []string) {
	var cur *cmdList
	legend := false
	fail := func(n int, f string, a ...any) {
		if len(errs) < 12 {
			errs = append(errs, fmt.Sprintf("LINE %d: ", n)+fmt.Sprintf(f, a...))
		}
	}
	push := func() {
		if cur != nil && len(cur.Cmds) > 0 {
			out = append(out, cur)
		}
		cur = nil
	}
	all := strings.Split(strings.ReplaceAll(text, "\r", ""), "\n")
	// A chat puts words round what it writes, as often as not, and the list itself between the marks it puts round
	// code. Where there are such marks, only what stands between them is read.
	fenced, in := false, false
	inside := make([]bool, len(all))
	for i, l := range all {
		if strings.HasPrefix(strings.TrimSpace(l), "```") {
			fenced, in = true, !in
			continue
		}
		inside[i] = in
	}
	for n, raw := range all {
		n++
		line := strings.TrimSpace(raw)
		if fenced && !inside[n-1] {
			continue
		}
		line = strings.TrimSpace(kitMark.ReplaceAllString(line, ""))
		line = strings.Trim(line, "`")
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "//") {
			if line == "" {
				legend = false
			}
			continue
		}
		head, rest, _ := strings.Cut(line, " ")
		word := strings.TrimRight(head, ":")
		head, rest = strings.ToUpper(word), strings.TrimSpace(rest)
		verb, held := head, []string(nil)
		if parts := strings.Split(head, "+"); len(parts) > 1 {
			verb = parts[len(parts)-1]
			for _, p := range parts[:len(parts)-1] {
				m, ok := kitModNames[p]
				if !ok {
					verb = head // not keys held for a command: a word with a + in it, whatever it is
					held = nil
					break
				}
				held = append(held, m)
			}
		}
		op, isVerb := kitVerbs[verb]
		switch {
		case head == "LEGEND":
			legend = true
			continue
		case head == "ROUTINE" || head == "LIST":
			push()
			legend = false
			name := strings.TrimSpace(rest)
			if u, err := strconv.Unquote(name); err == nil {
				name = u
			}
			cur = &cmdList{Name: clipTo(strings.Trim(name, `"“”' `), nameLong)}
			continue
		case head == "END":
			push()
			continue
		case head == "HUELLA" || head == "SCREEN" || head == "WINDOW" || head == "ROUTINES" || head == "COMMANDS":
			continue
		case legend && !isVerb:
			continue // a line of the legend: a name and its place
		case !isVerb && !fenced && word != head && !kitPoint.MatchString(strings.TrimSpace(rest)) && !kitAnyPoint.MatchString(line):
			continue // words, with no marks round the list to tell them from it: a line that begins like a sentence and names no point is let be
		case !isVerb:
			fail(n, "%q IS NOT A COMMAND", clipTo(head, 24))
			continue
		}
		legend = false
		if cur == nil {
			cur = &cmdList{}
		}
		c := Cmd{Op: op, Mods: held}
		if op != "TYPE" { // a remark at the end of the line is no part of it - but what is typed may have a # in it
			if i := strings.Index(rest, " #"); i >= 0 {
				rest = strings.TrimSpace(rest[:i])
			} else if i := strings.Index(rest, " //"); i >= 0 {
				rest = strings.TrimSpace(rest[:i])
			}
		}
		// the points and the names a line has, in order - and what else there is in it
		var pts [][2]int
		var names []string
		scan := func(s string) {
			for s = strings.TrimSpace(s); s != ""; s = strings.TrimSpace(s) {
				if m := kitPoint.FindStringSubmatch(s); m != nil {
					x, _ := strconv.Atoi(m[1])
					y, _ := strconv.Atoi(m[2])
					pts, names = append(pts, [2]int{x, y}), append(names, "")
					s = s[len(m[0]):]
					continue
				}
				var w string
				if s[0] == '"' {
					if i := strings.Index(s[1:], `"`); i >= 0 {
						w, s = s[1:1+i], s[i+2:]
					} else {
						w, s = s[1:], ""
					}
				} else if i := strings.IndexAny(s, " \t"); i >= 0 {
					w, s = s[:i], s[i:]
				} else {
					w, s = s, ""
				}
				w = strings.Trim(w, ",;")
				if w == "" || kitFill[strings.ToUpper(w)] {
					continue
				}
				// a name, and perhaps its place after it: the legend's word for the place is the one that counts
				id := kitName(w)
				if e := legendNamedLocked(id); e != nil {
					pts, names = append(pts, [2]int{e.X, e.Y}), append(names, e.Name)
					if m := kitPoint.FindStringSubmatch(strings.TrimSpace(s)); m != nil {
						s = strings.TrimSpace(s)[len(m[0]):]
					}
					continue
				}
				if m := kitPoint.FindStringSubmatch(strings.TrimSpace(s)); m != nil && id != "" { // not in the legend, and its place is given: that will do
					x, _ := strconv.Atoi(m[1])
					y, _ := strconv.Atoi(m[2])
					pts, names = append(pts, [2]int{x, y}), append(names, id)
					s = strings.TrimSpace(s)[len(m[0]):]
					continue
				}
				pts, names = append(pts, [2]int{-1, -1}), append(names, "?"+w)
			}
		}
		good := func(want int) bool { // the points a command needs are there, and on the screen
			if len(pts) < want {
				fail(n, "%s WANTS %s", op, map[int]string{1: "A NAME OF THE LEGEND OR A POINT x,y", 2: "TWO POINTS OR MORE"}[want])
				return false
			}
			for i, p := range pts {
				if strings.HasPrefix(names[i], "?") {
					if near := kitNearLocked(names[i][1:]); near != "" {
						fail(n, "THE LEGEND HAS NOTHING CALLED %s - THE NEAREST IT HAS IS %s", strings.ToUpper(clipTo(names[i][1:], 32)), near)
					} else {
						fail(n, "THE LEGEND HAS NOTHING CALLED %s", strings.ToUpper(clipTo(names[i][1:], 32)))
					}
					return false
				}
				if p[0] < 0 || p[1] < 0 || sw > 0 && (p[0] >= sw || p[1] >= sh) {
					fail(n, "%d,%d IS OFF THE SCREEN, WHICH IS %dx%d", p[0], p[1], sw, sh)
					return false
				}
			}
			return true
		}
		switch op {
		case "CLICK", "RCLICK", "MCLICK", "DCLICK", "MOVE":
			scan(rest)
			if len(pts) > 1 { // what it is aimed at comes first: whatever else is on the line is a remark
				pts, names = pts[:1], names[:1]
			}
			if !good(1) {
				continue
			}
			c.Pts, c.Name = pts[:1], names[0]
		case "DRAG":
			scan(rest)
			if known := 0; len(pts) > 2 { // words between its points that the legend does not have are remarks
				for i := range pts {
					if !strings.HasPrefix(names[i], "?") {
						pts[known], names[known] = pts[i], names[i]
						known++
					}
				}
				if known >= 2 {
					pts, names = pts[:known], names[:known]
				}
			}
			if !good(2) {
				continue
			}
			if len(pts) > 256 {
				fail(n, "A DRAG GOES THROUGH 256 POINTS AT THE MOST")
				continue
			}
			c.Pts = pts
		case "WHEEL":
			m := kitPoint.FindStringSubmatch(rest)
			if m == nil {
				fail(n, "WHEEL WANTS A POINT x,y AND A NUMBER OF NOTCHES")
				continue
			}
			x, _ := strconv.Atoi(m[1])
			y, _ := strconv.Atoi(m[2])
			pts, names = [][2]int{{x, y}}, []string{""}
			tail := strings.ToUpper(rest[len(m[0]):])
			v, err := strconv.Atoi(kitInt.FindString(tail))
			if err != nil || v == 0 || v < -100 || v > 100 || !good(1) {
				if err != nil || v == 0 || v < -100 || v > 100 {
					fail(n, "WHEEL WANTS A NUMBER OF NOTCHES AFTER ITS POINT: -3 IS THREE DOWN THE PAGE")
				}
				continue
			}
			if strings.Contains(tail, "DOWN") && v > 0 || strings.Contains(tail, "UP") && v < 0 {
				v = -v
			}
			c.Pts, c.N = pts, v
		case "TYPE":
			c.Mods = nil
			t := rest
			if u, err := strconv.Unquote(t); err == nil {
				t = u
			} else if r := []rune(t); len(r) >= 2 && (r[0] == '"' || r[0] == '“') && (r[len(r)-1] == '"' || r[len(r)-1] == '”') {
				t = string(r[1 : len(r)-1])
			}
			if t == "" {
				fail(n, "TYPE WANTS WHAT IS TO BE TYPED")
				continue
			}
			c.Text = clipTo(t, 2000)
		case "KEY":
			t, times := rest, 1
			if m := kitTimes.FindStringSubmatch(t); m != nil && len(t) > len(m[0]) {
				times, _ = strconv.Atoi(m[1])
				t = t[:len(t)-len(m[0])]
			}
			parts := strings.Split(strings.TrimSpace(t), "+")
			if strings.HasSuffix(strings.TrimSpace(t), "+") && len(parts) >= 2 { // CTRL++: the last key is the plus itself
				parts = append(parts[:len(parts)-2], "PLUS")
			}
			key := strings.TrimSpace(parts[len(parts)-1])
			for _, p := range parts[:len(parts)-1] {
				m, ok := kitModNames[strings.ToUpper(strings.TrimSpace(p))]
				if !ok {
					key = ""
					break
				}
				c.Mods = append(c.Mods, m)
			}
			vk := kitKey(key)
			switch {
			case vk == 0:
				fail(n, "KEY WANTS A KEY BY ITS NAME: ENTER, TAB, CTRL+Z, DELETE - NOT %q", clipTo(rest, 24))
				continue
			case inRow(vk):
				fail(n, "F1 TO F11 STOP A RUN: THEY CANNOT BE SENT")
				continue
			}
			c.VK, c.Text, c.N = vk, keyName(vk), max(1, min(times, 200))
		case "WAIT", "PACE":
			c.Mods = nil
			f, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimRight(strings.ToLower(rest), "ms ")), 64)
			if s := strings.ToLower(strings.TrimSpace(rest)); err == nil && strings.HasSuffix(s, "s") && !strings.HasSuffix(s, "ms") {
				f *= 1000
			}
			if err != nil || f < 0 || f > 60000 {
				fail(n, "%s WANTS A NUMBER OF MILLISECONDS, 60000 AT THE MOST", op)
				continue
			}
			c.N = int(f)
		case "DO":
			name := strings.Trim(rest, `"“”' `)
			var from *cmdList
			for _, l := range append(append([]*cmdList(nil), kit.routines...), kit.lists...) {
				if kitName(l.Name) == kitName(name) && kitName(name) != "" {
					from = l
				}
			}
			if from == nil {
				fail(n, "THERE IS NO ROUTINE CALLED %q", clipTo(name, 32))
				continue
			}
			cur.Cmds = append(cur.Cmds, from.Cmds...)
			continue
		}
		if len(cur.Cmds) >= cmdMost {
			fail(n, "A LIST HOLDS %d COMMANDS AT THE MOST", cmdMost)
			break
		}
		cur.Cmds = append(cur.Cmds, c)
	}
	push()
	if len(out) == 0 && len(errs) == 0 {
		errs = append(errs, "THERE IS NO COMMAND IN IT")
	}
	return out, errs
}

// A list is taken in: from the clipboard, by the halo, or from the box on the page. Said back: whether it was.
func kitLoadLocked(text, from string, sw, sh int) bool {
	lists, errs := kitParseLocked(text, sw, sh)
	if len(errs) > 0 {
		kit.said, kit.errs = fmt.Sprintf("NOTHING LOADED: %s", errs[0]), errs
		if len(errs) > 1 {
			kit.said = fmt.Sprintf("NOTHING LOADED: %d LINES COULD NOT BE READ", len(errs))
		}
		log.Printf("load       nothing, %s: %s", from, strings.Join(errs, " | "))
		touchLocked()
		return false
	}
	total := 0
	for _, l := range lists {
		l.ID, l.From, l.At = kit.nextID, "load", time.Now().Format("15:04:05")
		kit.nextID++
		if l.Name == "" {
			l.Name = "LIST " + strconv.Itoa(l.ID)
		}
		kit.lists = append(kit.lists, l)
		total += len(l.Cmds)
	}
	if n := len(kit.lists); n > listMost {
		kit.lists = append([]*cmdList(nil), kit.lists[n-listMost:]...)
	}
	last := lists[len(lists)-1]
	kit.said, kit.errs = fmt.Sprintf("LOADED %q: %d COMMAND%s", last.Name, len(last.Cmds), plural(len(last.Cmds))), nil
	if len(lists) > 1 {
		kit.said = fmt.Sprintf("LOADED %d LISTS: %d COMMANDS", len(lists), total)
	}
	log.Printf("load       %s  %s", from, kit.said)
	kitSaveLocked()
	touchLocked()
	return true
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "S"
}

/* ---------------------------------------------------------------- SCOPE ---------------------------------------------------------------- */

// HOVER forgets where it has been: every place is gone round afresh.
func hoverForgetLocked() {
	hover.felt, hover.duds, hover.shown, hover.spots, hover.watch, hover.selfs = nil, nil, nil, nil, nil, nil
	hover.picDuds, hover.picGood, hover.pics, hover.same, hover.pressed = 0, 0, 0, 0, time.Time{}
}

// SCOPE begins: over that window - x, y, wide, high; all zero, the whole screen. The overlay is switched on for it,
// with the names and the walk, and draws nothing; how it stood before is kept, to be put back.
func scopeStartLocked(win [4]int, title string, dpi int, now time.Time, why string) bool {
	if scope.on || mode != "idle" {
		return false
	}
	scope.on, scope.arming, scope.began, scope.spent, scope.read, scope.msg = true, false, now, time.Time{}, false, ""
	scope.win, scope.title, scope.parked, scope.parks, scope.homed = win, title, false, 0, false
	scope.rounds, scope.found0, scope.said.at, scope.told = 0, hover.found, time.Time{}, ""
	scope.last, scope.step, scope.stepAt, scope.heldBy = false, [9]int{}, now, ""
	scope.clean.ok, scope.clean.zones, scope.clean.keys, scope.clean.looks = false, nil, nil, nil
	scope.was.overlay, scope.was.hover, scope.was.names, scope.was.legend = overlay.on, hover.on, names.on, overlay.legendMode
	overlay.dpi = dpi
	if !overlay.kOK {
		overlay.k, overlay.kOK = overlayKFor(dpi), true
	}
	overlay.dark, overlay.shut, overlay.legendMode, names.on = true, true, 0, true
	if overlay.on { // on already, and drawn: it goes dark for as long as this lasts
		overlay.legend, overlay.dirty = nil, true
	} else {
		overlayTurnLocked(true)
	}
	hover.on, hover.hand = true, now
	hoverForgetLocked()
	haloDownLocked("SCOPE has the pointer")
	halo.say = "" // whatever the halo was saying, it was about the time before this: from here on SCOPE says where it is
	overlayBuildLocked(now)
	log.Printf("scope on   %s  the window %q, %dx%d at %d,%d: the pointer goes round what has no name, nothing is pressed, nothing is drawn", why, title, win[2], win[3], win[0], win[1])
	touchLocked()
	return true
}

// SCOPE reads with the pointer aside.
//
// A label stays up for as long as the pointer rests on its thing, and it lies over whatever stands next to that thing.
// Read then, what is under it is not on the screen, and its own print is one "thing" more. So the legend is never made
// of a reading taken with the pointer on something. When SCOPE takes the pointer - as it begins, and again whenever a
// hand has had the mouse in between - it first puts it aside, where nothing is by it. It keeps it aside between two
// rounds, and after the last. The legend is made of the screen as it is read then; and only then is the pointer put
// back where it was found.

// Whether anything the reader found stands close by a point: close enough to be a label that has come up for what is
// under it - a label is print a little below the pointer - or to be the thing itself.
func scopeByLocked(x, y int) bool {
	reach := 48 * max(overlay.dpi, 96) / 96
	for _, z := range overlay.zones {
		if x >= z.B[0]-reach && x <= z.B[2]+reach && y >= z.B[1]-reach && y <= z.B[3]+reach {
			return true
		}
	}
	return false
}

// The nearest place the pointer can lie on nothing: tried in rings round where it is, a little further out each time,
// as HOVER does between two rounds (hoverClearLocked). A place where nothing at all is drawn comes first - every pixel
// about it the colour of the one under it: the reader makes nothing of a hair line, and a thing made of hair lines
// has a label too. Failing such a place, one with nothing near it that the reader found.
func scopeFreeLocked(x, y int) (int, int, bool) {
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
	f := overlay.zf
	flat := func(px, py int) bool {
		if f == nil || f.w != overlay.w || f.h != overlay.h {
			return false
		}
		o := (py*f.w + px) * 4
		for qy := py - room; qy <= py+room; qy += 2 {
			for qx := px - room; qx <= px+room; qx += 2 {
				q := (qy*f.w + qx) * 4
				if abs(int(f.px[q])-int(f.px[o])) > 6 || abs(int(f.px[q+1])-int(f.px[o+1])) > 6 || abs(int(f.px[q+2])-int(f.px[o+2])) > 6 {
					return false
				}
			}
		}
		return true
	}
	for _, bare := range []bool{true, false} {
		for r := 4 * room; r <= 48*room; r += 4 * room {
			for _, d := range [][2]int{{0, 1}, {1, 0}, {-1, 0}, {0, -1}, {1, 1}, {-1, 1}, {1, -1}, {-1, -1}} {
				if px, py := x+d[0]*r, y+d[1]*r; clear(px, py) && (!bare || flat(px, py)) {
					return px, py, true
				}
			}
		}
	}
	return x, y, false
}

// Whether the reading in hand shows the screen as it stands with the pointer where it is: the pointer has been there
// a little while, whoever put it there, and the reading is of a picture taken since.
func scopeSettledLocked(now time.Time) bool {
	h := &hover
	if h.moving {
		return false
	}
	since := h.hand
	if h.landed.After(since) {
		since = h.landed
	}
	since = since.Add(scopeFade)
	return !now.Before(since) && hoverReadLocked(since)
}

// The walker is about to see what there is to go round (hover.go). The pointer is SCOPE's from here. Found where a hand
// left it - as SCOPE begins, or after a hand has had the mouse - that place is kept, to put it back in; and if anything
// stands by it there, it is put aside. Said back: where to put it, if anywhere; and whether the walker is to wait - the
// screen has not been read yet as it stands with the pointer aside.
//
// Found just where SCOPE itself last put it, no hand has moved it: what stopped the walk was a key touched, or the
// pointer read wrong for a moment. Where it is put back is then where it was to be put back before.
func scopeAsideLocked(x, y int, now time.Time, move func(int, int) *[2]int) (*[2]int, bool) {
	h := &hover
	if !h.away {
		if own := scope.homed && abs(x-h.put[0]) <= 3 && abs(y-h.put[1]) <= 3; !own {
			h.home = [2]int{x, y}
		}
		h.away, scope.homed = true, true
		if scopeByLocked(x, y) {
			if px, py, ok := scopeFreeLocked(x, y); ok {
				scope.parked = true
				return move(px, py), true
			}
		}
	}
	if scope.parked {
		if !scopeSettledLocked(now) {
			return nil, true
		}
		scope.parked = false
	}
	return nil, false
}

// A round is over, and the pointer rests on the last thing of it with that thing's label up: aside again.
func scopeParkLocked(x, y int, move func(int, int) *[2]int) *[2]int {
	scope.parked = true // moved or not: what the screen is like now is not gone by until it has been read
	if px, py, ok := scopeFreeLocked(x, y); ok {
		return move(px, py)
	}
	return nil
}

// The reading in hand was taken with the pointer aside and nothing up for it: it is kept. The legend is made of the
// newest of these.
func scopeKeepLocked() {
	if !scope.on || overlay.zf == nil || len(overlay.zkeys) != len(overlay.zones) {
		return
	}
	c := &scope.clean
	c.ok, c.w, c.h = true, overlay.zf.w, overlay.zf.h
	c.zones = append([]overlayZone(nil), overlay.zones...)
	c.keys = append([]nameKey(nil), overlay.zkeys...)
	c.looks = append([]hoverLook(nil), overlay.zlooks...)
}

// Nothing is left to go round. The legend is made of the screen as it is read now, with the pointer aside; then the
// pointer is put back where it was found, and SCOPE is done. Said back: where the pointer is to be put.
func scopeSpentLocked(x, y int, now time.Time, move func(int, int) *[2]int) *[2]int {
	h := &hover
	scope.last = true
	if !scopeSettledLocked(now) {
		return nil
	}
	// The newest reading has something where the pointer lies, and had not when the place was chosen: a thing that is
	// only there under a pointer. Somewhere else, then - a few times, and no more.
	if _, _, on := hoverClearLocked(x, y); on && scope.parks < scopeParks {
		if px, py, ok := scopeFreeLocked(x, y); ok {
			scope.parks++
			return move(px, py)
		}
	}
	scopeKeepLocked()
	var to *[2]int
	if h.away {
		if h.away = false; x != h.home[0] || y != h.home[1] {
			to = move(h.home[0], h.home[1])
		}
	}
	scopeEndLocked(now, "")
	return to
}

// One look, each time the walker has had its own: how far SCOPE has got, and whether it is to be ended for it. The
// walker ends it itself when there is nothing left to go round (scopeSpentLocked); this is for when it cannot.
func scopeTickLocked(now time.Time) {
	if !scope.on {
		return
	}
	h := &hover
	if overlay.zf != nil {
		scope.read = true
	}
	state, _, _ := hoverStateLocked(now)
	// How far it has got, and since when it has been no further. A round that is on is going somewhere; and time spent
	// waiting for a hand to let go of the mouse, or for the halo to be put away, is not time it has been held up.
	bit := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	if step := [9]int{bit(scope.read), bit(h.going), bit(h.drawn), h.done, scope.rounds, bit(scope.last), bit(scope.parked), scope.parks, len(names.queue)}; step != scope.step || h.going || state == "hand" || halo.up {
		scope.step, scope.stepAt = step, now
	}
	if state == "hand" {
		scope.last = false // a hand has had the mouse: what is left to go round is looked for afresh
	}
	// With the halo up the walk waits, and so does this: whoever put it up has something to say.
	if state != "spent" || h.going || halo.up {
		scope.spent = time.Time{}
	} else if scope.spent.IsZero() {
		scope.spent = now
	}
	// Held up: the walker knows of nothing left to go round, and for a while has neither said so nor got any further
	// - the last reading, with the pointer aside, will not come; or nothing at all has moved on for a good deal
	// longer. It is ended, saying what it has been saying it waits for, in red, all that while. It is not said to be
	// done: what it leaves is the legend as last read with the pointer aside, where there is such a reading, and no
	// other.
	held := !scope.spent.IsZero() && now.Sub(scope.spent) >= scopeLong && now.Sub(scope.stepAt) >= scopeLong || scope.read && now.Sub(scope.stepAt) > scopeStall
	switch {
	case !scope.read && now.Sub(scope.began) > scopeDeaf:
		scopeEndLocked(now, "DEAF")
	case held:
		text, _ := scopeSaysLocked(now)
		scope.heldBy = strings.TrimPrefix(text, "SCOPE WAITS: ")
		if scope.heldBy == text {
			scope.heldBy = "THE SCREEN IS STILL BEING READ"
		}
		scopeEndLocked(now, "HELD")
	case now.Sub(scope.began) > scopeMost:
		scopeEndLocked(now, "LONG")
	}
	if !scope.on {
		return
	}
	// The page says where SCOPE is as well, and learns of it only when it is told that something has changed.
	if text, _ := scopeSaysLocked(now); text != scope.told {
		scope.told = text
		touchLocked()
	}
}

// SCOPE is stopped, or called off before it has begun: with its key on the halo, on the page, with Esc or a key of
// the row. Said back: there was one.
func scopeStopLocked(now time.Time) bool {
	if !scope.on && !scope.arming {
		return false
	}
	scope.arming = false
	scopeEndLocked(now, "STOPPED")
	touchLocked()
	return true
}

// SCOPE ends: of itself, with nothing left to go round (why is ""); STOPPED; DEAF, for no reading of the screen ever
// came; HELD, for it got no further; or LONG, for it went on past all measure. The newest reading taken with the
// pointer aside becomes the legend, and the overlay is as it was before. Where the pointer is still aside, the
// walker puts it back. Ended before there was such a reading - stopped at once, or never got to one - it leaves the
// legend as it was: a SCOPE begun by mistake, or on a screen it could make nothing of, does not cost the legend of
// the one before. Nor does one that read the screen and found nothing in that window to name.
func scopeEndLocked(now time.Time, why string) {
	if !scope.on {
		return
	}
	before := kit.legend
	n, read, took := legendTakeLocked(now)
	scope.on, scope.arming, scope.parked = false, false, false
	scope.clean.ok, scope.clean.zones, scope.clean.keys, scope.clean.looks = false, nil, nil, nil
	hover.on, names.on, overlay.dark = scope.was.hover, scope.was.names, false
	if !hover.on && hover.going {
		hoverEndLocked(now, "")
	}
	overlay.legendMode = scope.was.legend
	if !scope.was.overlay {
		overlayTurnLocked(false)
	} else {
		overlay.dirty = true
		go overlayRelayout(false)
	}
	overlayBuildLocked(now)
	// How it ended, said so that an end with nothing to show for it is not taken for one that has: a window with
	// nothing in it to name, and a legend that came out just as it was - SCOPE was asked for with nothing to do. It is
	// said by the pointer, so each is kept short enough to be read there.
	col := haloInk
	switch {
	case why != "STOPPED" && read && !took:
		scope.msg, col = "SCOPE FOUND NOTHING TO NAME HERE: THE LEGEND IS AS IT WAS", haloRed
	case why == "" && took && len(before) > 0 && kitLegendSame(before, kit.legend, overlay.dpi):
		scope.msg = fmt.Sprintf("SCOPE: NOTHING NEW - %d NAMED, AS BEFORE", n)
	case why == "" && took:
		scope.msg, col = fmt.Sprintf("SCOPE DONE: %d NAMED", n), haloGreen
	case why == "STOPPED" && took:
		scope.msg = fmt.Sprintf("SCOPE STOPPED: %d NAMED", n)
	case why == "STOPPED":
		scope.msg = "SCOPE STOPPED TOO SOON: THE LEGEND IS AS IT WAS" // before it had once read the screen with the pointer aside
	case why == "DEAF":
		scope.msg, col = "SCOPE GAVE UP: THE PAGE READ NOTHING. IS ITS TAB OPEN?", haloRed
	case why == "HELD" && took:
		scope.msg, col = fmt.Sprintf("SCOPE CUT SHORT, IT WAS HELD UP: %d NAMED", n), haloRed
	case why == "HELD":
		scope.msg, col = "SCOPE GAVE UP: "+scope.heldBy, haloRed
	case took:
		scope.msg, col = fmt.Sprintf("SCOPE CUT SHORT, IT TOOK TOO LONG: %d NAMED", n), haloRed
	default:
		scope.msg, col = "SCOPE CUT SHORT, IT TOOK TOO LONG: THE LEGEND IS AS IT WAS", haloRed
	}
	haloSayLocked(scope.msg, col, 6*time.Second)
	log.Printf("scope off  %s", scope.msg)
	kitSaveLocked()
	touchLocked()
}

// Two legends are the same: the same things, by the same names, each where it was - or within a few dots of it, for
// one reading of a screen is not to the dot the next. A name stands once in a legend, so things that pair off by name
// are the same things.
func kitLegendSame(a, b []legendEntry, dpi int) bool {
	if len(a) != len(b) {
		return false
	}
	near := 4 * max(dpi, 96) / 96
	was := make(map[string]legendEntry, len(a))
	for _, e := range a {
		was[e.Name] = e
	}
	for _, e := range b {
		if o, ok := was[e.Name]; !ok || o.Kind != e.Kind || abs(o.X-e.X) > near || abs(o.Y-e.Y) > near {
			return false
		}
	}
	return true
}

// What SCOPE is doing just now, in a few words, and on what colour - red where it is held up by something that can
// be seen to. It is said by the pointer for as long as SCOPE is on, where the camera can be kept from it (halo.go);
// over the halo's ring while the halo is up; and on the page. A SCOPE that is waiting for something says what for.
func scopeSaysLocked(now time.Time) (string, [3]byte) {
	if d := now.Sub(scope.said.at); d >= 0 && d < 100*time.Millisecond {
		return scope.said.text, scope.said.col
	}
	text, col := scopeSayLocked(now)
	scope.said.text, scope.said.col, scope.said.at = text, col, now
	return text, col
}

func scopeSayLocked(now time.Time) (string, [3]byte) {
	h := &hover
	state, at, of := hoverStateLocked(now)
	named := ""
	if n := h.found - scope.found0; n > 0 {
		named = ", " + strconv.Itoa(n) + " NAMED"
	}
	held := !h.going && now.Sub(scope.stepAt) > scopeHeld // no round is on, and it has been no further for a while
	switch {
	case !scope.read && now.Sub(scope.began) > scopeSlow:
		return "SCOPE: NO READING YET - IS THE PAGE OPEN IN A BROWSER?", haloRed
	case !scope.read:
		return "SCOPE: READING THE SCREEN", haloInk
	case halo.up:
		return "SCOPE WAITS WHILE THE HALO IS UP: 1 STOPS IT", haloGrey
	case state == "go":
		return fmt.Sprintf("SCOPE %d OF %d%s", min(at+1, of), of, named), haloInk
	case h.going:
		return "SCOPE: LOOKING OVER THE WINDOW" + named, haloInk
	case state == "hand" && now.Sub(scope.began) > scopeIdle+time.Second:
		return "SCOPE WAITS: LET THE MOUSE AND THE KEYS BE", haloRed
	case h.why != "" && h.next.Sub(now) > 2*time.Second:
		return "SCOPE WAITS: " + strings.ToUpper(h.why), haloRed
	case held && len(names.queue) > 0:
		return "SCOPE WAITS: WINDOWS IS STILL BEING ASKED FOR NAMES", haloRed
	case held:
		return "SCOPE WAITS: THE SCREEN IS STILL BEING READ", haloRed
	case scope.last && scope.rounds == 0:
		return "SCOPE: NOTHING TO GO ROUND", haloInk
	case scope.last:
		return "SCOPE: LAST LOOK" + named, haloInk
	case scope.rounds > 0:
		return "SCOPE: LOOKING AGAIN" + named, haloInk
	}
	return "SCOPE: READING THE SCREEN", haloInk
}

// The slate is wiped: the legend, every routine and every list - and with them what the walk has learnt of names,
// so that the next SCOPE goes round every thing afresh and takes nobody's word for anything.
func kitClearLocked() {
	for _, l := range kit.routines {
		haloForgetLocked(l.ID)
	}
	kit.legend, kit.title, kit.win, kit.scopeAt, kit.screen = nil, "", [4]int{}, "", [2]int{}
	kit.routines, kit.lists, kit.said, kit.errs = nil, nil, "", nil
	names.known = map[nameKey]nameVal{}
	hoverForgetLocked()
	hover.slow, scope.msg, halo.say = 0, "", ""
	log.Printf("kit        cleared: the legend, the routines, the lists, and every name the walk had learnt")
}

// The legend, made of the newest reading taken with the pointer aside: every zone of the window that has a name - the
// software's, or the one that came up under the pointer - or, failing that, a few words of print of its own. Said
// back: how many things the legend has; whether there was such a reading; and whether a legend was made of it.
//
// Where there is no such reading - the walk never got to one - no legend is made, and the one there was stays. Up to
// r28 the reading in hand did then, such as it was: taken with the pointer still on the thing it was found on, and
// that thing's label lying over its neighbours. That put an emptier legend in the place of a good one, and called
// it done. And where the reading has nothing in that window to name, no legend is made of it either: a legend is
// put away for another legend, not for none - a SCOPE asked for over the wrong window does not cost the one there
// was. (CLEAR ALL is how a legend is got rid of.)
func legendTakeLocked(now time.Time) (n int, read, made bool) {
	zs, keys, looks, sw, sh := scope.clean.zones, scope.clean.keys, scope.clean.looks, scope.clean.w, scope.clean.h
	if !scope.clean.ok {
		return len(kit.legend), false, false
	}
	w := scope.win
	var rows []legendEntry
	seen := map[string]int{}
	for i, z := range zs {
		x, y := hoverPoint(z)
		if w[2] > 0 && (x < w[0] || x >= w[0]+w[2] || y < w[1] || y >= w[1]+w[3]) {
			continue
		}
		says := nameOfLocked(z, keys[i], looks, i, now)
		if says == "" {
			if t := strings.Join(strings.Fields(z.X), " "); len(t) <= 28 && len(strings.Fields(t)) <= 4 && worded(t, false) {
				says = t
			}
		}
		id := kitName(says)
		if len(id) < 2 {
			continue
		}
		if seen[id]++; seen[id] > 1 {
			id += "_" + strconv.Itoa(seen[id])
		}
		rows = append(rows, legendEntry{Name: id, Says: clipTo(says, 80), X: x, Y: y, Box: z.B, Kind: z.T})
		if len(rows) >= kitLegendMost {
			break
		}
	}
	if len(rows) == 0 {
		return len(kit.legend), true, false
	}
	kit.legend, kit.screen, kit.win, kit.title, kit.scopeAt = rows, [2]int{sw, sh}, scope.win, scope.title, now.Format("15:04:05")
	return len(rows), true, true
}

/* ---------------------------------------------------------------- LOCK ---------------------------------------------------------------- */

// LOCK begins: a recording, after that wait, whose steps are a routine's and not the macro's.
func lockStartLocked(wait int, why string) bool {
	if mode != "idle" || scope.on || scope.arming {
		return false
	}
	lock.on, lock.from = true, len(steps)
	if !startRecLocked(wait, why) {
		lock.on = false
		return false
	}
	return true
}

// how many commands the routine being locked has so far, near enough: what the halo's counter says
func lockCountLocked() int {
	if !lock.on {
		return 0
	}
	return max(0, len(steps)-lock.from)
}

// A recording has ended. If it was a LOCK, its steps are taken out of the macro again and made a routine; the macro
// is as it was. Called as the recording ends, before the macro is written to its file.
func lockLiftLocked(now time.Time) {
	if !lock.on {
		return
	}
	lock.on = false
	from := min(lock.from, len(steps))
	mine := append([]Step(nil), steps[from:]...)
	steps = steps[:from]
	keep := pending[:0] // what the reader was still to look at for those steps is not wanted
	for _, c := range pending {
		if _, st := stepLocked(c.step); st != nil {
			keep = append(keep, c)
		}
	}
	pending = keep
	cmds := lockCmdsLocked(mine)
	if len(cmds) == 0 {
		haloSayLocked("NOTHING WAS LOCKED", haloGrey, 4*time.Second)
		return
	}
	l := &cmdList{ID: kit.nextID, From: "lock", At: now.Format("15:04:05"), Cmds: cmds}
	kit.nextID++
	l.Name = "ROUTINE " + strconv.Itoa(l.ID)
	kit.routines = append(kit.routines, l)
	if n := len(kit.routines); n > listMost {
		kit.routines = append([]*cmdList(nil), kit.routines[n-listMost:]...)
	}
	log.Printf("lock       %q  %d command%s", l.Name, len(cmds), strings.ToLower(plural(len(cmds))))
	kitSaveLocked()
	haloNameLocked(l.ID) // the halo asks what it is called
}

// A routine is given its name: on the halo, or on the page.
func kitRenameLocked(id int, name string) bool {
	l := kitListLocked(id)
	if l == nil {
		return false
	}
	name = clipTo(strings.Join(strings.Fields(cleanNote(name)), " "), nameLong)
	if name == "" || name == l.Name {
		return name != ""
	}
	log.Printf("lock       %q is now %q", l.Name, name)
	l.Name = name
	kitSaveLocked()
	touchLocked()
	return true
}

// The steps of a recording as commands. A click that fell on a thing of the legend is a click on that thing, at the
// point the legend has for it; any other is a click on the point it fell on. What was typed is typed; a key that
// prints nothing, or was pressed under Ctrl, Alt or Win, is that key. The pauses are left out: a list is sent as fast
// as it is taken.
func lockCmdsLocked(mine []Step) []Cmd {
	var out []Cmd
	for i := range mine {
		st := &mine[i]
		switch {
		case st.Keys != nil:
			out = append(out, keyCmds(st.Keys)...)
		case st.Wheel != nil:
			n := st.Wheel.DY / 120
			if n == 0 {
				n = sign(st.Wheel.DY)
			}
			if n != 0 {
				out = append(out, Cmd{Op: "WHEEL", Mods: st.Mods, Pts: [][2]int{{st.X, st.Y}}, N: n})
			}
		case st.To != nil:
			pts := st.path
			if len(pts) < 2 {
				pts = [][2]int{{st.X, st.Y}, {st.To.X, st.To.Y}}
			}
			out = append(out, Cmd{Op: "DRAG", Mods: st.Mods, Pts: pts})
		default:
			c := Cmd{Op: "CLICK", Mods: st.Mods, Pts: [][2]int{{st.X, st.Y}}}
			switch st.Button {
			case "right":
				c.Op = "RCLICK"
			case "middle":
				c.Op = "MCLICK"
			}
			if e := legendAtLocked(st.X, st.Y); e != nil {
				c.Name, c.Pts = e.Name, [][2]int{{e.X, e.Y}}
			}
			out = append(out, c)
			if st.Button == "right" && st.Count == 2 {
				out = append(out, c)
			}
		}
	}
	return out
}

// What was typed in one go, as commands: the print as TYPE, every other key as KEY.
func keyCmds(keys []Key) []Cmd {
	var out []Cmd
	text := ""
	flush := func() {
		if text != "" {
			out = append(out, Cmd{Op: "TYPE", Text: text})
			text = ""
		}
	}
	end := func(k Key) int64 { // a key that is still down covers whatever comes
		if k.open {
			return math.MaxInt64
		}
		return k.T + k.Ms
	}
	for _, k := range keys {
		n := max(k.N, 1)
		if modOf(k.VK) != "" {
			// a modifier nothing was pressed under is a key in its own right: Alt, which opens a menu. Shift alone does nothing
			alone := true
			for _, o := range keys {
				if modOf(o.VK) == "" && k.T <= o.T && o.T < end(k) {
					alone = false
				}
			}
			if alone && modOf(k.VK) != "shift" {
				flush()
				out = append(out, Cmd{Op: "KEY", Text: keyName(k.VK), VK: k.VK, N: 1})
			}
			continue
		}
		var held []string
		shift, chord := false, false
		for _, p := range mods {
			for _, o := range keys {
				if (o.VK == p.l || o.VK == p.r) && o.T <= k.T && k.T < end(o) {
					held = append(held, p.name)
					if p.name == "shift" {
						shift = true
					} else {
						chord = true
					}
					break
				}
			}
		}
		if p := usPrint(k.VK, shift); p != "" && !chord {
			text += strings.Repeat(p, n)
			continue
		}
		flush()
		if !chord && modOf(k.VK) == "" && len(out) > 0 { // the same key again, at once: KEY BACKSPACE x3
			if l := &out[len(out)-1]; l.Op == "KEY" && l.VK == k.VK && strings.Join(l.Mods, "+") == strings.Join(held, "+") {
				l.N += n
				continue
			}
		}
		out = append(out, Cmd{Op: "KEY", Mods: held, Text: keyName(k.VK), VK: k.VK, N: n})
	}
	flush()
	return out
}

// The name of the legend that a name it has not is nearest to, where one is near and no other is as near: one letter
// out in a short name, two in a long one. A legend is read off a screen, and now and then a letter of it is read wrong -
// a bucket called FIIL - which a chat that writes FILL cannot know. The line is still not read: a list is sent blind,
// and a click on the nearest thing is not the click that was asked for. But what to write in its place is said.
func kitNearLocked(name string) string {
	want := kitName(name)
	best, at, tie := 3, "", false
	for _, e := range kit.legend {
		d := editDistance(want, e.Name, 2)
		if d == 0 || d > 2 || d == 2 && min(len(want), len(e.Name)) < 6 || min(len(want), len(e.Name)) < 3 {
			continue
		}
		switch {
		case d < best:
			best, at, tie = d, e.Name, false
		case d == best && e.Name != at:
			tie = true
		}
	}
	if tie {
		return ""
	}
	return at
}

// How many letters have to be put in, taken out or changed to make one word of another; anything over most is most+1.
func editDistance(a, b string, most int) int {
	if abs(len(a)-len(b)) > most {
		return most + 1
	}
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			c := prev[j-1]
			if a[i-1] != b[j-1] {
				c++
			}
			cur[j] = min(c, prev[j]+1, cur[j-1]+1)
		}
		prev = cur
	}
	return min(prev[len(b)], most+1)
}

// The way a pointer went with a button down, with every point left out that lies on the line between its neighbours,
// give or take a little: a straight stroke is its two ends, a curve a handful of points.
func trailSimplify(pts [][2]int, eps float64, most int) [][2]int {
	if len(pts) < 3 {
		return pts
	}
	for ; ; eps *= 1.5 {
		keep := make([]bool, len(pts))
		keep[0], keep[len(pts)-1] = true, true
		var cut func(a, b int)
		cut = func(a, b int) {
			if b <= a+1 {
				return
			}
			ax, ay, bx, by := float64(pts[a][0]), float64(pts[a][1]), float64(pts[b][0]), float64(pts[b][1])
			l := math.Hypot(bx-ax, by-ay)
			worst, at := 0.0, -1
			for i := a + 1; i < b; i++ {
				px, py := float64(pts[i][0]), float64(pts[i][1])
				d := math.Hypot(px-ax, py-ay)
				if l > 0 {
					t := math.Max(0, math.Min(1, ((px-ax)*(bx-ax)+(py-ay)*(by-ay))/(l*l)))
					d = math.Hypot(px-(ax+t*(bx-ax)), py-(ay+t*(by-ay)))
				}
				if d > worst {
					worst, at = d, i
				}
			}
			if worst > eps {
				keep[at] = true
				cut(a, at)
				cut(at, b)
			}
		}
		cut(0, len(pts)-1)
		var out [][2]int
		for i, k := range keep {
			if k {
				out = append(out, pts[i])
			}
		}
		if len(out) <= most {
			return out
		}
	}
}

/* ---------------------------------------------------------------- SEND ---------------------------------------------------------------- */

// SEND begins, after that wait: a run, with the hands worked from here and not by the page.
func sendStartLocked(id, delay int, why string) bool {
	l := kitListLocked(id)
	if l == nil || len(l.Cmds) == 0 || mode != "idle" || scope.on || scope.arming {
		return false
	}
	playTok++
	owed.on, owed.worth = false, 0
	playDelay = delay
	playFrom, runAt = time.Now().Add(time.Duration(delay)*time.Millisecond), runPlace{}
	heardHands, heardUser = 0, 0
	lastRun = map[string]any{"state": "running"}
	send.on, send.tok, send.i, send.told = true, playTok, 0, time.Time{}
	send.list = &cmdList{ID: l.ID, Name: l.Name, From: l.From, Cmds: append([]Cmd(nil), l.Cmds...)}
	setModeLocked("play", fmt.Sprintf("%s  send %q, %d commands", why, l.Name, len(l.Cmds)))
	go sendLoop(playTok)
	return true
}

// the modifier keys a command is done under go down round it; what is said back lets them go again
func sendHold(names []string) func() {
	var held []int
	for _, name := range names {
		for _, p := range mods {
			if p.name == name {
				pressKey(p.l, true)
				held = append(held, p.l)
			}
		}
	}
	if len(held) > 0 {
		time.Sleep(sendPress)
	}
	return func() {
		if len(held) > 0 {
			time.Sleep(sendPress)
		}
		for i := len(held) - 1; i >= 0; i-- {
			pressKey(held[i], false)
		}
	}
}

// where a button last went down for a list, and when: two presses on one spot, one soon after the other, are a double
// click to Windows, and that is not what two CLICKs mean
type sendMark struct {
	at     time.Time
	x, y   int
	button string
}

// One command, done. Said back: it was done whole - the run was not stopped in the middle of it.
//
// The keys wait for the mouse. Where the pointer has just been put - and a button pressed there, as often as not -
// the program under it may be taking the keyboard, and the screen is still telling every program that the pointer
// has come: a key pressed in that moment can go to the program that had the keyboard before, and under Wine a
// modifier held by a program, and not by a finger, is let go again when the pointer comes into a window - CTRL+END
// arrives as END. So no key of the hands' goes down - a key of its own, a letter, or the Shift a drag is made under -
// until the pointer has been where it is for a moment (sendFocus). Between two clicks nothing waits.
func sendDo(c *Cmd, on func() bool, pace *time.Duration, last *sendMark, mouse *time.Time) bool {
	nap := func(d time.Duration) bool { // a wait that ends the moment the run does
		for end := time.Now().Add(d); ; {
			left := time.Until(end)
			if left <= 0 {
				return on()
			}
			if !on() {
				return false
			}
			time.Sleep(min(left, 20*time.Millisecond))
		}
	}
	put := func(x, y int) { // the pointer is put somewhere: from now the keys wait
		injectMove(x, y)
		*mouse = time.Now()
	}
	keys := func(need bool) bool { // a key is about to go down - if it is: not before the pointer has been where it is a moment
		if w := sendFocus - time.Since(*mouse); need && w > 0 {
			return nap(w)
		}
		return true
	}
	switch c.Op {
	case "CLICK", "RCLICK", "MCLICK", "DCLICK":
		button, n := "left", 1
		switch c.Op {
		case "RCLICK":
			button = "right"
		case "MCLICK":
			button = "middle"
		case "DCLICK":
			n = 2
		}
		p := c.Pts[0]
		if last.button == button && abs(p[0]-last.x) <= 4 && abs(p[1]-last.y) <= 4 {
			if w := doubleClickTime() + 60*time.Millisecond - time.Since(last.at); w > 0 && !nap(w) {
				return false
			}
		}
		handsBusy(button, true)
		put(p[0], p[1])
		time.Sleep(sendLead)
		if !keys(len(c.Mods) > 0) { // the pointer first, then what is held for the press
			handsBusy(button, false)
			return false
		}
		let := sendHold(c.Mods)
		for k := 0; k < n; k++ {
			if k > 0 {
				time.Sleep(60 * time.Millisecond)
			}
			injectButton(button, true, p[0], p[1])
			time.Sleep(sendPress)
			injectButton(button, false, p[0], p[1])
		}
		handsBusy(button, false)
		let()
		*last, *mouse = sendMark{time.Now(), p[0], p[1], button}, time.Now()
	case "DRAG":
		handsBusy("left", true)
		x, y := c.Pts[0][0], c.Pts[0][1]
		put(x, y)
		time.Sleep(sendLead)
		if !keys(len(c.Mods) > 0) {
			handsBusy("left", false)
			return false
		}
		let := sendHold(c.Mods)
		injectButton("left", true, x, y)
		time.Sleep(sendGrip)
		whole := true
		for _, q := range c.Pts[1:] {
			x0, y0 := x, y
			n := max(2, min(max(abs(q[0]-x0), abs(q[1]-y0))/sendStride, 60))
			for k := 1; k <= n && whole; k++ {
				x, y = x0+(q[0]-x0)*k/n, y0+(q[1]-y0)*k/n
				injectMove(x, y)
				time.Sleep(sendGlide)
				if k%8 == 0 {
					whole = on()
				}
			}
			if !whole {
				break
			}
		}
		time.Sleep(sendGrip / 2)
		injectButton("left", false, x, y) // it comes up where the pointer has got to, stopped or not: nothing is left held
		handsBusy("left", false)
		let()
		*last, *mouse = sendMark{}, time.Now()
		return whole
	case "MOVE":
		put(c.Pts[0][0], c.Pts[0][1])
	case "TYPE":
		if !keys(true) {
			return false
		}
		if strings.Contains(focusTitle(), pageMark) {
			mu.Lock()
			stopPlayLocked("stopped: the list types, and this program's own page has the keyboard")
			mu.Unlock()
			return false
		}
		for i, r := range []rune(c.Text) {
			if i%16 == 15 && !on() {
				return false
			}
			switch r {
			case '\n':
				pressKey(0x0D, true)
				time.Sleep(sendPress / 2)
				pressKey(0x0D, false)
			case '\t':
				pressKey(0x09, true)
				time.Sleep(sendPress / 2)
				pressKey(0x09, false)
			case '\r':
			default:
				injectChar(r)
			}
			time.Sleep(3 * time.Millisecond)
		}
	case "KEY":
		if !keys(true) {
			return false
		}
		let := sendHold(c.Mods)
		for k := 0; k < max(c.N, 1); k++ {
			if k > 0 {
				time.Sleep(sendPace)
				if k%8 == 0 && !on() {
					break
				}
			}
			pressKey(c.VK, true)
			time.Sleep(sendPress)
			pressKey(c.VK, false)
		}
		let()
	case "WHEEL":
		put(c.Pts[0][0], c.Pts[0][1])
		time.Sleep(sendLead)
		if !keys(len(c.Mods) > 0) {
			return false
		}
		let := sendHold(c.Mods)
		for k := 0; k < abs(c.N); k++ {
			injectWheel(120*sign(c.N), false)
			time.Sleep(15 * time.Millisecond)
		}
		let()
	case "WAIT":
		return nap(time.Duration(c.N) * time.Millisecond)
	case "PACE":
		*pace = time.Duration(max(0, min(c.N, 2000))) * time.Millisecond
	}
	return true
}

// The run of a list: the wait before it, then every command in turn. It ends when the list does, or the moment
// anything stops the run - a key of the row, Esc, STOP on the page.
func sendLoop(tok int) {
	on := func() bool {
		mu.Lock()
		defer mu.Unlock()
		return mode == "play" && tok == playTok && send.on
	}
	mu.Lock()
	from, l := playFrom, send.list
	mu.Unlock()
	for time.Now().Before(from) {
		if !on() {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	haloLetGo()                       // the key that asked for it may still be down, and the keyboard the halo's
	time.Sleep(90 * time.Millisecond) // and the bar that counted down, or said how the last run ended, is off the screen by now
	t0, pace, last, mouse, done := time.Now(), sendPace, sendMark{}, time.Time{}, 0
	for i := range l.Cmds {
		if !on() {
			break
		}
		mu.Lock()
		send.i = i
		if now := time.Now(); now.Sub(send.told) > 150*time.Millisecond {
			send.told = now
			touchLocked()
		}
		mu.Unlock()
		c := &l.Cmds[i]
		if !sendDo(c, on, &pace, &last, &mouse) {
			break
		}
		done++
		rest := pace
		if c.Name != "" && c.Op != "MOVE" {
			rest += sendSettle
		}
		if rest > 0 {
			time.Sleep(rest)
		}
	}
	took := time.Since(t0)
	mu.Lock()
	defer mu.Unlock()
	if tok != playTok {
		return
	}
	if mode == "play" && done == len(l.Cmds) {
		msg := fmt.Sprintf("SENT %q: %d COMMAND%s IN %.1f S", l.Name, done, plural(done), took.Seconds())
		lastRun = map[string]any{"state": "done", "ok": true, "msg": msg}
		setModeLocked("idle", msg)
		haloSayLocked(msg, haloGreen, 5*time.Second)
		return
	}
	if mode == "play" { // it broke off by itself: a command that could not be done
		stopPlayLocked("stopped")
	}
	if msg, _ := lastRun["msg"].(string); !strings.Contains(msg, " OF ") {
		lastRun["msg"] = fmt.Sprintf("%s AT COMMAND %d OF %d", msg, min(done+1, len(l.Cmds)), len(l.Cmds))
		haloSayLocked(strings.ToUpper(fmt.Sprint(lastRun["msg"])), haloRed, 5*time.Second)
		touchLocked()
	}
}

/* ---------------------------------------------------------------- the file, and the page ---------------------------------------------------------------- */

func kitPath() string {
	if exe, err := os.Executable(); err == nil {
		return filepath.Join(filepath.Dir(exe), kitFile)
	}
	return kitFile
}

type kitDisk struct {
	Tool     string        `json:"tool"`
	Rev      string        `json:"rev"`
	Note     string        `json:"note"`
	Screen   [2]int        `json:"screen"`
	Win      [4]int        `json:"win"`
	Title    string        `json:"title"`
	ScopeAt  string        `json:"scopeAt"`
	Legend   []legendEntry `json:"legend"`
	Routines []*cmdList    `json:"routines"`
	Lists    []*cmdList    `json:"lists"`
}

func kitSaveLocked() {
	d := kitDisk{Tool: "HUELLA", Rev: rev, Screen: kit.screen, Win: kit.win, Title: kit.title, ScopeAt: kit.scopeAt, Legend: kit.legend, Routines: kit.routines, Lists: kit.lists,
		Note: "legend: every named thing of the window SCOPE went over - name as a command writes it, says as the software has it, x,y the point that clicks it on a screen of that size, box its left, top, right and bottom. routines: what was shown with LOCK. lists: what was taken in with LOAD. A command: op, the modifier keys it is done under, the thing of the legend it is aimed at, its points, its text, its key, its number."}
	b, err := json.MarshalIndent(d, "", " ")
	if err == nil {
		err = os.WriteFile(kitPath(), b, 0644)
	}
	if err != nil {
		log.Printf("could not save %s: %v", kitPath(), err)
	}
}

func kitLoadFile() {
	b, err := os.ReadFile(kitPath())
	if err != nil {
		return
	}
	var d kitDisk
	if json.Unmarshal(b, &d) != nil {
		return
	}
	ok := func(ls []*cmdList) []*cmdList {
		var out []*cmdList
		for _, l := range ls {
			if l == nil || len(l.Cmds) == 0 {
				continue
			}
			l.ID = kit.nextID
			kit.nextID++
			good := true
			for _, c := range l.Cmds {
				switch c.Op {
				case "CLICK", "RCLICK", "MCLICK", "DCLICK", "MOVE", "WHEEL":
					good = good && len(c.Pts) == 1
				case "DRAG":
					good = good && len(c.Pts) >= 2
				case "KEY":
					good = good && c.VK >= 0x08 && c.VK <= 0xFE && !inRow(c.VK)
				case "TYPE", "WAIT", "PACE":
				default:
					good = false
				}
			}
			if good {
				out = append(out, l)
			}
		}
		return out
	}
	kit.legend, kit.screen, kit.win, kit.title, kit.scopeAt = d.Legend, d.Screen, d.Win, d.Title, d.ScopeAt
	kit.routines, kit.lists = ok(d.Routines), ok(d.Lists)
	log.Printf("loaded %d named things, %d routines and %d lists from %s", len(kit.legend), len(kit.routines), len(kit.lists), kitPath())
}

func kitStateLocked() map[string]any {
	view := func(ls []*cmdList) []map[string]any {
		out := make([]map[string]any, 0, len(ls))
		for _, l := range ls {
			lines := make([]string, 0, min(len(l.Cmds), 400))
			for i := range l.Cmds {
				if i >= 400 {
					break
				}
				lines = append(lines, cmdTextLocked(&l.Cmds[i]))
			}
			out = append(out, map[string]any{"id": l.ID, "name": l.Name, "from": l.From, "at": l.At, "n": len(l.Cmds), "lines": lines})
		}
		return out
	}
	lg := kit.legend
	if lg == nil {
		lg = []legendEntry{}
	}
	errs := kit.errs
	if errs == nil {
		errs = []string{}
	}
	sn := map[string]any{"on": send.on}
	if send.on && send.list != nil {
		sn["i"], sn["n"], sn["name"], sn["id"] = send.i, len(send.list.Cmds), send.list.Name, send.list.ID
	}
	walk, at, of, says := "", 0, 0, ""
	if scope.on {
		walk, at, of = hoverStateLocked(time.Now())
		says, _ = scopeSaysLocked(time.Now())
	}
	return map[string]any{
		"scope":    map[string]any{"on": scope.on, "arming": scope.arming, "msg": scope.msg, "win": scope.win, "title": scope.title, "walk": walk, "at": at, "of": of, "learnt": hover.found, "says": says},
		"legend":   lg,
		"screen":   kit.screen,
		"title":    kit.title,
		"scopeAt":  kit.scopeAt,
		"routines": view(kit.routines),
		"lists":    view(kit.lists),
		"lock":     map[string]any{"on": lock.on, "n": lockCountLocked()},
		"send":     sn,
		"load":     map[string]any{"msg": kit.said, "errs": errs},
		"text":     kitTextLocked(),
	}
}

// The page asks how all of this stands - or empties a part of it: clear=legend, routines or lists.
func handleKit(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	if what := r.URL.Query().Get("clear"); what != "" {
		if mode != "idle" || scope.on {
			http.Error(w, "busy", http.StatusConflict)
			return
		}
		switch what {
		case "all":
			kitClearLocked()
		case "legend":
			kit.legend, kit.title, kit.win, kit.scopeAt = nil, "", [4]int{}, ""
		case "routines":
			kit.routines = nil
		case "lists":
			kit.lists, kit.said, kit.errs = nil, "", nil
		}
		kitSaveLocked()
		touchLocked()
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(kitStateLocked())
}

// SCOPE from the page: on, at once - or after a wait, where one is asked for - over the window that is in front; or
// off. Not from a page that is itself on the screen to be read: there the halo is the way to ask.
func handleScope(w http.ResponseWriter, r *http.Request) {
	on := r.URL.Query().Get("on") == "1"
	mu.Lock()
	if !on {
		scopeStopLocked(time.Now())
		touchLocked()
		mu.Unlock()
		return
	}
	if scope.on || scope.arming || mode != "idle" {
		mu.Unlock()
		http.Error(w, "busy", http.StatusConflict)
		return
	}
	wait := recWait
	if r.URL.Query().Has("delay") {
		wait, _ = strconv.Atoi(r.URL.Query().Get("delay"))
	}
	if wait = max(0, min(wait, 10000)); wait > 0 {
		scope.arming = true
	}
	touchLocked()
	mu.Unlock()
	start := func() {
		box, title, dpi := frontBox(), focusTitle(), screenDPI()
		sw, sh := screenSize()
		// This program's own page is in front as often as not: the button was pressed on it. Then it is the whole
		// screen that is meant - but not where the page itself stands on the screen that is read: it would be read with
		// the rest, and the pointer walked over it.
		own := strings.Contains(strings.ToUpper(title), pageMark)
		in := own && box[2] > 0 && box[0] < sw && box[1] < sh && box[0]+box[2] > 0 && box[1]+box[3] > 0
		if own {
			box, title = [4]int{}, ""
		}
		mu.Lock()
		defer mu.Unlock()
		if wait > 0 && !scope.arming {
			return // called off while it waited
		}
		scope.arming = false
		switch {
		case in:
			scope.msg = "NOT BEGUN: THIS PAGE IS ON THE SCREEN TO BE READ. ASK ON THE HALO, IN THE WINDOW TO LOOK OVER: A CORNER, THEN 1"
			log.Printf("scope      (page)  %s", strings.ToLower(scope.msg))
			touchLocked()
		case !scopeStartLocked(box, title, dpi, time.Now(), "(page)"):
			touchLocked()
		}
	}
	if wait > 0 {
		go func() {
			time.Sleep(time.Duration(wait) * time.Millisecond)
			start()
		}()
		return
	}
	start()
}

// LOCK from the page: on, at once - or after a wait, where one is asked for; or off.
func handleLock(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	if r.URL.Query().Get("on") == "1" {
		wait := recWait
		if r.URL.Query().Has("delay") {
			wait, _ = strconv.Atoi(r.URL.Query().Get("delay"))
		}
		if !lockStartLocked(max(0, min(wait, 10000)), "(page)  lock") {
			http.Error(w, "busy", http.StatusConflict)
		}
		return
	}
	if mode == "rec" {
		endRecLocked("FROM THE PAGE")
	}
}

// LOAD from the page: the box's print, as it is.
func handleLoad(w http.ResponseWriter, r *http.Request) {
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		http.Error(w, "too long", http.StatusRequestEntityTooLarge)
		return
	}
	text := string(b)
	if s := ""; json.Unmarshal(b, &s) == nil { // the page sends it as it sends everything: as JSON
		text = s
	}
	sw, sh := screenSize()
	mu.Lock()
	defer mu.Unlock()
	ok := kitLoadLocked(text, "the page", sw, sh)
	w.Header().Set("Content-Type", "application/json")
	if !ok {
		w.WriteHeader(http.StatusUnprocessableEntity)
	}
	json.NewEncoder(w).Encode(map[string]any{"ok": ok, "msg": kit.said, "errs": kit.errs})
}

// SEND from the page: that list, after the wait set for a run.
func handleSend(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.URL.Query().Get("id"))
	mu.Lock()
	defer mu.Unlock()
	delay := playWait
	if r.URL.Query().Has("delay") {
		delay, _ = strconv.Atoi(r.URL.Query().Get("delay"))
	}
	if !sendStartLocked(id, max(0, min(delay, 10000)), "(page)") {
		http.Error(w, "nothing to send, or busy", http.StatusConflict)
	}
}

// The page gives a routine or a list another name, or throws it away.
func handleList(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	id, _ := strconv.Atoi(q.Get("id"))
	mu.Lock()
	defer mu.Unlock()
	if kitListLocked(id) == nil {
		http.Error(w, "no such list", http.StatusNotFound)
		return
	}
	if q.Has("drop") {
		if send.on && send.list != nil && send.list.ID == id {
			http.Error(w, "busy", http.StatusConflict)
			return
		}
		cut := func(ls []*cmdList) []*cmdList {
			out := ls[:0]
			for _, l := range ls {
				if l.ID != id {
					out = append(out, l)
				}
			}
			return out
		}
		kit.routines, kit.lists = cut(kit.routines), cut(kit.lists)
		haloForgetLocked(id)
		kitSaveLocked()
		touchLocked()
		return
	}
	if q.Has("name") && !kitRenameLocked(id, q.Get("name")) {
		http.Error(w, "a name wants a letter or two", http.StatusBadRequest)
	}
}
