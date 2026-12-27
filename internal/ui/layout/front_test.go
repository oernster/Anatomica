package layout

import (
	"image"
	"testing"

	"remarkablepro-common/domain/surface"

	"anatomica/internal/application"
)

// FR-001, FR-022: the structure of the day, the first tile and the last stand where the approved
// drawing has them in each layout; no part leaves its box and no box lies over another.
func TestTheFrontPageIsThatOfTheDrawing(t *testing.T) {
	t.Parallel()
	for l, want := range map[surface.Layout]struct{ day, picture, first, art, last image.Rectangle }{
		surface.Landscape: {rect(40, 152, 640, 1290), rect(60, 236, 600, 520), rect(704, 152, 336, 633), rect(720, 168, 304, 487), rect(1784, 809, 336, 633)},
		surface.Portrait:  {rect(60, 152, 1500, 560), rect(80, 172, 600, 480), rect(60, 736, 357, 610), rect(76, 752, 325, 464), rect(1203, 1370, 357, 610)},
	} {
		g := For(l)
		if len(g.Front) != len(application.Subjects) {
			t.Fatalf("%s: %d tiles", l, len(g.Front))
		}
		first, last := g.Front[0], g.Front[len(g.Front)-1]
		for what, of := range map[string][2]image.Rectangle{
			"the day": {g.Day.Box, want.day}, "its picture": {g.Day.Picture, want.picture},
			"the first tile": {first.Box, want.first}, "its drawing": {first.Art, want.art}, "the last tile": {last.Box, want.last},
		} {
			if of[0] != of[1] {
				t.Errorf("%s: %s is at %v, not %v", l, what, of[0], of[1])
			}
		}
		if d := g.Day; !d.Picture.In(d.Box) || d.Told.X < d.Box.Min.X || d.Told.X+d.Told.Room > d.Box.Max.X || d.Foot > d.Credit.TitleY || d.Credit.TitleY > d.Box.Max.Y {
			t.Errorf("%s: a part of the structure of the day leaves it", l)
		}
		boxes := []image.Rectangle{g.Day.Box}
		for i, f := range g.Front {
			if !f.Art.In(f.Box) || f.NameY < f.Art.Max.Y || f.UnderY < f.NameY || f.UnderY > f.Box.Max.Y || f.Box.Max.Y > g.NavRule {
				t.Errorf("%s: the parts of tile %d leave it", l, i)
			}
			for _, o := range boxes {
				if f.Box.Overlaps(o) {
					t.Errorf("%s: %v and %v overlap", l, f.Box, o)
				}
			}
			boxes = append(boxes, f.Box)
		}
	}
}
