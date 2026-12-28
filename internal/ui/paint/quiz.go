package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"anatomica/internal/application"
	"anatomica/internal/ui/theme"
)

// What a question says beside the name of the part.
var quizSays = []string{
	"Use a finger or the pen. Where a body has two, either is right.",
	"Only parts large enough to touch are asked for. Nothing is counted and nothing is kept.",
}

// Quiz draws a question (FR-103): a picture with no names on it beside what is asked for. Answered, the
// parts have their colours, their names beside them and the words of the one asked for (FR-104).
func (p *Painter) Quiz(h worded.Head, of application.QuizPage) atlas.Drawn {
	const under = 24 // the bar
	s, g := p.head(h), p.g.Body.Quiz
	p.Turned(s.Sheet, of.Figure, g.Turned)
	at := p.Modelled(s.Sheet, Placed{Of: of.Figure, Box: g.Figure})[0]
	if !at.Empty() {
		if of.State == application.Asking {
			s.Spot(at, TouchQuiz, 0)
		}
		p.namesRight(s, of, at)
	}
	for i, label := range of.Sorts {
		s.Choice(g.Sorts[i], label, i == of.Sort, QuizFor, i)
	}
	c := g.Words
	s.Barred(image.Rect(c.X, c.TitleY, c.X+c.Room, c.TitleY+atlas.HeadBar), of.Title)
	c.TitleY += atlas.HeadBar + under
	strip := []atlas.Button{{Label: "Show me", Act: ShowAsked}, {Label: "Another", Act: AskAnother}, {Label: "Leave the quiz", Act: LeaveQuiz}}
	if of.State == application.Asking {
		s.question(of.Chosen.Name, c)
	} else {
		s.answered(of, c, p.g.End(), p.has)
		strip[0] = atlas.Button{Label: "Open " + of.Chosen.Name, Act: OpenAsked}
	}
	s.Pressed(p.g.Along(len(strip)), strip...)
	return s.Finish(h)
}

// question names the part to touch and says how.
func (s *sheet) question(name string, c atlas.Column) {
	const nameDown, wordsDown, step, apart = 60, 72, 52, 24
	s.Shrunk(name, image.Pt(c.X, c.TitleY+nameDown), c.Room, canvas.SansBold, canvas.Start, atlas.TitlePx, atlas.SmallPx)
	y := c.TitleY + nameDown + wordsDown
	for _, says := range quizSays {
		for _, line := range s.Broken(says, c.Room, atlas.SmallPx, canvas.Sans) {
			s.Say(line, image.Pt(c.X, y), atlas.SmallPx, canvas.Sans, theme.Black, canvas.Start)
			y += step
		}
		y += apart
	}
}

// answered says what each colour is, then tells of the part asked for down to foot.
func (s *sheet) answered(of application.QuizPage, c atlas.Column, foot int, has func(rune) bool) {
	const (
		box, edge, beside           = 54, 4, 74
		lineStep                    = 50
		saysDown, nameDown, step    = 16, 66, 112
		saysPx, namePx              = atlas.AxisPx, atlas.ReadPx
		wordsDown, from, to, footUp = 22, 42, atlas.AxisPx, 8
	)
	for _, row := range of.Rows {
		hue, _ := theme.Named(row.Hue)
		s.Panel(image.Rect(c.X, c.TitleY, c.X+box, c.TitleY+box), 0, edge, hue, theme.Black)
		s.Say(row.Says, image.Pt(c.X+beside, c.TitleY+saysDown), saysPx, canvas.SerifItalic, theme.Black, canvas.Start)
		lines, px := s.Broken(row.Name, c.Room-beside, namePx, canvas.SansBold), namePx
		if len(lines) > 1 {
			px = atlas.SmallPx
			lines = s.Broken(row.Name, c.Room-beside, px, canvas.SansBold)
		}
		for _, line := range lines {
			s.Say(line, image.Pt(c.X+beside, c.TitleY+nameDown), px, canvas.SansBold, theme.Black, canvas.Start)
			c.TitleY += lineStep
		}
		c.TitleY += step - lineStep
	}
	var said []string
	for _, words := range of.Chosen.Told {
		said = append(said, atlas.Legible(words, has))
	}
	c.TitleY += wordsDown
	s.Told(said, 1, atlas.Flow{Beside: c, Foot: foot - footUp}, from, to)
}

// namesRight writes the names of what has a colour right of a figure that stands at in, each joined to
// its part.
func (p *Painter) namesRight(s *sheet, of application.QuizPage, in image.Rectangle) {
	r, ok := p.wholeOf(of.Figure.View)
	if !ok || len(of.Marks) == 0 {
		return
	}
	g, whole := p.g.Body.Quiz, image.Rectangle{Max: r.parts.Rect.Size()}
	right := whole
	right.Min.X = whole.Dx() / 2
	var names []marked
	for i, m := range marksOf(r.parts, whole, asked(of.Marks, right)) {
		if m.seen {
			names = append(names, marked{name: of.Marks[i].Name, to: standing(m.at, whole, in), at: i})
		}
	}
	const step, apart, middle = besidePx + besidePx/6, besideGap * 2, besidePx / 3 // a name may take three lines
	for _, m := range spread(names, g.Names, 1, g.Top, g.Foot, apart) {
		lines := s.Broken(m.name, g.Names.Room, besidePx, canvas.SansBold)
		for i, line := range lines {
			s.Say(line, image.Pt(g.Names.X, m.y+middle+i*step-(len(lines)-1)*step/2), besidePx, canvas.SansBold, theme.Black, canvas.Start)
		}
		s.joined(m, g.Names, 1)
	}
}
