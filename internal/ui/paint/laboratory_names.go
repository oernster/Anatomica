package paint

import (
	"image"
	"math"
	"strings"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
)

// nearest is how far a box is from the nearest of some points.
func nearest(b image.Rectangle, of [][2]float64) float64 {
	least := math.Inf(1)
	for _, p := range of {
		x, y := min(max(p[0], float64(b.Min.X)), float64(b.Max.X)), min(max(p[1], float64(b.Min.Y)), float64(b.Max.Y))
		least = min(least, math.Hypot(p[0]-x, p[1]-y))
	}
	return least
}

// closely fills a line in, so that no two of its points are far apart.
func closely(line [][2]float64) (out [][2]float64) {
	const apart = 6
	for i, q := range line {
		if i > 0 {
			p := line[i-1]
			steps := math.Ceil(math.Hypot(q[0]-p[0], q[1]-p[1]) / apart)
			for n := 1.0; n < steps; n++ {
				out = append(out, [2]float64{p[0] + (q[0]-p[0])*n/steps, p[1] + (q[1]-p[1])*n/steps})
			}
		}
		out = append(out, q)
	}
	return out
}

// lineNamed writes the name of a line beside it: at the place given where that is clear and nearer to
// this line than to any other, else at the nearest such place along the line. Where lines run
// together all the way there is none; the name then stands as near to its place as it can, behind a
// piece of its line that tells whose it is.
func (s *sheet) lineNamed(crowd *atlas.Crowd, name string, at [2]float64, style lineStyle, own, others [][2]float64) {
	const air, up, down, thick = 10, 27, 8, 5
	w := s.WidthOf(name, plotPx, canvas.SansBold)
	clear := func(b image.Rectangle) bool {
		if !b.In(crowd.Room) {
			return false
		}
		for _, t := range crowd.Taken {
			if b.Overlaps(t) {
				return false
			}
		}
		mine, other := nearest(b, own), nearest(b, others)
		return mine > thick && other > thick && mine < other
	}
	least, best := math.Inf(1), image.Rectangle{}
	for _, p := range own {
		x, y := int(p[0]), int(p[1])
		for _, corner := range [...]image.Point{
			{x - w/2, y + air}, {x - w/2, y - air - up - down}, // under it, over it
			{x + air, y + air}, {x - air - w, y - air - up - down}, {x + air, y - air - up - down}, {x - air - w, y + air},
		} {
			b := image.Rectangle{Min: corner, Max: corner.Add(image.Pt(w, up+down))}
			if far := math.Hypot(p[0]-at[0], p[1]-at[1]); far < least && clear(b) {
				least, best = far, b
			}
		}
	}
	if best.Empty() {
		const spaces, long, over = 6, 60, 10
		before := len(crowd.Taken)
		s.Beside(crowd, strings.Repeat(" ", spaces)+name, at, plotPx, canvas.SansBold, besideLine...)
		if len(crowd.Taken) > before {
			b := crowd.Taken[before]
			y := float64(b.Max.Y - down - over)
			s.stroked(style, [][2]float64{{float64(b.Min.X), y}, {float64(b.Min.X + long), y}})
		}
		return
	}
	crowd.Taken = append(crowd.Taken, best)
	s.Haloed(name, image.Pt(best.Min.X, best.Max.Y-down), plotPx, canvas.SansBold, canvas.Start)
}
