package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Processes is where the parts of the pages of how the body works sit.
type Processes struct {
	Groups []image.Rectangle // the cards; the last place stays free
	Lists  []image.Rectangle // the columns of a list of processes
	Whole  image.Rectangle   // a page that one process has for itself
	Shown  int               // how wide a picture of the heartbeat is with the words at its sides
	More   atlas.Passage     // the sentence over the senses
	Senses []SensePlace
}

// SensePlace is where the parts of the card of one sense sit: its photograph, the words beside it
// (over all of Bare for a card with none) and the ways it leads to.
type SensePlace struct {
	Box, Bar, Photo image.Rectangle
	Words, Bare     atlas.Passage
	Ways            image.Rectangle
}

func (g *Geometry) processes() {
	const more, wordsPx = 110, 40 // what the sentence over the senses takes; its size at most
	x, w := g.Across()
	of := Processes{Whole: image.Rect(x, atlas.PageTop, x+w, g.End()), Shown: 350}
	across, down, columns := 2, 6, 2
	senses, sensesGap := 1, 12
	if g.Wide() {
		across, down, columns = 3, 4, 3
		senses, sensesGap = 3, 20
	}
	of.Groups = atlas.Grid(of.Whole, across, down, tileGap)
	of.Lists = atlas.Grid(of.Whole, columns, 1, columnGap)
	of.More = atlas.Passage{Column: atlas.Column{X: x, Room: w, TitleY: of.Whole.Min.Y + wordsPx}, Foot: of.Whole.Min.Y + more, Px: wordsPx}
	cards := of.Whole
	cards.Min.Y += more
	const six = 6
	for _, box := range atlas.Grid(cards, senses, six/senses, sensesGap) {
		of.Senses = append(of.Senses, g.sense(box))
	}
	g.Processes = of
}

// sense places the parts of a card: the ways along its foot, in portrait down its right side.
func (g *Geometry) sense(box image.Rectangle) SensePlace {
	const (
		in, air, photo = 12, 18, 196
		ways           = 560 // how wide the ways are down a side
		way, wayGap    = atlas.LeadTall, 8
	)
	wordsPx, letters := atlas.LabelPx, 36 // letters is to the first baseline
	if !g.Wide() {
		wordsPx, letters = atlas.AsidePx, 30
	}
	of := SensePlace{Box: box, Bar: box}
	of.Bar.Max.Y = box.Min.Y + atlas.HeadBar
	inner := box.Inset(in)
	inner.Min.Y = of.Bar.Max.Y + in
	if g.Wide() {
		of.Ways = inner
		of.Ways.Min.Y = inner.Max.Y - 2*way - wayGap
		inner.Max.Y = of.Ways.Min.Y - in
	} else {
		of.Ways = inner
		of.Ways.Min.X = inner.Max.X - ways
		of.Ways.Max.Y = inner.Min.Y + 2*way + wayGap
		inner.Max.X = of.Ways.Min.X - air
	}
	of.Photo = inner
	of.Photo.Max.X = inner.Min.X + photo
	words := func(from int) atlas.Passage {
		return atlas.Passage{Column: atlas.Column{X: from, Room: inner.Max.X - from, TitleY: inner.Min.Y + letters}, Foot: inner.Max.Y + in/2, Px: wordsPx}
	}
	of.Words, of.Bare = words(of.Photo.Max.X+air), words(inner.Min.X)
	return of
}
