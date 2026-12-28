package layout

import (
	"image"
	"testing"

	"remarkablepro-common/domain/surface"
)

// FR-025, FR-032, FR-038: the parts of the pages of the body stand under the title and above the strip
// of buttons in both layouts, none over another; the largest where the approved drawings have them.
func TestThePagesOfTheBody(t *testing.T) {
	t.Parallel()
	for l, want := range map[surface.Layout]struct{ figure, layer, card, origin image.Rectangle }{
		surface.Landscape: {image.Rect(384, 200, 936, 1262), rect(1320, 150, 800, 84), rect(40, 150, 677, 640), rect(40, 150, 1030, 830)},
		surface.Portrait:  {image.Rect(474, 200, 1146, 1300), rect(60, 1320, 288, 88), rect(60, 150, 484, 520), rect(60, 150, 1500, 660)},
	} {
		g := For(l)
		b := g.Body
		x, w := g.Across()
		if b.Figure != want.figure || b.Layers[0] != want.layer || b.Region.Cards[0] != want.card || b.Origin[0].Box != want.origin {
			t.Errorf("%s: %v, %v, %v, %v", l, b.Figure, b.Layers[0], b.Region.Cards[0], b.Origin[0].Box)
		}
		whole := append([]image.Rectangle{b.Figure}, b.Layers...)
		for what, parts := range map[string][]image.Rectangle{
			"a layer": append(whole, b.Sides...), "a region": b.Region.Cards, "a list": b.List.Rows, "the origin": {b.Origin[0].Box, b.Origin[1].Box}, "the quiz": append([]image.Rectangle{b.Quiz.Figure, rect(b.Quiz.Names.X, b.Quiz.Top, b.Quiz.Names.Room, b.Quiz.Foot-b.Quiz.Top)}, b.Quiz.Sorts...),
		} {
			for i, r := range parts {
				if !r.In(image.Rect(x, 0, x+w, g.End())) {
					t.Errorf("%s: %s: %v leaves the page", l, what, r)
				}
				for _, o := range parts[:i] {
					if r.Overlaps(o) {
						t.Errorf("%s: %s: %v lies over %v", l, what, r, o)
					}
				}
			}
		}
		for _, o := range b.Origin {
			if !o.Picture.In(o.Box) || !o.Lead.In(o.Box) || o.Words.X < o.Picture.Max.X || o.Foot > o.Box.Max.Y || o.Picture.Overlaps(o.Lead) {
				t.Errorf("%s: a part of the box of a body leaves it: %+v", l, o)
			}
		}
		if b.Sided() != g.Wide() || len(b.List.Rows) == 0 {
			t.Errorf("%s: the sides have buttons of their own: %v; a list has %d rows", l, b.Sided(), len(b.List.Rows))
		}
	}
}
