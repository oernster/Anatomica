package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Stage is where a picture stands: what it shows and from where over it, its box and the least that
// is left at each side of it for names. What its colours are and what is said of it go under it, no
// wider than Turned.
type Stage struct {
	Turned atlas.Column
	Box    image.Rectangle
	Beside int
}

// Systems is where the parts of the pages of the systems and the lists of structures sit.
type Systems struct {
	Tiles []atlas.Tile // the names stand about NameY
	Note  atlas.Column

	Shown         Stage
	Told          atlas.Column // of a system; its links end where the page does
	Lines         []image.Rectangle
	LinesNote     atlas.Column
	Choices       [3]atlas.Options // by their headings
	Tell, Fitting atlas.Column     // how to choose; the bar over the names that fit
	Names         []atlas.Column   // of what fits, each from its first line
	Differ        Differ
}

// Differ is where the list of how bodies differ has its sorts, so many in each row, what is told of
// it and its cards.
type Differ struct {
	Sorts             []image.Rectangle
	InSorts           []int
	SortPx, Tell      int
	Across, Down, Gap int
}

func (g *Geometry) differ() {
	const high, second, inRow, all = 72, 236, 3, 6
	x, w := g.Across()
	first := rect(x, atlas.PageTop, w, high)
	g.Systems.Differ = Differ{Sorts: []image.Rectangle{first, rect(x, second, w, high)}, InSorts: []int{inRow, inRow}, SortPx: 38, Tell: 328, Across: 1, Down: 5, Gap: 16}
	if g.Wide() {
		g.Systems.Differ = Differ{Sorts: []image.Rectangle{first}, InSorts: []int{all}, SortPx: 34, Tell: 240, Across: 2, Down: 3, Gap: 16}
	}
}

func (g *Geometry) systems() {
	const (
		apart, inside  = 16, 12
		lineUp, gap    = 34, 50
		firstName, bar = 40, 26 // the first name under its bar; the letters over a bar
	)
	g.differ()
	x, w := g.Across()
	at := &g.Systems
	across, down, note, words, nameUp, rows, listNote := 3, 4, 130, 124, 82, 13, 90
	if g.Wide() {
		across, down, note, words, nameUp, rows, listNote = 6, 2, 110, 164, 104, 10, 56
	}
	at.Tiles = atlas.Tiles(atlas.Grid(image.Rect(x, atlas.PageTop, x+w, g.End()-note), across, down, apart), inside, words, nameUp)
	at.Note = atlas.Column{X: x, Room: w, TitleY: g.End() - note + firstName + inside}
	list := image.Rect(x, atlas.PageTop, x+w, g.End()-listNote)
	for i := range rows + rows { // down one column, then the other
		half := atlas.Grid(list, 2, rows, 0)
		r := half[i%rows*2+i/rows]
		if i < rows {
			r.Max.X -= gap / 2
		} else {
			r.Min.X += gap / 2
		}
		at.Lines = append(at.Lines, r)
	}
	at.LinesNote = atlas.Column{X: x, Room: w, TitleY: g.End() - listNote + lineUp + inside}

	at.Shown = Stage{Turned: atlas.Column{X: 60, Room: 1500, TitleY: 182}, Box: rect(60, 200, 1500, 620), Beside: 230}
	at.Told = atlas.Column{X: x, Room: w}
	at.Choices = [3]atlas.Options{atlas.OptionsFrom(x, 150, w, 3, 4), atlas.OptionsFrom(x, 620, w, 3, 3), atlas.OptionsFrom(x, 992, w, 2, 1)}
	at.Tell, at.Fitting = atlas.Column{X: x, Room: w, TitleY: 1192}, atlas.Column{X: x, Room: w, TitleY: 1268}
	columns := 2
	if g.Wide() {
		at.Shown = Stage{Turned: atlas.Column{X: 40, Room: 1040, TitleY: 182}, Box: rect(40, 200, 1040, 860), Beside: 180}
		at.Told = atlas.Column{X: 1120, Room: 1000, TitleY: 182}
		at.Choices = [3]atlas.Options{atlas.OptionsFrom(40, 150, 1020, 2, 6), atlas.OptionsFrom(1100, 150, 1020, 2, 4), atlas.OptionsFrom(1100, 640, 1020, 2, 1)}
		at.Tell, at.Fitting = atlas.Column{X: x, Room: w, TitleY: 846}, atlas.Column{X: x, Room: w, TitleY: 880}
		columns = 3
	}
	names := image.Rect(x, at.Fitting.TitleY+atlas.HeadBar+bar, x+w, g.End())
	for _, r := range atlas.Grid(names, columns, 1, apart) {
		at.Names = append(at.Names, atlas.Column{X: r.Min.X, Room: r.Dx(), TitleY: r.Min.Y + bar/2})
	}
}
