package paint

import (
	"cmp"
	"image"
	"math"
	"slices"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"anatomica/internal/application"
	"anatomica/internal/ui/theme"
)

// namedAt is a name beside a picture with the point in it that its line goes to.
type namedAt struct {
	name   string
	at     image.Point
	number int    // 0 for none
	over   [2]int // how much of the picture lies between it and each side
	lines  []string
	px     int
	y      int // the middle of its lines
}

// How the names beside a picture are set.
const (
	neighbourPx, neighbourLeast = 36, 30
	besideLines                 = 2
	besideAir                   = 22 // between two names, one over the other
	besideStep                  = 4  // more than the size from line to line
	nameToPicture               = 26 // from a name's room to the picture
	nameToLine                  = 8  // from a name to its line
	aNumber                     = atlas.NumberReach*2 + 10
)

// leastSquare is the least the clear square round a point must be, in points of the picture as it is
// read, so that the mark on it is on the part meant.
const leastSquare = 5

// partCover is how much of a picture each of its parts takes and widestIn what bounds.
type partCover struct {
	points int
	in     image.Rectangle
}

// partCovers measures the parts of a map up to a number.
func partCovers(parts *image.Gray16, most int) []partCover {
	out := make([]partCover, most+1)
	size := parts.Rect.Size()
	for y := range size.Y {
		row := parts.Pix[y*parts.Stride:]
		for x := range size.X {
			if n := int(row[2*x])<<8 | int(row[2*x+1]); n > 0 && n <= most {
				c := &out[n]
				if c.points == 0 {
					c.in = image.Rect(x, y, x+1, y+1)
				}
				c.points++
				c.in.Min.X, c.in.Max.X, c.in.Max.Y = min(c.in.Min.X, x), max(c.in.Max.X, x+1), y+1
			}
		}
	}
	return out
}

// widestIn is the middle of the largest square that lies in a part, the one nearest the middle of
// its bounds where there are several, with its side.
func widestIn(parts *image.Gray16, part int, in image.Rectangle) (at image.Point, side int) {
	mid := in.Min.Add(in.Size().Div(2))
	near := math.MaxInt
	above := make([]int, in.Dx()+1) // the squares that end on the row before
	for y := in.Min.Y; y < in.Max.Y; y++ {
		left, corner := 0, 0
		for x := in.Min.X; x < in.Max.X; x++ {
			i := x - in.Min.X + 1
			here := 0
			if int(parts.Gray16At(x, y).Y) == part {
				here = 1 + min(left, above[i], corner)
			}
			corner, above[i], left = above[i], here, here
			p := image.Pt(x-here/2, y-here/2)
			off := p.Sub(mid)
			if away := off.X*off.X + off.Y*off.Y; here > side || here == side && here > 0 && away < near {
				at, side, near = p, here, away
			}
		}
	}
	return at, side
}

// namePoints finds where in a picture that stands at in the names go: what the page is about first,
// then the structures with a page and last what only the model names, each by how much of the
// picture it takes.
func (p *Painter) namePoints(view string, in image.Rectangle, of []application.NamedPart, most int) (out []namedAt) {
	if p.bodies == nil || in.Empty() || len(of) == 0 {
		return nil
	}
	r, err := p.bodies.whole(view)
	if err != nil {
		p.bodies.from.Log.Printf("the names of %s: %v", view, err)
		return nil
	}
	last := 0
	for _, n := range of {
		last = max(last, slices.Max(n.Parts))
	}
	all := partCovers(r.parts, last)
	type found struct {
		application.NamedPart
		part, points int
	}
	var some []found
	for _, n := range of {
		best := slices.MaxFunc(n.Parts, func(a, b int) int { return cmp.Compare(all[a].points, all[b].points) })
		if all[best].points > 0 {
			some = append(some, found{n, best, all[best].points})
		}
	}
	rank := func(f found) int {
		switch {
		case f.Itself:
			return 0
		case f.Known:
			return 1
		}
		return 2
	}
	slices.SortStableFunc(some, func(a, b found) int { return cmp.Or(rank(a)-rank(b), b.points-a.points) })
	scale := float64(in.Dx()) / float64(r.parts.Rect.Dx())
	for _, f := range some {
		if len(out) == most {
			break
		}
		if at, side := widestIn(r.parts, f.part, all[f.part].in); side >= leastSquare {
			out = append(out, namedAt{name: f.Name, over: beyond(r.parts, f.part, at), at: in.Min.Add(image.Pt(int(float64(at.X)*scale), int(float64(at.Y)*scale)))})
		}
	}
	return out
}

// beyond is how many points of other parts lie to the left and to the right of one in a part.
func beyond(parts *image.Gray16, part int, at image.Point) (over [2]int) {
	for x := range parts.Rect.Dx() {
		if n := int(parts.Gray16At(x, at.Y).Y); n > 0 && n != part {
			if x < at.X {
				over[0]++
			} else {
				over[1]++
			}
		}
	}
	return over
}

// nameSides puts names to the left and to the right of a picture, so many at each side at the most:
// each to the side with the least of the other parts before it, then to the one its point is
// nearer, else to the other. One that neither has room for is left out, so that none lies over
// another.
func (s *sheet) nameSides(of []namedAt, in image.Rectangle, column atlas.Column, each int, numbers bool) (sides [2][]namedAt) {
	mid := in.Min.X + in.Dx()/2
	tall := [2]int{}
	rooms := [2]int{in.Min.X - nameToPicture - column.X, column.X + column.Room - in.Max.X - nameToPicture}
	for _, n := range of {
		side := 0
		if n.over[1] < n.over[0] || n.over[1] == n.over[0] && n.at.X >= mid {
			side = 1
		}
		for _, side := range []int{side, 1 - side} {
			room := rooms[side]
			if numbers {
				room -= aNumber
			}
			n.lines, n.px = s.InLines(n.name, room, neighbourPx, neighbourLeast, besideLines)
			wide := slices.ContainsFunc(n.lines, func(l string) bool { return s.WidthOf(l, n.px, canvas.SansBold) > room })
			if !wide && len(n.lines) <= besideLines && len(sides[side]) < each && tall[side]+n.tall() <= in.Dy() {
				sides[side] = append(sides[side], n)
				tall[side] += n.tall() + besideAir
				break
			}
		}
	}
	return sides
}

func (n namedAt) tall() int { return len(n.lines) * (n.px + besideStep) }

// spreadNames moves the names of one side off each other, each as near to its point as they let it,
// between top and foot.
func spreadNames(of []namedAt, top, foot int) {
	slices.SortStableFunc(of, func(a, b namedAt) int { return a.at.Y - b.at.Y })
	low := top
	for i := range of {
		half := of[i].tall() / 2
		of[i].y = max(of[i].at.Y, low+half)
		low = of[i].y + half + besideAir
	}
	high := foot
	for i := len(of) - 1; i >= 0; i-- {
		half := of[i].tall() / 2
		of[i].y = min(of[i].y, high-half)
		high = of[i].y - half - besideAir
	}
}

// structureNames names parts of a picture that stands at in within a column, each with a line to the part
// (FR-041); so many at each side at the most. With numbers each has one at both ends of its line
// (FR-043).
func (p *Painter) structureNames(s *sheet, view string, in image.Rectangle, column atlas.Column, of []application.NamedPart, each int, numbers bool) {
	sides := s.nameSides(p.namePoints(view, in, of, len(of)), in, column, each, numbers)
	number := 0
	for i := range sides {
		spreadNames(sides[i], in.Min.Y, in.Max.Y)
		for k := range sides[i] {
			if numbers {
				number++
				sides[i][k].number = number
			}
		}
	}
	const elbow, white, black, ring, inner = 40, 9, 4, 9, 5
	type line struct{ from, turn, to [2]float64 }
	var lines []line
	for i, side := range sides {
		way, edge := 1, in.Min.X-nameToPicture
		if i == 1 {
			way, edge = -1, in.Max.X+nameToPicture
		}
		for _, n := range side {
			start := edge + way*nameToLine
			turn := start + way*min(elbow, max(0, way*(n.at.X-start))/2)
			lines = append(lines, line{pointAt(start, n.y), pointAt(turn, n.y), pointAt(n.at.X, n.at.Y)})
		}
	}
	for _, stroke := range []struct {
		wide float64
		on   bool // black
	}{{white, false}, {black, true}} {
		col := theme.White
		if stroke.on {
			col = theme.Black
		}
		for _, l := range lines {
			screens.Strokes(s.Canvas, col, stroke.wide, points{l.from, l.turn, l.to})
		}
	}
	for i, side := range sides {
		for _, n := range side {
			if n.number > 0 {
				s.Numbered(n.at, n.number)
			} else {
				s.Disc(float64(n.at.X), float64(n.at.Y), ring, theme.Black)
				s.Disc(float64(n.at.X), float64(n.at.Y), inner, theme.White)
			}
			s.besideLabel(n, in, i == 1)
		}
	}
}

func pointAt(x, y int) [2]float64 { return [2]float64{float64(x), float64(y)} }

// besideLabel writes a name at its side of a picture, its number at the end next to its line.
func (s *sheet) besideLabel(n namedAt, in image.Rectangle, right bool) {
	x, a, way := in.Min.X-nameToPicture, canvas.End, -1
	if right {
		x, a, way = in.Max.X+nameToPicture, canvas.Start, 1
	}
	if n.number > 0 {
		s.Numbered(image.Pt(x+way*atlas.NumberReach, n.y), n.number)
		x += way * aNumber
	}
	step := n.px + besideStep
	y := n.y - (len(n.lines)-1)*step/2 + screens.LabelDrop(n.px)
	for i, l := range n.lines {
		s.Say(l, image.Pt(x, y+i*step), n.px, canvas.SansBold, theme.Black, a)
	}
}
