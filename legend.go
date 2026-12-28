// legend.go - the legend: one table of every thing on the screen that has a name, each with the number that clicks it.
//
// Where things stand close together - a row of tools, a block of colours - there is no room beside each for its name.
// The legend has room: it stands in the largest part of the screen where there is nothing at all - no zone, no mark,
// nothing but one flat colour - and lists them, A to Z or in the order they stand on the screen.
//
// It is a mark like the others to the camera - what is under it is put back before a frame is read - and it stands by
// the same rule: only while the screen round it is as it was. But it is large, and something could come up wholly
// under it and never be seen. So it also steps aside, for a moment, whenever anything is pressed, typed, turned or
// moved: whatever comes of that, the camera sees it, and the legend is back only if nothing did.
package main

import (
	"sort"
	"strconv"
	"strings"
)

type legendRow struct {
	Name string `json:"name"`
	X    int    `json:"x"`
	Y    int    `json:"y"`
	Type string `json:"type"`
	mark int    // which mark of the reading it speaks for
}

type overlayLegend struct {
	Rect [4]int      `json:"rect"` // where it stands: x, y, wide, high
	Rows []legendRow `json:"rows"` // what it lists, in the order it lists it
	More int         `json:"more"` // named things it had no room for
	Live bool        `json:"live"` // it stands: the screen is as it was when a place was found for it

	wait   bool    // placed, and not up yet: the camera's next look says whether the place is still empty
	watch  [4]int  // the stretch of screen it stands or falls by: its place, and a little round it
	edge   [3]byte // the colour of its outline - one the ground it stands on does not have
	step   int     // the size of its print
	perCol int     // lines to a column,
	colW   int     // how wide a column is,
	lineH  int     // how tall a line,
	numC   int     // and how many characters the longest number has
}

var (
	legendGround = [3]byte{0xF5, 0xF5, 0xF0}
	legendInk    = [3]byte{0x11, 0x11, 0x11}
	legendEdges  = [][3]byte{{0x11, 0x11, 0x11}, {0xB3, 0x26, 0x1E}, {0x1D, 0x4E, 0xD8}}
)

const (
	legendFew  = 8  // pixels that may differ round the legend before it is taken down: next to none
	legendMost = 90 // names it lists at the most
)

// A place for the legend, and what goes on it: the named marks of a reading, in the order asked for - 1, A to Z; 2, as
// they stand on the screen, top to bottom and left to right. The place is the largest empty stretch of the frame the
// reading was made from that holds them all - or, where none does, the one that holds the most. Where it stood before
// it stays, if that is still empty and still large enough: a legend that jumps about cannot be read. Nothing comes
// back where there is no name to list, or no room for even a few.
func overlayLegendPlace(ms []overlayMark, f *frame, step, dpi, mode int, prev [4]int) *overlayLegend {
	if mode == 0 || f == nil {
		return nil
	}
	fc, k := typeOf(step)
	cw, lineH := fc.w*k, fc.h*k+2*k
	var rows []legendRow
	nameC, numC := 0, 0
	for i := range ms {
		if m := &ms[i]; m.Name != "" {
			rows = append(rows, legendRow{m.Name, m.X, m.Y, m.Type, i})
			nameC, numC = max(nameC, len(m.Name)), max(numC, len(m.Text))
		}
	}
	if len(rows) == 0 {
		return nil
	}
	if mode == 1 {
		sort.SliceStable(rows, func(a, b int) bool { return strings.ToLower(rows[a].Name) < strings.ToLower(rows[b].Name) })
	} else { // as a page is read: the things that stand at about one height are one line of it, left to right
		sort.SliceStable(rows, func(a, b int) bool { return rows[a].Y < rows[b].Y })
		level := max(8, 12*dpi/96)
		for i := 0; i < len(rows); {
			j := i + 1
			for j < len(rows) && rows[j].Y-rows[i].Y <= level {
				j++
			}
			line := rows[i:j]
			sort.SliceStable(line, func(a, b int) bool { return line[a].X < line[b].X })
			i = j
		}
	}
	more := 0
	if len(rows) > legendMost {
		more, rows = len(rows)-legendMost, rows[:legendMost]
	}
	n := len(rows)
	colW := lineH + nameC*cw + 2*cw + numC*cw + cw // the square of colour, the name, room, the number, a little room
	pad := 1 + 2*k

	// the frame in squares: which of them are empty
	cell := max(8, 16*dpi/96)
	gw, gh := f.w/cell, (f.h-overlayShort)/cell
	if gw < 2 || gh < 2 {
		return nil
	}
	free := make([]bool, gw*gh)
	for gy := 0; gy < gh; gy++ {
		for gx := 0; gx < gw; gx++ {
			o := (gy*cell*f.w + gx*cell) * 4
			b0, b1, b2 := f.px[o], f.px[o+1], f.px[o+2]
			flat := true
			for y := 0; y < cell && flat; y += 2 {
				p := o + y*f.w*4
				for x := 0; x < cell; x += 2 {
					if f.px[p+x*4] != b0 || f.px[p+x*4+1] != b1 || f.px[p+x*4+2] != b2 {
						flat = false
						break
					}
				}
			}
			free[gy*gw+gx] = flat
		}
	}
	take := func(r [4]int) { // nothing of the legend goes where a mark is, or by it
		r = clipped(grown(r, 3), gw*cell, gh*cell)
		if r[2] == 0 {
			return
		}
		for gy := r[1] / cell; gy <= (r[1]+r[3]-1)/cell; gy++ {
			for gx := r[0] / cell; gx <= (r[0]+r[2]-1)/cell; gx++ {
				free[gy*gw+gx] = false
			}
		}
	}
	for i := range ms {
		take(ms[i].ring)
		if ms[i].Tag[2] > 0 {
			take(ms[i].Tag)
		}
	}

	// every largest empty rectangle of squares, and how the table would sit in each
	type fit struct {
		x, y, w, h   int // the table, in pixels
		shown, cols  int
		perCol, area int
		stay         bool
	}
	var best fit
	weigh := func(gx, gy, wide, high int) {
		W, H := wide*cell, high*cell
		perCol, cols := (H-2*pad)/lineH, (W-2*pad)/colW
		if perCol < 1 || cols < 1 {
			return
		}
		c := fit{shown: n, area: W * H}
		want := n
		if more > 0 {
			want++ // a line to say how many more there are
		}
		if perCol*cols < want {
			c.shown = perCol*cols - 1
			if c.shown < min(n, 3) {
				return
			}
			want = c.shown + 1
		}
		c.cols = (want + perCol - 1) / perCol
		c.perCol = (want + c.cols - 1) / c.cols
		c.w, c.h = c.cols*colW+2*pad, c.perCol*lineH+2*pad
		c.x, c.y = gx*cell, gy*cell
		if W >= c.w+2*cell { // where there is room to spare it stands a little way in from the edge of the empty stretch
			c.x += cell
		}
		if H >= c.h+2*cell {
			c.y += cell
		}
		if prev[2] > 0 && prev[0] >= gx*cell && prev[1] >= gy*cell && prev[0]+c.w <= gx*cell+W && prev[1]+c.h <= gy*cell+H {
			c.x, c.y, c.stay = prev[0], prev[1], true
		}
		better := c.shown > best.shown || c.shown == best.shown && (c.stay && !best.stay || c.stay == best.stay && c.area > best.area)
		if best.w == 0 || better {
			best = c
		}
	}
	heights := make([]int, gw)
	type bar struct{ x, h int }
	var stack []bar
	for gy := 0; gy < gh; gy++ {
		stack = stack[:0]
		for gx := 0; gx <= gw; gx++ {
			h := 0
			if gx < gw {
				if free[gy*gw+gx] {
					heights[gx]++
				} else {
					heights[gx] = 0
				}
				h = heights[gx]
			}
			start := gx
			for len(stack) > 0 && stack[len(stack)-1].h > h {
				b := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				weigh(b.x, gy-b.h+1, gx-b.x, b.h)
				start = b.x
			}
			if h > 0 && (len(stack) == 0 || stack[len(stack)-1].h < h) {
				stack = append(stack, bar{start, h})
			}
		}
	}
	if best.w == 0 {
		return nil
	}
	lg := &overlayLegend{Rect: [4]int{best.x, best.y, best.w, best.h}, Rows: rows[:best.shown], More: more + n - best.shown,
		step: step, perCol: best.perCol, colW: colW, lineH: lineH, numC: numC, edge: legendEdges[0]}
	lg.watch = clipped(grown(lg.Rect, overlayAround), f.w, f.h)
	for _, e := range legendEdges { // an outline of a colour the ground under it does not have: by its outline the camera knows it
		lg.edge = e
		clash := false
		for x := best.x; x < best.x+best.w && !clash; x += 2 {
			o := (best.y*f.w + x) * 4
			clash = near(f.px[o+2], e[0]) && near(f.px[o+1], e[1]) && near(f.px[o], e[2])
		}
		if !clash {
			break
		}
	}
	return lg
}

func near(a, b byte) bool { return int(a)-int(b) < 40 && int(b)-int(a) < 40 }

// The legend as a picture: the lines given - those whose marks stand - in columns, each a square of its zone's colour,
// its name, and its number set to the right.
func (lg *overlayLegend) draw(rows []legendRow) []byte {
	w, h := lg.Rect[2], lg.Rect[3]
	px := make([]byte, w*h*4)
	fill := func(x0, y0, x1, y1 int, c [3]byte) {
		for y := max(y0, 0); y < min(y1, h); y++ {
			for x := max(x0, 0); x < min(x1, w); x++ {
				i := (y*w + x) * 4
				px[i], px[i+1], px[i+2] = c[2], c[1], c[0]
			}
		}
	}
	fill(0, 0, w, h, lg.edge)
	fill(1, 1, w-1, h-1, legendGround)
	fc, k := typeOf(lg.step)
	cw, pad := fc.w*k, 1+2*k
	line := func(i int, col *[3]byte, name, num string) {
		x, y := pad+i/lg.perCol*lg.colW, pad+i%lg.perCol*lg.lineH
		if col != nil {
			fill(x+2*k, y+3*k, x+lg.lineH-3*k, y+lg.lineH-2*k, *col)
		}
		typeDraw(px, w*4, x+lg.lineH, y+k, name, lg.step, legendInk)
		typeDraw(px, w*4, x+lg.colW-cw-len(num)*cw, y+k, num, lg.step, legendInk)
	}
	for i, r := range rows {
		c := overlayColour(r.Type)
		line(i, &c, r.Name, strconv.Itoa(r.X)+","+strconv.Itoa(r.Y))
	}
	if lg.More > 0 {
		line(len(rows), nil, "+"+strconv.Itoa(lg.More)+" MORE", "")
	}
	return px
}

// whether two pictures are the same over a stretch of the screen, give or take next to nothing
func legendSame(a, b []byte, w int, r [4]int) bool {
	n := 0
	for y := r[1]; y < r[1]+r[3]; y++ {
		i := (y*w + r[0]) * 4
		for j := i; j < i+r[2]*4; j += 4 {
			if a[j] != b[j] || a[j+1] != b[j+1] || a[j+2] != b[j+2] {
				if n++; n > legendFew {
					return false
				}
			}
		}
	}
	return true
}
