package paint

import (
	"image"
	"slices"
)

// mark is where the line of a name ends: well inside one of its parts, in one half of the picture
// where any of them is seen there. seen says that there is such a place.
type mark struct {
	parts []int
	half  image.Rectangle
	at    image.Point
	seen  bool
}

// marksOf finds the places of some names in a piece of a picture by its map.
func marksOf(parts *image.Gray16, piece image.Rectangle, of []mark) []mark {
	by := map[uint16][]int{} // the names a part belongs to
	for i, m := range of {
		for _, n := range m.parts {
			by[uint16(n)] = append(by[uint16(n)], i)
		}
	}
	seen := make([][]image.Point, len(of))
	for y := piece.Min.Y; y < piece.Max.Y; y++ {
		for x := piece.Min.X; x < piece.Max.X; x++ {
			if n := numberAt(parts, x, y); n > 0 {
				for _, i := range by[n] {
					seen[i] = append(seen[i], image.Pt(x, y))
				}
			}
		}
	}
	for i := range of {
		of[i].find(parts, piece, seen[i])
	}
	return of
}

// find puts the mark at the point of some that has most of its parts round it, near their middle.
func (m *mark) find(parts *image.Gray16, piece image.Rectangle, all []image.Point) {
	const tries, clear, off = 300, 3, 0.05 // what the room round a point and its way from the middle count
	if inside := slices.Collect(func(yield func(image.Point) bool) {
		for _, p := range all {
			if p.In(m.half) && !yield(p) {
				return
			}
		}
	}); len(inside) > 0 {
		all = inside
	}
	if len(all) == 0 {
		return
	}
	mid := middle(all)
	best := 0.0
	for i := 0; i < len(all); i += max(1, len(all)/tries) {
		p := all[i]
		score := clear*float64(m.round(parts, piece, p)) - off*float64(abs(p.X-mid.X)+abs(p.Y-mid.Y))
		if !m.seen || score > best {
			best, m.at, m.seen = score, p, true
		}
	}
}

// round is how far the parts reach round a point on every side.
func (m *mark) round(parts *image.Gray16, piece image.Rectangle, p image.Point) int {
	const most = 40
	mine := func(x, y int) bool {
		return image.Pt(x, y).In(piece) && slices.Contains(m.parts, int(numberAt(parts, x, y)))
	}
	for r := 1; r < most; r++ {
		for i := -r; i <= r; i++ {
			if !mine(p.X+i, p.Y-r) || !mine(p.X+i, p.Y+r) || !mine(p.X-r, p.Y+i) || !mine(p.X+r, p.Y+i) {
				return r
			}
		}
	}
	return most
}

// middle is the point half of some lie before, each way.
func middle(of []image.Point) image.Point {
	xs, ys := make([]int, len(of)), make([]int, len(of))
	for i, p := range of {
		xs[i], ys[i] = p.X, p.Y
	}
	slices.Sort(xs)
	slices.Sort(ys)
	return image.Pt(xs[len(xs)/2], ys[len(ys)/2])
}

func abs(n int) int { return max(n, -n) }
