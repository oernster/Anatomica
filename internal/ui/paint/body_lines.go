package paint

import (
	"image"
	"math"
	"slices"

	"remarkablepro-common/ui/atlas"
)

// marked is a name beside a figure with the place of its part: at is its place among all of them, y
// the height it stands at.
type marked struct {
	name string
	to   image.Point
	at   int
	y    int
}

// The line from a name to its part: how far from the name it starts, how far it runs level; how
// near another's part it may pass.
const lineAir, elbow, besidePart = 12, 40, 16

// way is that line for a name at the edge of the figure; side is -1 left of it.
func (m marked) way(c atlas.Column, side int) points {
	from, y := float64(c.X-side*lineAir), float64(m.y)
	return points{{from, y}, {from - float64(side*elbow), y}, {float64(m.to.X), float64(m.to.Y)}}
}

// spread gives names a height each: that of its part as nearly as the others let it, none nearer
// another than gap. They stand in the order of their parts except for those whose lines would then
// meet or run over another's part.
func spread(of []marked, c atlas.Column, side, low, high, gap int) []marked {
	slices.SortStableFunc(of, func(a, b marked) int { return a.to.Y - b.to.Y })
	placed(of, low, high, gap)
	for range of {
		for i := 1; i < len(of); i++ {
			other := slices.Clone(of)
			other[i-1], other[i] = other[i], other[i-1]
			placed(other, low, high, gap)
			if tangles(other, c, side) < tangles(of, c, side) {
				copy(of, other)
			}
		}
	}
	return of
}

// placed gives names their heights in the order they have.
func placed(of []marked, low, high, gap int) {
	for i := range of {
		of[i].y = max(of[i].to.Y, low)
		if i > 0 {
			of[i].y = max(of[i].y, of[i-1].y+gap)
		}
	}
	for i := len(of) - 1; i >= 0; i-- {
		of[i].y = min(of[i].y, high)
		if i < len(of)-1 {
			of[i].y = min(of[i].y, of[i+1].y-gap)
		}
	}
}

// tangles counts the lines of some names that meet another or run over the part of another.
func tangles(of []marked, c atlas.Column, side int) (n int) {
	for i, a := range of {
		for j, b := range of {
			p, q := a.way(c, side), b.way(c, side)
			if i != j && min(distance(p[0], p[1], q[2]), distance(p[1], p[2], q[2])) < besidePart {
				n++
			}
			if i < j && meet(p[1], p[2], q[1], q[2]) {
				n++
			}
		}
	}
	return n
}

// distance is how far a point is from a line between two.
func distance(from, to, p [2]float64) float64 {
	dx, dy := to[0]-from[0], to[1]-from[1]
	along := 0.0
	if long := dx*dx + dy*dy; long > 0 {
		along = min(max(((p[0]-from[0])*dx+(p[1]-from[1])*dy)/long, 0), 1)
	}
	return math.Hypot(p[0]-from[0]-along*dx, p[1]-from[1]-along*dy)
}

// meet reports whether two lines cross.
func meet(a, b, c, d [2]float64) bool {
	side := func(p, q, r [2]float64) bool { return (q[0]-p[0])*(r[1]-p[1]) > (q[1]-p[1])*(r[0]-p[0]) }
	return side(a, b, c) != side(a, b, d) && side(c, d, a) != side(c, d, b)
}
