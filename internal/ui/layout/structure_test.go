package layout

import (
	"image"
	"testing"

	"remarkablepro-common/domain/surface"
)

// FR-022, FR-041, FR-043, FR-044: the picture of a structure stands clear of what is told of it
// where they are side by side, a second picture clear of the first; what is told of the hollows of
// one cut open and those side by side stand clear of each other.
func TestThePlacesOfAStructure(t *testing.T) {
	t.Parallel()
	for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
		g := For(l)
		at := g.Structure
		if g.Wide() {
			for what, c := range map[string][2]int{"facts": {at.Shown.Box.Max.X, at.Facts.X}, "facts of a muscle": {at.Muscle.Box.Max.X, at.MuscleFacts.X}} {
				if c[0] >= c[1] {
					t.Errorf("the picture ends at %d, the %s start at %d", c[0], what, c[1])
				}
			}
		} else if at.Second.Empty() || at.Second.Overlaps(at.Muscle.Box) {
			t.Errorf("the second picture is at %v", at.Second)
		}
		if at.Least > at.Shown.Box.Dy() || at.Least > at.Muscle.Box.Dy() {
			t.Errorf("%s: a picture may be %d tall", l, at.Least)
		}
		apartOnThePage(t, g, "the heart cut open", append([]image.Rectangle{at.Inside.Box}, at.Told...))
		if len(at.Told) != 4 {
			t.Errorf("%s: %d hollows", l, len(at.Told))
		}
		apartOnThePage(t, g, "those side by side", at.Beside.Columns)
		if b := at.Beside; b.Top >= b.Foot || b.Foot >= b.NameY || b.NameY >= b.Note.TitleY || b.Note.TitleY > g.End() {
			t.Errorf("%s: from %d to %d, the names at %d, the note at %d", l, b.Top, b.Foot, b.NameY, b.Note.TitleY)
		}
	}
}
