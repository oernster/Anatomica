package sources

import (
	"image"
	"slices"

	"anatomica/internal/domain/body"
)

// Touchable are the structures a quiz may ask for (FR-103), each with the picture it is largest in. In
// every room a page has for the picture a square of so many pixels lies whole within one of its parts,
// and the picture has another named part to touch instead. No picture of a thing by itself is asked in,
// since nothing round it tells where it is; no structure is of the reproductive system, as with
// the structure of the day.
func Touchable(of *body.List, read func(view string) (*image.Gray, *image.Gray16, error), rooms []image.Point, least float64) (out []body.Ask, err error) {
	largest, in, alone := map[string]float64{}, map[string]string{}, map[string]bool{}
	for _, s := range of.All() {
		alone[s.Alone], alone[body.BackOf(s.Alone)] = true, true
	}
	for _, v := range of.Views.All() {
		if alone[v.ID] {
			continue
		}
		_, parts, err := read(v.ID)
		if err != nil {
			return nil, err
		}
		scale := scaleIn(parts.Rect.Size(), rooms)
		for n, side := range squares(parts) {
			part := v.Part(n)
			if part == nil {
				continue
			}
			for _, id := range part.Of {
				if size := float64(side) * scale; size >= least && size > largest[id] && slices.ContainsFunc(v.Parts, func(p body.Part) bool { return p.Name != "" && !slices.Contains(p.Of, id) }) {
					largest[id], in[id] = size, v.ID
				}
			}
		}
	}
	for _, s := range of.All() {
		if view := in[s.ID]; view != "" && !slices.Contains(s.Systems, body.Reproductive) {
			out = append(out, body.Ask{Structure: s.ID, View: view})
		}
	}
	return out, nil
}

// scaleIn is how much a picture grows in the room where it grows least.
func scaleIn(size image.Point, rooms []image.Point) float64 {
	scale := 0.0
	for i, r := range rooms {
		fits := min(float64(r.X)/float64(size.X), float64(r.Y)/float64(size.Y))
		if i == 0 || fits < scale {
			scale = fits
		}
	}
	return scale
}

// squares is the side of the largest square that lies whole within each part of a map, in its points.
func squares(parts *image.Gray16) map[int]int {
	size, out := parts.Rect.Size(), map[int]int{}
	over, row := make([]int, size.X+1), make([]int, size.X+1) // the squares that end at each point
	number := func(x, y int) int { return int(parts.Gray16At(parts.Rect.Min.X+x, parts.Rect.Min.Y+y).Y) }
	for y := range size.Y {
		for x := range size.X {
			n, side := number(x, y), 0
			if n > 0 {
				side = 1
				if x > 0 && y > 0 && number(x-1, y) == n && number(x, y-1) == n && number(x-1, y-1) == n {
					side += min(row[x], over[x+1], over[x])
				}
				out[n] = max(out[n], side)
			}
			row[x+1] = side
		}
		over, row = row, over
	}
	return out
}
