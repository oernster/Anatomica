package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"anatomica/internal/application"
	"anatomica/internal/ui/theme"
)

// Hidden draws the page of something kept apart (FR-011): its name, its sort and the way to see it,
// with asks the question whether this one or all of them are to be shown (FR-012).
func (p *Painter) Hidden(h worded.Head, of application.HiddenPage, asks bool) atlas.Drawn {
	h.Title = application.ApartTitle
	s := p.head(h)
	s.keptApart(of, s.g.Apart, asks)
	return s.Finish(h)
}

// keptApart says what is kept apart in a column, whose TitleY is the first line's; no frame stands
// for the picture. A page that shows the rest of a thing has it where the picture would be. It
// answers where it ends.
func (s *sheet) keptApart(of application.HiddenPage, c atlas.Column, asks bool) int {
	const (
		namePx, nameLeast, most = 60, 40, 2
		sortPx, sortStep        = 40, 52
		bar, barDown, barAir    = 50, 40, 60
		whyPx, whyStep, lines   = 40, 54, 6
		button, air, thenPx     = 110, 24, 38
	)
	y := c.TitleY
	names, px := s.InLines(of.Name, c.Room, namePx, nameLeast, most)
	for _, l := range names {
		s.Say(l, image.Pt(c.X, y), px, canvas.SansBold, theme.Black, canvas.Start)
		y += px + air/2
	}
	for _, line := range []struct {
		words string
		st    canvas.Style
	}{{of.Of, canvas.SerifItalic}, {of.Sort, canvas.Sans}} {
		if line.words == "" {
			continue
		}
		for _, l := range s.Broken(line.words, c.Room, sortPx, line.st) {
			s.Say(l, image.Pt(c.X, y), sortPx, line.st, theme.Black, canvas.Start)
			y += sortStep
		}
	}
	y += barDown - sortPx
	s.Barred(image.Rect(c.X, y, c.X+c.Room, y+bar), application.ApartBefore)
	if asks {
		y = s.Para(application.ApartAsks, image.Pt(c.X, y+bar+barAir), c.Room, lines, whyPx, whyStep)
		for _, b := range []struct {
			label string
			act   atlas.Act
		}{{application.ApartOne, ShowOne}, {application.ApartOnes, ShowAll}} {
			s.Press(image.Rect(c.X, y, c.X+c.Room, y+button), b.act, 0, b.label)
			y += button + air
		}
		return y - air
	}
	y = s.Para(application.ApartWhy, image.Pt(c.X, y+bar+barAir), c.Room, lines, whyPx, whyStep)
	s.Press(image.Rect(c.X, y, c.X+c.Room, y+button), ShowIt, 0, application.ApartShow)
	return s.Para(application.ApartThen, image.Pt(c.X, y+button+barAir), c.Room, lines, thenPx, whyStep)
}

// Notice draws what the first start says: what the app is not for, with one button (FR-013).
func (p *Painter) Notice() atlas.Drawn {
	const most, button, air = 5, 120, 30
	s := p.over(p.Headed(application.NoticeTitle))
	c := s.g.Apart
	y := c.TitleY
	for _, words := range application.Notice {
		y = s.Para(words, image.Pt(c.X, y), c.Room, most, atlas.ReadPx, atlas.TitlePx) + air
	}
	s.Press(image.Rect(c.X, y, c.X+c.Room, y+button), Understood, 0, application.UnderstoodButton)
	return s.MenuAlone()
}
