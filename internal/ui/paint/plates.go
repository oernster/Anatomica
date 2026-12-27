package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"

	"anatomica/internal/application"
)

// The acts of the pages of the plates.
const (
	SeePlate = PlatesActs + iota // the plate's place among all
	PlatesByYear
	PlatesByMaker
	PlateWay   // the place among what a plate leads to
	PlateParts // the plate itself, where a tap says which part to show closer
	PlateCloser
	PlateWhole // back from a part of it
)

// Plates draws a page of the list of the old pictures (FR-075). One kept apart has its name and its
// maker and no picture (FR-011).
func (p *Painter) Plates(h worded.Head, of application.PlatesPage, page int) atlas.Drawn {
	s := p.head(h)
	cards := p.g.Plates.Cards
	place := atlas.PlaceIn(len(of.Tiles), len(cards), page, of.Chosen)
	place.Onward = "Later"
	var pictures []atlas.Shown
	for i, t := range of.Tiles[place.From:place.To] {
		if art := s.plateCard(cards[i], t); !t.Apart {
			pictures = append(pictures, atlas.Shown{Key: ofAPlate + t.ID, Held: true, Box: art})
		}
	}
	s.Photographs(p.photographs, true, false, pictures...)
	s.Turning(place, atlas.Button{Label: "By year", Act: PlatesByYear, On: !of.ByMaker}, atlas.Button{Label: "By maker", Act: PlatesByMaker, On: of.ByMaker})
	return s.Finish(h)
}

// plateCard draws the card of one plate but for the picture, whose room it answers.
func (s *sheet) plateCard(r image.Rectangle, t application.PlateTile) (art image.Rectangle) {
	s.Card(r)
	s.Spot(r, SeePlate, t.At)
	var under []cardWords
	if t.Wrong != "" {
		under = append(under, cardWords{t.Wrong, canvas.SerifItalic, cardLine})
	}
	under = append(under, cardWords{t.Maker + ", " + t.Year, canvas.Sans, cardLine}, cardWords{t.Name, canvas.SansBold, cardName})
	if art = s.under(r, under...); t.Apart {
		s.keptOut(art)
	}
	return art
}

// keptOut says in the room of a picture that it is kept apart and what a tap does.
func (s *sheet) keptOut(r image.Rectangle) {
	const px, showPx, step = 44, 38, 60
	at := r.Min.Add(r.Size().Div(2))
	s.Say(application.ApartTitle, at, px, canvas.SansBold, theme.Black, canvas.Middle)
	s.Say(application.ApartShow, at.Add(image.Pt(0, step)), showPx, canvas.Sans, theme.Black, canvas.Middle)
}

// Plate draws one plate whole (FR-076). A tap on it shows the part under it closer where it is held
// larger than it stands there (FR-077).
func (p *Painter) Plate(h worded.Head, of application.PlatePage, says string) atlas.Drawn {
	const enough, all = 110, 100 // how much larger it has to be held for a closer look
	s := p.head(h)
	lesson := of.Wrong
	if len(lesson) == 0 {
		lesson = []application.Passage{{Words: application.NoneSaid}}
	}
	from := story{
		key: ofAPlate + of.ID, most: ownSize, lead: of.Shows, facts: of.Facts, told: of.Told,
		blocks: []block{s.words(p, of.Lesson, lesson), s.leads(application.LeadsTo, leadsOf(of.Ways.Names(), PlateWay))},
	}
	own := []atlas.Button{{Label: "Plates", Act: atlas.Go, At: atlas.NavFirst}}
	if picture, held := p.story(s, p.g.Plates.Plate, from); held.X*all >= picture.Dx()*enough && !picture.Empty() {
		s.Spot(picture, PlateParts, 0)
		own = append([]atlas.Button{{Label: "Closer", Act: PlateCloser}}, own...)
	}
	s.Footed(own, of.Reads, says)
	return s.Finish(h)
}

// PlateCloser draws the part of a plate about a place on it, in shares of its width and height, in the
// pixels it is held in and no larger (FR-077).
func (p *Painter) PlateCloser(h worded.Head, of application.PlatePage, about [2]float64) atlas.Drawn {
	s := p.head(h)
	room := p.g.Plates.Closer
	if img, own := p.photographs.Whole(ofAPlate+of.ID, wholeRoom, ownSize); img != nil {
		from := Part(own, room.Size(), about)
		to := room.Min.Add(room.Size().Sub(from.Size()).Div(2))
		s.Picture(img.(*image.RGBA).SubImage(from), image.Rectangle{Min: to, Max: to.Add(from.Size())})
	}
	s.Pressed(p.g.Along(1), atlas.Button{Label: "The whole plate", Act: PlateWhole})
	return s.Finish(h)
}

// wholeRoom is more than any picture held asks.
var wholeRoom = image.Pt(1<<14, 1<<14)

// Part is what of a picture so large has room about a place on it, in shares of its width and its
// height: no less of it than there is, never past its edges.
func Part(own, room image.Point, about [2]float64) image.Rectangle {
	along := func(own, room int, share float64) (from, to int) {
		if own <= room {
			return 0, own
		}
		from = min(max(0, int(share*float64(own))-room/2), own-room)
		return from, from + room
	}
	left, right := along(own.X, room.X, about[0])
	top, foot := along(own.Y, room.Y, about[1])
	return image.Rect(left, top, right, foot)
}
