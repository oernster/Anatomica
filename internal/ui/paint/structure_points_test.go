package paint

import (
	"image"
	"image/color"
	"testing"

	worded "remarkablepro-common/application/atlas"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/atlas"

	"anatomica/internal/application"
)

// ringed is a map with one part round another: 2 lies in the middle of 1, which touches the edges.
func ringed() *image.Gray16 {
	const wide, tall, hole = 90, 60, 20
	of := image.NewGray16(image.Rect(0, 0, wide, tall))
	for y := range tall {
		for x := range wide {
			part := uint16(1)
			if x >= 40 && x < 40+hole && y >= hole && y < 2*hole {
				part = 2
			}
			of.SetGray16(x, y, color.Gray16{Y: part})
		}
	}
	return of
}

// FR-041: the point a name leads to lies in the middle of the widest place of its own part, never in
// another that it goes round.
func TestAPointLiesInItsPart(t *testing.T) {
	t.Parallel()
	of := ringed()
	covers := partCovers(of, 3)
	if covers[2].points != 400 || covers[2].in != image.Rect(40, 20, 60, 40) || covers[3].points != 0 {
		t.Errorf("the parts take %v", covers)
	}
	for part, want := range map[int]int{1: 40, 2: 20} {
		at, side := widestIn(of, part, covers[part].in)
		if got := int(of.Gray16At(at.X, at.Y).Y); got != part || side != want {
			t.Errorf("the point of %d is %v in %d, %d wide", part, at, got, side)
		}
	}
	if left, right := beyond(of, 2, image.Pt(45, 30))[0], beyond(of, 2, image.Pt(45, 30))[1]; left != 40 || right != 30 {
		t.Errorf("%d and %d points lie beyond it", left, right)
	}
}

// FR-041: each name stands at the side of its part, wholly between the edge of the column and the
// picture; no name lies over another however many ask for one place; those with no room are left out.
func TestNamesBesideAPicture(t *testing.T) {
	t.Parallel()
	p := painting(t, Models{Read: nil, Log: &commonkit.Log{}})
	s := p.head(worded.Head{})
	in, column := image.Rect(400, 300, 800, 700), atlas.Column{X: 60, Room: 1100}
	var of []namedAt
	for _, name := range []string{"First", "The second of them", "A third with a longer name than others", "Fourth", "Fifth", "Sixth", "Seventh", "Eighth"} {
		of = append(of, namedAt{name: name, at: image.Pt(500, 690)})
	}
	of = append(of, namedAt{name: "ANameWithNoPlaceToBreakItThatIsFarTooLong", at: image.Pt(500, 300)})
	sides := s.nameSides(of, in, column, 3, false)
	if len(sides[0]) != 3 || len(sides[1]) != 3 || sides[0][0].name != "First" {
		t.Fatalf("%d and %d names", len(sides[0]), len(sides[1]))
	}
	for _, side := range sides {
		spreadNames(side, in.Min.Y, in.Max.Y)
		low := in.Min.Y
		for _, n := range side {
			if n.y-n.tall()/2 < low || n.y+n.tall()/2 > in.Max.Y {
				t.Errorf("%s stands at %d, over %d", n.name, n.y, low)
			}
			low = n.y + n.tall()/2
		}
	}
	if low := s.nameSides(of, image.Rect(400, 300, 800, 340), column, 3, false); len(low[0]) != 1 || len(low[1]) != 1 {
		t.Errorf("%d and %d names beside a low picture", len(low[0]), len(low[1]))
	}
}

// NFR-LOG-001: a map that cannot be read leaves a picture without names and is logged.
func TestNamesOfAPictureThatCannotBeRead(t *testing.T) {
	t.Parallel()
	log := &commonkit.Log{}
	p := painting(t, Models{Read: func(string) (*image.Gray, *image.Gray16, error) { return nil, nil, image.ErrFormat }, Log: log})
	if got := p.namePoints("a view", image.Rect(0, 0, 100, 100), []application.NamedPart{{Name: "One", Parts: []int{1}}}, 1); got != nil || !log.Says("the names of a view: "+image.ErrFormat.Error()) {
		t.Errorf("%v", got)
	}
}
