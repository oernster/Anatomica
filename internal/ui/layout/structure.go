package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Structure is where the parts of the pages of one structure and of some side by side sit. Shown is
// its picture as large as it may be, Muscle that of a muscle, whose facts lead; Second is where
// another picture of a muscle stands beside the first, empty where the layout has no room for one.
// Facts are its rows in landscape; in portrait they stand under the picture. Least is the lowest a
// picture may be made for the words under it.
type Structure struct {
	Shown, Muscle Stage
	Second        image.Rectangle
	Facts         atlas.Column
	MuscleFacts   atlas.Column
	Least         int

	Inside Stage
	Told   []image.Rectangle // of what is cut open

	Beside Beside
	Held   []atlas.Column // everything held of one
}

// Beside is where structures stand side by side: the pictures on one line at Foot, no higher than
// Top; the length that is the same for all to the left of them; the names, then the rows.
type Beside struct {
	Columns   []image.Rectangle
	Top, Foot int
	Bar       atlas.Column // the words over it
	NameY     int
	Table     atlas.Table
	Note      atlas.Column
}

func (g *Geometry) structure() {
	const besideAll = 3
	at := &g.Structure
	x, w := g.Across()
	at.Shown = Stage{Turned: atlas.Column{X: 60, Room: 1500, TitleY: 182}, Box: rect(60, 200, 1500, 540), Beside: 330}
	at.Muscle = Stage{Turned: atlas.Column{X: 60, Room: 960, TitleY: 182}, Box: rect(60, 200, 960, 740), Beside: 230}
	at.Second = rect(1060, 200, 500, 690)
	at.Facts, at.MuscleFacts, at.Least = atlas.Column{X: x, Room: w}, atlas.Column{X: x, Room: w}, 330
	at.Inside = Stage{Turned: atlas.Column{X: 60, Room: 1500, TitleY: 182}, Box: rect(60, 200, 1500, 860), Beside: 330}
	at.Told = atlas.Grid(image.Rect(x, 1150, x+w, g.End()), 2, 2, 24)
	names, high, bar, note := 210, 930, 830, 78
	if g.Wide() {
		at.Shown = Stage{Turned: atlas.Column{X: 40, Room: 1150, TitleY: 182}, Box: rect(40, 200, 1150, 700), Beside: 260}
		at.Muscle = Stage{Turned: atlas.Column{X: 40, Room: 1000, TitleY: 182}, Box: rect(40, 200, 1000, 900), Beside: 210}
		at.Second = image.Rectangle{}
		at.Facts, at.MuscleFacts, at.Least = atlas.Column{X: 1230, Room: 890, TitleY: 186}, atlas.Column{X: 1080, Room: 1040, TitleY: 186}, 380
		at.Inside = Stage{Turned: atlas.Column{X: 40, Room: 1240, TitleY: 182}, Box: rect(40, 200, 1240, 980), Beside: 290}
		at.Told = atlas.Grid(image.Rect(1320, atlas.PageTop, 1320+800, g.End()), 1, 4, 16)
		names, high, bar, note = 210, 570, 470, 34
	}
	b := &at.Beside
	b.Top, b.Foot = atlas.PageTop, atlas.PageTop+high
	b.Columns = atlas.Grid(image.Rect(x+names, b.Top, x+w, b.Foot), besideAll, 1, 0)
	b.Bar = atlas.Column{X: x, Room: names, TitleY: b.Top + bar - 90}
	const nameDown, rowsDown, over = 56, 76, 16
	b.NameY = b.Foot + nameDown
	b.Note = atlas.Column{X: x, Room: w, TitleY: g.End() - note + over + over/2}
	b.Table = atlas.Table{Names: image.Rect(x, b.Foot, x+names, g.End()), Rows: image.Rect(x, b.Foot+rowsDown, x+w, g.End()-note-over), Columns: b.Columns}
	at.Held = atlas.Columned(image.Rect(x, atlas.PageTop, x+w, g.End()), 1)
	if g.Wide() {
		at.Held = atlas.Columned(image.Rect(x, atlas.PageTop, x+w, g.End()), 2)
	}
}
