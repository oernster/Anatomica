package paint

import (
	"image"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"anatomica/internal/application"
	"anatomica/internal/ui/theme"
)

// wholeOf is a picture as it was read; false where it cannot be, which was logged when it was drawn.
func (p *Painter) wholeOf(view string) (read, bool) {
	if p.bodies == nil {
		return read{}, false
	}
	r, err := p.bodies.whole(view)
	return r, err == nil
}

// piece is what a layer shows of its picture: empty for the whole, else the parts it is drawn closer
// round with some of the body beside them, in the shape of the room it has.
func (p *Painter) piece(of application.BodyPage, room image.Rectangle) image.Rectangle {
	const aside, over = 75, 17
	r, ok := p.wholeOf(of.Figure.View)
	if len(of.Closer) == 0 || !ok {
		return image.Rectangle{}
	}
	within := map[uint16]bool{}
	for _, n := range of.Closer {
		within[uint16(n)] = true
	}
	var box image.Rectangle
	size := r.parts.Rect.Size()
	for y := range size.Y {
		for x := range size.X {
			if within[numberAt(r.parts, x, y)] {
				box = box.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	if box.Empty() {
		return box
	}
	box = image.Rect(box.Min.X-aside, box.Min.Y-over, box.Max.X+aside, box.Max.Y+over)
	wide, high := box.Dx(), box.Dy()
	wide, high = max(wide, high*room.Dx()/room.Dy()), max(high, wide*room.Dy()/room.Dx())
	from, to := span(box.Min.X, box.Max.X, wide, size.X)
	top, foot := span(box.Min.Y, box.Max.Y, high, size.Y)
	return image.Rect(from, top, to, foot)
}

// span is so much of a line of most about what stands from one place to another.
func span(from, to, wide, most int) (int, int) {
	wide = min(wide, most)
	start := min(max((from+to-wide)/2, 0), most-wide)
	return start, start + wide
}

func numberAt(parts *image.Gray16, x, y int) uint16 {
	i := parts.PixOffset(parts.Rect.Min.X+x, parts.Rect.Min.Y+y)
	return uint16(parts.Pix[i])<<8 | uint16(parts.Pix[i+1])
}

// WhereWhole is where the whole picture of a layer would stand if its piece in a place did not end:
// the place in which PartAt finds a part of it.
func (p *Painter) WhereWhole(of application.BodyPage, at image.Rectangle) image.Rectangle {
	r, ok := p.wholeOf(of.Figure.View)
	piece := p.piece(of, p.g.Body.Figure)
	if !ok || piece.Empty() {
		return at
	}
	scale := float64(at.Dx()) / float64(piece.Dx())
	of0 := at.Min.Sub(image.Pt(int(float64(piece.Min.X)*scale), int(float64(piece.Min.Y)*scale)))
	size := r.parts.Rect.Size()
	return image.Rectangle{Max: image.Pt(int(float64(size.X)*scale), int(float64(size.Y)*scale))}.Add(of0)
}

// Of a name beside a figure: its size, how far one is from the next at least and how tall its place
// to tap is.
const (
	besidePx   = atlas.LongPx - 8
	besideGap  = 82
	besideTall = 78
)

// namesBeside writes the names on both sides of a figure that stands at in, each joined by a line to
// its part.
func (p *Painter) namesBeside(s *sheet, of application.BodyPage, piece, in image.Rectangle) {
	g, sides := p.g.Body, p.marked(of, piece, in)
	for i, c := range []atlas.Column{g.Left, g.Right} {
		side := 2*i - 1
		for _, m := range spread(sides[i], c, side, g.Top, g.Foot, besideGap) {
			s.beside(m, c, side)
		}
	}
}

// marked are the names left and right of a figure that stands at in with the places of their parts.
// One whose part cannot be seen is left out.
func (p *Painter) marked(of application.BodyPage, piece, in image.Rectangle) (sides [2][]marked) {
	r, ok := p.wholeOf(of.Figure.View)
	if !ok {
		return sides
	}
	if piece.Empty() {
		piece = image.Rectangle{Max: r.parts.Rect.Size()}
	}
	mid := piece.Min.X + piece.Dx()/2
	left, right := image.Rect(piece.Min.X, piece.Min.Y, mid, piece.Max.Y), image.Rect(mid, piece.Min.Y, piece.Max.X, piece.Max.Y)
	all := marksOf(r.parts, piece, append(asked(of.Left, left), asked(of.Right, right)...))
	for i, m := range all {
		if !m.seen {
			continue
		}
		side, names, n := 0, of.Left, i
		if i >= len(of.Left) {
			side, names, n = 1, of.Right, i-len(of.Left)
		}
		sides[side] = append(sides[side], marked{name: names[n].Name, to: standing(m.at, piece, in), at: i})
	}
	return sides
}

// standing is where a point of a piece of a picture that stands at in is on the page.
func standing(at image.Point, piece, in image.Rectangle) image.Point {
	scale := float64(in.Dx()) / float64(piece.Dx())
	return in.Min.Add(image.Pt(int(float64(at.X-piece.Min.X)*scale), int(float64(at.Y-piece.Min.Y)*scale)))
}

// asked are the parts of some names, each sought first in one half of the picture.
func asked(of []application.Beside, half image.Rectangle) (out []mark) {
	for _, b := range of {
		out = append(out, mark{parts: b.Parts, half: half})
	}
	return out
}

// beside writes one name at the edge of the figure out to its side, which is a place to tap, joined to
// its part.
func (s *sheet) beside(m marked, c atlas.Column, side int) {
	box := image.Rect(c.X, m.y-besideTall/2, c.X+c.Room, m.y+besideTall/2)
	if side < 0 {
		box = box.Sub(image.Pt(c.Room, 0))
	}
	anchor := canvas.Start
	if side < 0 {
		anchor = canvas.End
	}
	s.InTwo(m.name, image.Pt(c.X, m.y), c.Room, besidePx, canvas.SansBold, anchor)
	s.joined(m, c, side)
	s.Spot(box, OpenBeside, m.at)
}

// joined is the line from a name to its part.
func (s *sheet) joined(m marked, c atlas.Column, side int) {
	const halo, line, round, edge = 9, 4, 8, 4
	way := m.way(c, side)
	screens.Strokes(s.Canvas, theme.White, halo, way)
	screens.Strokes(s.Canvas, theme.Black, line, way)
	s.Disc(float64(m.to.X), float64(m.to.Y), round+edge/2, theme.Black)
	s.Disc(float64(m.to.X), float64(m.to.Y), round-edge/2, theme.White)
}
