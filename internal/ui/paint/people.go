package paint

import (
	"image"
	"strconv"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"

	"anatomica/internal/application"
)

// The acts of the pages of the people.
const (
	SeePerson    = PeopleActs + iota // the person's place among all
	ChoosePlace                      // shows the parts of the world to choose from
	PickPlace                        // the place among those
	LeavePlaces                      // back to the list as it was
	PersonMoment                     // the place among the moments with a part of theirs
	PersonPlate                      // the plate's place among all
	PersonWay                        // the place among what else they lead to
)

// The sizes of a card in a list of pictures: what is left free inside its frame round the picture
// and at each side of its words, its letters and from line to line.
const (
	cardIn   = 12
	cardSide = 18
	cardName = 40
	cardLine = 32
)

// People draws a page of the list of the people (FR-070). One of whom no portrait is held is told
// of in words instead (FR-072).
func (p *Painter) People(h worded.Head, of application.PeoplePage, page int) atlas.Drawn {
	s := p.head(h)
	cards := p.g.People.Cards
	place := atlas.PlaceIn(len(of.Tiles), len(cards), page, of.Chosen)
	place.Onward = "Later"
	var portraits []atlas.Shown
	for i, t := range of.Tiles[place.From:place.To] {
		if art := s.personCard(p, cards[i], t); t.Held {
			portraits = append(portraits, atlas.Shown{Key: ofAPerson + t.ID, Held: true, Box: art})
		}
	}
	s.Photographs(p.photographs, true, false, portraits...)
	s.Turning(place, atlas.Button{Label: "By place", Act: ChoosePlace, On: !of.Everywhere})
	return s.Finish(h)
}

// personCard draws the card of one person but for the portrait, whose room it answers.
func (s *sheet) personCard(p *Painter, r image.Rectangle, t application.PersonTile) (art image.Rectangle) {
	s.Card(r)
	s.Spot(r, SeePerson, t.At)
	under := []cardWords{{t.Dates, canvas.Sans, cardLine}, {t.Name, canvas.SansBold, cardName}}
	if t.Later {
		under = append(under, cardWords{application.Imagined, canvas.SerifItalic, cardLine})
	}
	if art = s.under(r, under...); !t.Held {
		s.unpictured(p, art, application.NoPortrait, t.Role, t.Told)
	}
	return art
}

// cardWords are some words at the foot of a card in a hand and a size.
type cardWords struct {
	words string
	hand  canvas.Style
	px    int
}

// under draws words at the foot of a card, the last of them first, each on as many lines as it
// takes; bold ones may be smaller where that saves a line. It answers the room left for a picture.
func (s *sheet) under(r image.Rectangle, of ...cardWords) image.Rectangle {
	const lines, apart, most = 6, 4, 5 // from line to line over their size; from some words to those over them
	mid, room := r.Min.X+r.Dx()/2, r.Dx()-cardSide-cardSide
	y := r.Max.Y - cardIn - cardIn/2
	for _, w := range of {
		rows, px := s.Broken(w.words, room, w.px, w.hand), w.px
		if w.hand == canvas.SansBold {
			rows, px = s.InLines(w.words, room, w.px, atlas.AxisPx, 1)
		}
		if len(rows) > most {
			s.Cut = append(s.Cut, w.words)
		}
		for i := range rows {
			s.Label(rows[len(rows)-1-i], image.Pt(mid, y), room, px, w.hand, canvas.Middle)
			y -= px + lines
		}
		y -= apart
	}
	return image.Rect(r.Min.X+cardIn, r.Min.Y+cardIn, r.Max.X-cardIn, y)
}

// unpictured fills the room of a picture that is not there with words: what is missing, then as
// much of what is told as has room.
func (s *sheet) unpictured(p *Painter, r image.Rectangle, missing, role, told string) {
	const inside, down, px, step, rolePx = 12, 40, 34, 44, 36
	x, room := r.Min.X+inside, r.Dx()-inside-inside
	y := r.Min.Y + down
	s.Label(missing, image.Pt(x, y), room, px, canvas.SerifItalic, canvas.Start)
	y += step
	for _, l := range s.Broken(role, room, rolePx, canvas.SansBold) {
		s.Label(l, image.Pt(x, y+cardIn), room, rolePx, canvas.SansBold, canvas.Start)
		y += step
	}
	lines := s.Broken(atlas.Legible(told, p.has), room, px, canvas.Sans)
	if y+cardIn+cardIn+len(lines)*step > r.Max.Y { // a sentence is whole or it is left out
		return
	}
	for _, l := range lines {
		s.Say(l, image.Pt(x, y+cardIn+cardIn), px, canvas.Sans, theme.Black, canvas.Start)
		y += step
	}
}

// Homes draws the parts of the world to choose the people by.
func (p *Painter) Homes(h worded.Head, of []worded.Option) atlas.Drawn {
	s := p.head(h)
	s.Options(application.HomesTitle, p.g.People.Homes, of, PickPlace)
	s.Pressed(p.g.Along(1), atlas.Button{Label: "Back to the list", Act: LeavePlaces})
	return s.Finish(h)
}

// Person draws one person (FR-071).
func (p *Painter) Person(h worded.Head, of application.PersonPage, says string) atlas.Drawn {
	s := p.head(h)
	plates, moments, ways := p.platesOf(s, of), leadsOf(of.Moments.Names(), PersonMoment), leadsOf(of.Ways.Names(), PersonWay)
	from := story{
		facts: of.Facts, told: of.Told,
		blocks: []block{s.leads("Moments", moments), plates, s.leads(application.SeeAlso, ways)},
		tight:  []block{plates, s.leads(application.SeeAlso, append(moments, ways...))},
	}
	if of.Held {
		from.key, from.caption, from.most = ofAPerson+of.ID, of.Caption, enlarged
	}
	p.story(s, p.g.People.Person, from)
	s.footedAbout(of.ReadAbout, says, atlas.Button{Label: "People", Act: atlas.Go, At: atlas.NavFirst})
	return s.Finish(h)
}

// footedAbout is a page's own buttons between its arrows with the one to its article, which names
// what it is about.
func (s *sheet) footedAbout(about, says string, own ...atlas.Button) {
	if says != "" {
		s.Footed(own, true, says)
		return
	}
	s.Pressed(s.Between(len(own)+1), append(own, atlas.Button{Label: about, Act: atlas.Read})...)
}

// platesOf is a block with each plate of somebody small over its own name, then how many of theirs
// are kept apart.
func (p *Painter) platesOf(s *sheet, of application.PersonPage) block {
	const abreast, px, step, countPx = 3, 30, 34, 64
	n, tall := len(of.Plates), p.g.People.SmallPlate
	if of.PlatesApart > 0 {
		n++
	}
	if n == 0 {
		return block{}
	}
	return block{
		title: "Plates",
		tall:  func(int) int { return atlas.HeadBar + underBar + tall },
		draws: func(at image.Point, room int) {
			var small []atlas.Shown
			boxes := atlas.Grid(image.Rect(at.X, at.Y, at.X+room, at.Y+tall), max(n, abreast), 1, betweenTwo)[:n]
			for i, q := range of.Plates {
				r := boxes[i]
				s.Card(r)
				s.Spot(r, PersonPlate, q.At)
				named := s.Broken(q.Name, r.Dx()-cardSide-cardSide, px, canvas.SansBold)
				y := r.Max.Y - cardIn - (len(named)-1)*step
				for i, l := range named {
					s.Label(l, image.Pt(r.Min.X+r.Dx()/2, y+i*step), r.Dx()-cardSide-cardSide, px, canvas.SansBold, canvas.Middle)
				}
				small = append(small, atlas.Shown{Key: ofAPlate + q.ID, Held: true, Box: image.Rect(r.Min.X+cardIn, r.Min.Y+cardIn, r.Max.X-cardIn, y-step)})
			}
			s.Photographs(p.photographs, true, false, small...)
			if of.PlatesApart > 0 {
				r := boxes[n-1]
				mid := r.Min.Add(r.Size().Div(2))
				s.Say(strconv.Itoa(of.PlatesApart), mid, countPx, canvas.SansBold, theme.Black, canvas.Middle)
				s.Label(application.ApartInAList, mid.Add(image.Pt(0, cardIn+step)), r.Dx(), px, canvas.Sans, canvas.Middle)
			}
		},
	}
}
