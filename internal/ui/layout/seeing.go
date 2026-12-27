package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Seeing is where the parts of the pages of the ways of seeing and of their words sit.
type Seeing struct {
	Lead    atlas.Column
	Cards   []image.Rectangle
	Buttons []image.Rectangle
	// Way is the page of a way with its drawing alone, Plated that of one with an old photograph
	// beside it.
	Way, Plated Way
	Term        Term
}

// Way is where the parts of the page of one way sit.
type Way struct {
	Plate   image.Rectangle // empty where there is none
	Caption atlas.Column    // the plate's
	Head    atlas.Column    // over the drawing, with what is said of it under that
	Drawing image.Rectangle
	Words   atlas.Column // its first line is under the drawing where TitleY is 0
	Leads   atlas.Leads
	// Clear says that the words stand beside the ways to other pages and not over them; Under that
	// what is said of the colours stands under the plate.
	Clear, Under bool
}

// Term is where the parts of the page of a word sit.
type Term struct {
	Tag, Words atlas.Column
	Leads      atlas.Leads
}

func (g *Geometry) seeing() {
	const buttons, gap, leadY, from, more, fewer, words = 4, 24, 188, 220, 3, 2, 270
	x, w := g.Across()
	across, down := fewer, more
	k := Seeing{Lead: atlas.Column{X: x, Room: w, TitleY: leadY}, Buttons: g.Along(buttons)}
	k.Term = Term{Tag: atlas.Column{X: x, Room: w, TitleY: leadY}, Words: atlas.Column{X: x, Room: w, TitleY: words}, Leads: g.Leads(x, w)}
	if g.Wide() {
		const (
			plateWide, plateTall, plateHigh = 610, 790, 330
			besideX, besideRoom             = 690, 1430
			drawWide, drawTall, wordsX      = 1000, 500, 1090
		)
		across, down = more, fewer
		k.Way = Way{
			Head: atlas.Column{X: x, Room: drawWide, TitleY: leadY}, Drawing: rect(x, from, drawWide, drawTall),
			Words: atlas.Column{X: wordsX, Room: x + w - wordsX, TitleY: leadY}, Leads: g.Leads(x, drawWide), Clear: true,
		}
		k.Plated = Way{
			Plate: rect(x, atlas.PageTop, plateWide, plateTall), Caption: atlas.Column{X: x, Room: plateWide},
			Head: atlas.Column{X: besideX, Room: besideRoom, TitleY: leadY}, Drawing: rect(besideX, from-gap, besideRoom, plateHigh),
			Words: atlas.Column{X: besideX, Room: besideRoom}, Leads: g.Leads(besideX, besideRoom), Under: true,
		}
	} else {
		const (
			drawTall            = 560
			plateWide           = 510
			plateTall, tallHigh = 660, 420
			besideX             = 600
		)
		k.Way = Way{Head: atlas.Column{X: x, Room: w, TitleY: leadY}, Drawing: rect(x, from, w, drawTall), Words: atlas.Column{X: x, Room: w}, Leads: g.Leads(x, w)}
		k.Plated = Way{
			Plate: rect(x, atlas.PageTop, plateWide, plateTall), Caption: atlas.Column{X: x, Room: plateWide},
			Head: atlas.Column{X: besideX, Room: x + w - besideX, TitleY: leadY}, Drawing: rect(besideX, from, x+w-besideX, tallHigh),
			Words: atlas.Column{X: x, Room: w}, Leads: g.Leads(x, w),
		}
	}
	k.Cards = atlas.Grid(image.Rect(x, from, x+w, g.End()), across, down, gap)
	g.Seeing = k
}
