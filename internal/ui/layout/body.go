package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Body is where the parts of the pages of the body sit: a layer of the whole one, then a region,
// where the bodies come from and a list.
type Body struct {
	Turned atlas.Column // the words over the figure
	Figure image.Rectangle
	// Left is where the names left of the figure end and Right where those right of it start, each
	// with its room; they stand between Top and Foot.
	Left, Right   atlas.Column
	Top, Foot     int
	Layers, Sides []image.Rectangle // in portrait the side has a button in the strip
	Words         atlas.Column      // from the key or the heading on, TitleY its top
	NoteY         int

	Region Region
	Origin [2]OriginBox
	All    atlas.Column // what holds for both bodies, TitleY its top
	List   BodyList
	Quiz   Quiz
}

// Region is the page of one: a card for each layer, then the words and some structures.
type Region struct {
	Cards       []image.Rectangle
	SeenY       int
	Told, Some  atlas.Column // each from its top
	ToldFoot    int          // where the sentences end
	Shown, Down int          // how many structures, in so many rows
	Across      int
}

// OriginBox is that of one body: the picture beside its words.
type OriginBox struct {
	Box, Picture image.Rectangle
	Words        atlas.Column
	Foot         int
	Lead         image.Rectangle
}

// BodyList is the places of a page of a list under a line of words.
type BodyList struct {
	SaysY int
	Rows  []image.Rectangle
}

func (g *Geometry) body() {
	g.wholeBody()
	g.region()
	g.origin()
	g.bodyList()
	g.quiz()
}

// Sided reports whether the side has buttons of its own under the layers.
func (b Body) Sided() bool { return len(b.Sides) > 0 }

// wholeBody places a layer: the names left and right of the figure, then the choices and the words
// beside it or under it.
func (g *Geometry) wholeBody() {
	const (
		over, top, air   = 182, 200, 40 // the baseline over the figure; its top; over and under the names
		button, step     = 84, 92
		sideGap, sideTop = 14, 14
		noteUp           = 6
		clear            = 14 // between the names and the figure
		layers           = 5
	)
	x, w := g.Across()
	b := &g.Body
	b.NoteY = g.End() - noteUp
	if g.Wide() {
		const wide, aside, px, pw = 1240, 330, 1320, 800
		b.Turned = atlas.Column{X: x, Room: wide, TitleY: over}
		b.Figure = image.Rect(x+aside+clear, top, x+wide-aside-clear, g.End())
		b.Left, b.Right = atlas.Column{X: x + aside, Room: aside}, atlas.Column{X: x + wide - aside, Room: aside}
		y := atlas.PageTop
		for range layers {
			b.Layers = append(b.Layers, rect(px, y, pw, button))
			y += step
		}
		b.Sides = atlas.Grid(rect(px, y+sideTop, pw, button), 2, 1, sideGap)
		b.Words = atlas.Column{X: px, Room: pw, TitleY: y + sideTop + step + 2}
	} else {
		const aside, tall, under, high = 400, 1100, 20, 88
		b.Turned = atlas.Column{X: x, Room: w, TitleY: over}
		b.Figure = image.Rect(x+aside+clear, top, x+w-aside-clear, top+tall)
		b.Left, b.Right = atlas.Column{X: x + aside, Room: aside}, atlas.Column{X: x + w - aside, Room: aside}
		y := top + tall + under
		b.Layers = atlas.Grid(rect(x, y, w, high), layers, 1, sideGap)
		b.Words = atlas.Column{X: x, Room: w, TitleY: y + high + sideGap + 2}
	}
	b.Top, b.Foot = b.Figure.Min.Y+air, b.Figure.Max.Y-air
}

func (g *Geometry) region() {
	const cards, apart, seenDown, wordsDown = 3, 24, 44, 26
	x, w := g.Across()
	r := &g.Body.Region
	tall := 520
	if g.Wide() {
		tall = 640
	}
	r.Cards = atlas.Grid(rect(x, atlas.PageTop, w, tall), cards, 1, apart)
	r.SeenY = atlas.PageTop + tall + seenDown
	top := r.SeenY + wordsDown
	if g.Wide() {
		const told, some = 1000, 1080
		r.Told, r.Some = atlas.Column{X: x, Room: told, TitleY: top}, atlas.Column{X: some, Room: x + w - some, TitleY: top}
		r.ToldFoot, r.Shown, r.Across, r.Down = g.End(), 6, 3, 2
		return
	}
	const words = 490
	r.Told, r.ToldFoot = atlas.Column{X: x, Room: w, TitleY: top}, top+words
	r.Some = atlas.Column{X: x, Room: w, TitleY: r.ToldFoot + 14}
	r.Shown, r.Across, r.Down = 8, 2, 4
}

func (g *Geometry) origin() {
	const (
		barred, wordsDown    = atlas.HeadBar + 18, 106 // the heading with what is under it; the first line
		inside, beside, side = 16, 44, 26
		captions             = 84 // under a picture
		lead, leadUp         = 78, 98
		air                  = 20
	)
	x, w := g.Across()
	boxes, picture, all := []image.Rectangle{rect(x, 150, w, 660), rect(x, 830, w, 580)}, 420, 1430
	if g.Wide() {
		boxes, picture, all = []image.Rectangle{rect(40, 150, 1030, 830), rect(1090, 150, 1030, 830)}, 300, 1000
	}
	for i, b := range boxes {
		tx := b.Min.X + picture + beside
		o := OriginBox{
			Box: b, Picture: image.Rect(b.Min.X+inside, b.Min.Y+barred, b.Min.X+inside+picture, b.Max.Y-air-captions),
			Words: atlas.Column{X: tx, Room: b.Max.X - side - tx, TitleY: b.Min.Y + wordsDown}, Foot: b.Max.Y - air,
		}
		if i == 1 {
			o.Lead = rect(tx, b.Max.Y-leadUp, o.Words.Room, lead)
			o.Foot = o.Lead.Min.Y - inside
		}
		g.Body.Origin[i] = o
	}
	g.Body.All = atlas.Column{X: x, Room: w, TitleY: all}
}

func (g *Geometry) bodyList() {
	const saysY, top, tall, gap = 192, 216, 92, 14
	across := 2
	if g.Wide() {
		across = 3
	}
	x, w := g.Across()
	down := (g.End() - top + gap) / (tall + gap)
	g.Body.List = BodyList{SaysY: saysY, Rows: atlas.Grid(rect(x, top, w, down*(tall+gap)-gap), across, down, gap)}
}
