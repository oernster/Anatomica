package layout

import (
	"image"
	"testing"

	"remarkablepro-common/domain/surface"
)

// apartOnThePage holds some boxes to the page above its buttons, none over another.
func apartOnThePage(t *testing.T, g Geometry, what string, boxes []image.Rectangle) {
	t.Helper()
	page := image.Rect(0, 0, g.Width, g.NavRule)
	for i, b := range boxes {
		if b.Empty() || !b.In(page) {
			t.Errorf("%s: %s %d is at %v", g.Layout, what, i, b)
		}
		for _, o := range boxes[:i] {
			if b.Overlaps(o) {
				t.Errorf("%s: %s: %v and %v overlap", g.Layout, what, b, o)
			}
		}
	}
}

// FR-022, FR-035, FR-039: twelve tiles for the systems with room under them; the lines of a list
// go down one column, then the other, above what is said of it.
func TestTheSystemsAndTheirLists(t *testing.T) {
	t.Parallel()
	for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
		g := For(l)
		at := g.Systems
		var tiles []image.Rectangle
		for _, tile := range at.Tiles {
			tiles = append(tiles, tile.Box)
		}
		if len(tiles) != 12 || at.Note.TitleY <= tiles[11].Max.Y || at.Note.TitleY > g.End() {
			t.Errorf("%s: %d tiles, the note at %d", l, len(tiles), at.Note.TitleY)
		}
		apartOnThePage(t, g, "the tiles", tiles)
		apartOnThePage(t, g, "the lines", at.Lines)
		if at.Lines[1].Min.Y <= at.Lines[0].Min.Y || at.Lines[1].Min.X != at.Lines[0].Min.X || at.LinesNote.TitleY <= at.Lines[len(at.Lines)-1].Max.Y {
			t.Errorf("%s: the lines start at %v and %v, the note at %d", l, at.Lines[0], at.Lines[1], at.LinesNote.TitleY)
		}
	}
}
