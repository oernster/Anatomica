package layout

import (
	"image"
	"slices"
	"testing"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"anatomica/internal/application"
)

// apart holds boxes to a page and to not lying over each other.
func apart(t *testing.T, what string, g Geometry, boxes []image.Rectangle) {
	t.Helper()
	page := image.Rect(0, atlas.PageTop, g.Width, g.NavRule)
	for i, r := range boxes {
		if r.Empty() || !r.In(page) {
			t.Errorf("%s: place %d at %v is not on the page", what, i, r)
		}
		for _, o := range boxes[:i] {
			if r.Overlaps(o) {
				t.Errorf("%s: %v and %v overlap", what, r, o)
			}
		}
	}
}

// FR-050, FR-022: seven tiles and the place after them stand as the drawing has them, four abreast
// in landscape and two in portrait; the sentences under them end over the buttons.
func TestThePlacesOfTheScale(t *testing.T) {
	t.Parallel()
	for l, across := range map[surface.Layout]int{surface.Landscape: 4, surface.Portrait: 2} {
		g := For(l)
		at := g.Tissues
		if len(at.Steps) != 7 {
			t.Fatalf("%s: %d steps", l, len(at.Steps))
		}
		apart(t, string(l), g, append(slices.Clone(at.Steps), at.Rest))
		if at.Steps[across-1].Min.Y != at.Steps[0].Min.Y || at.Steps[across].Min.Y <= at.Steps[0].Min.Y {
			t.Errorf("%s: not %d abreast", l, across)
		}
		if at.Joins.TitleY < at.Rest.Max.Y || at.Joins.Foot > g.End() {
			t.Errorf("%s: the sentences leave their place", l)
		}
		if !slices.IsSortedFunc(at.Shares, func(a, b int) int { return b - a }) {
			t.Errorf("%s: the shares %v do not go down", l, at.Shares)
		}
	}
}

// FR-062, FR-022: six cards of senses, whose parts stay in them and off each other; the groups and
// the columns of the lists stand apart.
func TestThePlacesOfTheProcesses(t *testing.T) {
	t.Parallel()
	for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
		g := For(l)
		at := g.Processes
		var cards []image.Rectangle
		for i, s := range at.Senses {
			cards = append(cards, s.Box)
			for what, r := range map[string]image.Rectangle{"bar": s.Bar, "photograph": s.Photo, "ways": s.Ways} {
				if !r.In(s.Box) {
					t.Errorf("%s: the %s of card %d leaves it", l, what, i)
				}
			}
			if s.Photo.Overlaps(s.Ways) || s.Photo.Overlaps(s.Bar) || s.Words.X < s.Photo.Max.X || s.Words.Foot > s.Box.Max.Y {
				t.Errorf("%s: the parts of card %d overlap", l, i)
			}
		}
		if len(cards) != 6 {
			t.Errorf("%s: %d cards", l, len(cards))
		}
		apart(t, "the senses", g, cards)
		apart(t, "the groups", g, at.Groups)
		apart(t, "the lists", g, at.Lists)
		apart(t, "the lists of entries", g, g.Tissues.Lists)
	}
}

// FR-051: a list has every row once in its order, each within its column; a group that goes on in
// the next column has its name there again and no name stands alone at a foot.
func TestAList(t *testing.T) {
	t.Parallel()
	const named, tall = 40, 100
	columns := []image.Rectangle{image.Rect(0, 0, 100, 350), image.Rect(120, 0, 220, 350)}
	groups := [][]int{{tall, tall}, {tall, tall, tall, tall}, {tall}}
	places := List(groups, named, columns)
	var rows [][2]int
	for i, p := range places {
		if p.Box.Max.Y > columns[0].Max.Y || p.Box.Min.X != columns[0].Min.X && p.Box.Min.X != columns[1].Min.X {
			t.Errorf("place %d at %v leaves its column", i, p.Box)
		}
		if p.Row == Named {
			if next := places[i+1]; next.Row == Named || next.Box.Min.Y != p.Box.Max.Y {
				t.Errorf("the name at %d stands alone", i)
			}
			continue
		}
		if p.Box.Min.Y == 0 {
			t.Errorf("row %d of group %d has no name over it", p.Row, p.Group)
		}
		rows = append(rows, [2]int{p.Group, p.Row})
	}
	if want := [][2]int{{0, 0}, {0, 1}, {1, 0}, {1, 1}, {1, 2}, {1, 3}, {2, 0}}; !slices.Equal(rows, want) {
		t.Errorf("the rows are %v", rows)
	}
	if last := places[len(places)-1]; last.Page != 1 {
		t.Errorf("the last is on page %d", last.Page)
	}
	if plain := List([][]int{{tall}}, 0, columns); len(plain) != 1 {
		t.Errorf("a group with no name has %d places", len(plain))
	}
	if len(application.Sizes) != 4 {
		t.Error("there are other sizes")
	}
}
