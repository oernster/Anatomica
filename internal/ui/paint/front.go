package paint

import (
	"image"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"anatomica/internal/application"
	"anatomica/internal/ui/theme"
)

// Front draws the front page: the structure of the day (FR-022) and a tile for each subject with a
// drawing of its own (FR-001).
func (p *Painter) Front(of application.FrontPage) atlas.Drawn {
	const edge, namePx, nameLeast, underPx, aside = 4, 46, 30, 34, 16
	s := p.over(p.HeadedOver(p.Name(), application.Subtitle))
	var models []Placed
	caption := s.Broken(of.Day.Figure.Caption, s.g.Day.Caption.Room, captionPx, canvas.SerifItalic)
	if of.Day.ID != "" {
		box := s.g.Day.Picture
		box.Max.Y -= (len(caption) - 1) * captionStep
		models = []Placed{{Of: of.Day.Figure, Box: box}}
	}
	for i, subject := range application.Subjects {
		t := s.g.Front[i]
		s.Panel(t.Box, 0, edge, theme.White, theme.Black)
		switch subject {
		case application.Body:
			models = append(models, Placed{Of: of.Whole, Box: t.Art})
		case application.Systems:
			models = append(models, Placed{Of: of.Coloured, Box: t.Art})
		case application.Tissues:
			p.pair(s, t.Art, ofAMicrograph, of.Micrographs)
		case application.Processes:
			models = append(models, Placed{Of: of.Works, Box: t.Art})
		case application.Timeline:
			s.timelineTile(t.Art, of.Years)
		case application.People:
			p.pair(s, t.Art, ofAPerson, of.Faces)
		case application.Plates:
			s.Photographs(p.photographs, true, false, atlas.Shown{Key: ofAPlate + of.Plate, Held: true, Box: t.Art})
		case application.Laboratory:
			s.laboratoryTile(t.Art)
		}
		mid := t.Box.Min.X + t.Box.Dx()/2
		s.Shrunk(subject.String(), image.Pt(mid, t.NameY), t.Box.Dx()-aside, canvas.SansBold, canvas.Middle, namePx, nameLeast)
		s.Label(of.Under[i], image.Pt(mid, t.UnderY), t.Box.Dx()-aside, underPx, canvas.Sans, canvas.Middle)
		s.Spot(t.Box, atlas.Open, i)
	}
	s.Card(s.g.Day.Box)
	p.Modelled(s.Sheet, models...)
	p.day(s, of.Day, caption)
	return s.Along(atlas.Contents, atlas.Find, atlas.Bookmarks)
}

// day draws the words of the structure of the day round its picture; its whole box opens its page.
// Where a name takes a second line, the sentences start lower; where the caption does, the picture
// has given it the room.
func (p *Painter) day(s *sheet, of application.DayTile, caption []string) {
	const (
		headingPx, namePx, nameLeast, most = 42, 64, 46, 2
		from, to                           = 42, atlas.LeastPx
	)
	at, a := s.g.Day, canvas.Start
	if s.g.Wide() {
		a = canvas.Middle
	}
	s.Label(application.DayHeading, image.Pt(at.Heading.X, at.Heading.TitleY), at.Heading.Room, headingPx, canvas.SansBold, a)
	if of.ID == "" {
		return
	}
	name, px := []string{of.Name}, s.Fitting(of.Name, at.Name.Room, canvas.SerifBold, namePx, nameLeast)
	if s.WidthOf(of.Name, px, canvas.SerifBold) > at.Name.Room {
		name = s.Broken(of.Name, at.Name.Room, px, canvas.SerifBold)
	}
	if len(name) > most {
		s.Cut = append(s.Cut, of.Name)
	}
	lower := (len(name) - 1) * px
	for i, l := range name {
		s.Label(l, image.Pt(at.Name.X, at.Name.TitleY+i*px), at.Name.Room, px, canvas.SerifBold, a)
	}
	at.Told.TitleY += lower
	for i, l := range caption {
		s.Label(l, image.Pt(at.Caption.X, at.Caption.TitleY-(len(caption)-1-i)*captionStep), at.Caption.Room, captionPx, canvas.SerifItalic, canvas.Middle)
	}
	var told []string
	for _, words := range of.Told {
		told = append(told, atlas.Legible(words, p.has))
	}
	s.Told(told, 1, atlas.Flow{Beside: at.Told, Foot: at.Foot}, from, to)
	s.Label(of.Figure.Credit, image.Pt(at.Credit.X, at.Credit.TitleY), at.Credit.Room, atlas.LeastPx, canvas.Sans, a)
	s.Spot(at.Box, SeeDay, 0)
}

// The caption of the picture of the day.
const captionPx, captionStep = 31, 36
