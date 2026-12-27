package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Tissues is where the parts of the pages of tissues, cells and molecules sit.
type Tissues struct {
	// Steps are the tiles from the body to the molecule and Rest the place after the last one; Joins
	// is where the sentences stand that lead from tile to tile and that no tile has room for.
	Steps []image.Rectangle
	Rest  image.Rectangle
	Joins atlas.Passage
	Lists []image.Rectangle // the columns of a list whose rows have photographs
	// Photo is where a photograph stands with what is told of it under it; Beside says that its words
	// go beside it, else they go under it. Shares are the parts of the page that it may take, in
	// hundredths, the largest first: the words of some leave it less.
	Photo  image.Rectangle
	Beside bool
	Shares []int
	Whole  image.Rectangle // a page that one thing has for itself
	Pair   int             // how tall the photographs of two entries side by side are
}

// Between two columns or two tiles of these pages.
const (
	columnGap = 50
	tileGap   = 24
)

func (g *Geometry) tissues() {
	const down = 60 // to the name of the first sentence
	joins := 214    // what the sentences take
	x, w := g.Across()
	of := Tissues{Whole: image.Rect(x, atlas.PageTop, x+w, g.End())}
	of.Photo = of.Whole
	across, rows, columns := 2, 4, 1
	of.Pair, of.Shares = 480, []int{58, 52, 46, 40, 34, 28}
	if g.Wide() {
		across, rows, columns, joins = rows, across, 2, 170
		of.Pair, of.Beside, of.Shares = 420, true, []int{57, 48, 40, 32}
	}
	tiles := of.Whole
	tiles.Max.Y -= joins
	all := atlas.Grid(tiles, across, rows, tileGap)
	of.Steps, of.Rest = all[:len(all)-1], all[len(all)-1]
	of.Joins = atlas.Passage{Column: atlas.Column{X: x, Room: w, TitleY: tiles.Max.Y + down}, Foot: of.Whole.Max.Y, Px: atlas.AsidePx}
	of.Lists = atlas.Grid(of.Whole, columns, 1, columnGap)
	g.Tissues = of
}

// Listed is a place in a list down some columns, page after page: that of row Row of group Group,
// that of the group's name where Row is Named.
type Listed struct {
	Page, Group, Row int
	Box              image.Rectangle
}

// Named is the Row of the place that the name of a group has.
const Named = -1

// List places groups of rows, each row as tall as it asks, down columns and over as many pages as
// they take. named is how tall the name of a group is, 0 for groups with none; a column that goes
// on with a group starts with its name again.
func List(groups [][]int, named int, columns []image.Rectangle) (out []Listed) {
	page, column, y := 0, 0, columns[0].Min.Y
	for g, rows := range groups {
		for r, tall := range rows {
			head, asks := r == 0, tall
			if head {
				asks += named
			}
			if y+asks > columns[column].Max.Y {
				if column++; column == len(columns) {
					page, column = page+1, 0
				}
				y, head = columns[column].Min.Y, true
			}
			put := func(row, high int) {
				in := columns[column]
				out = append(out, Listed{Page: page, Group: g, Row: row, Box: image.Rect(in.Min.X, y, in.Max.X, y+high)})
				y += high
			}
			if head && named > 0 {
				put(Named, named)
			}
			put(r, tall)
		}
	}
	return out
}
