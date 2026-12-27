package paint

import (
	"image"
	"strconv"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"anatomica/internal/ui/theme"
)

// What the keys of the photographs start with, before the ID of what they are of.
const (
	ofAMicrograph = "micrograph-"
	ofAPerson     = "portrait-"
	ofAPlate      = "plate-"
)

// pair shows two small photographs, one over the other.
func (p *Painter) pair(s *sheet, r image.Rectangle, of string, ids [2]string) {
	const apart = 14
	at := atlas.Grid(r, 1, len(ids), apart)
	s.Photographs(p.photographs, true, false, atlas.Shown{Key: of + ids[0], Held: true, Box: at[0]}, atlas.Shown{Key: of + ids[1], Held: true, Box: at[1]})
}

// timelineTile shows a mark for each moment of five centuries, down a line.
func (s *sheet) timelineTile(r image.Rectangle, years []int) {
	const (
		low, high, century   = 1500, 2010, 100
		inside, over         = 20, 10 // from the ends of the box to the first year and to the line
		reach, line          = .4, 5  // of the width
		tick, aside, letters = 18, 26, 12
	)
	x := float64(r.Min.X + r.Dx()/2)
	at := func(year int) float64 {
		return float64(r.Min.Y+inside) + float64(year-low)/(high-low)*float64(r.Dy()-inside-inside)
	}
	for _, v := range years {
		if v >= low && v <= high {
			s.Line(x, at(v), x+reach*float64(r.Dx()), at(v), line, theme.Dated)
		}
	}
	s.Line(x, float64(r.Min.Y+over), x, float64(r.Max.Y-over), line, theme.Black)
	for v := low; v < high; v += century {
		s.Line(x-tick, at(v), x, at(v), line, theme.Black)
		s.Say(strconv.Itoa(v), image.Pt(int(x)-aside, int(at(v))+letters), atlas.AxisPx, canvas.Sans, theme.Black, canvas.End)
	}
}

// laboratoryTile shows blood that flows through a channel over light that a lens gathers.
func (s *sheet) laboratoryTile(r image.Rectangle) {
	const top, tall, down, lines = .06, .34, .72, 5 // in shares of the height
	high := float64(r.Dy())
	y := r.Min.Y + int(top*high)
	s.Channel(image.Rect(r.Min.X, y, r.Max.X, y+int(tall*high)), atlas.Flowing{Lines: lines, Way: 1, Liquid: theme.Liquid, Strokes: theme.Strokes})
	s.lens(float64(r.Min.X), float64(r.Max.X), float64(r.Min.Y)+down*high, high)
}

// lens draws one on its axis from one place to another, with three rays that meet behind it.
func (s *sheet) lens(from, to, y, high float64) {
	const (
		half, thick, aside   = .2, .085, .12 // the lens's half height and width; the outer rays
		ray, edge, axis, end = 7, 5, 4, 46
	)
	long := to - from
	x := from + long/2
	s.Line(from, y, to, y, axis, theme.Black)
	s.glass(x, y, half*high, thick*long, edge)
	for _, side := range []float64{-1, 0, 1} {
		off := side * aside * high
		screens.Strokes(s.Canvas, theme.Ray, ray, points{{from, y + off}, {x, y + off}, {to - end, y}})
	}
}

// points are places on a drawing, one after another.
type points = [][2]float64
