package paint

import (
	"image"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"anatomica/internal/application"
	"anatomica/internal/ui/theme"
)

// The acts of the pages of the body.
const (
	ShowLayer    = BodyActs + iota // the layer
	ShowSide                       // 1 for the back
	TouchBody                      // the figure
	OpenBeside                     // the name beside the figure, those on the left first
	OpenChosen                     // the page of what is told of
	ListBody                       // what is in the picture, else in the region
	ListRegions                    // all of them
	OpenListed                     // the line of the list
	LeaveList                      // back to the picture
	TouchRegion                    // the layer
	OpenOfRegion                   // the structure
	SeeHuman                       // the moment of the Visible Human
	SeeQuiz
	QuizFor    // the sort of what is asked for
	TouchQuiz  // the picture
	ShowAsked  // the part without a touch
	AskAnother // another question
	OpenAsked  // the page of the part asked for
	LeaveQuiz
)

// Shared labels.
const (
	allInAList = "All in a list"
	whereFrom  = "Where from"
	noPageOf   = "Anatomica has no page of this part."
)

// Body draws a layer of the whole body (FR-025): names on both sides of the figure, each joined to its
// part, the other layers and what is told of the part chosen.
func (p *Painter) Body(h worded.Head, of application.BodyPage) atlas.Drawn {
	const notePx, noteStep = atlas.AppNamePx, 34
	s, g := p.head(h), p.g.Body
	p.Turned(s.Sheet, of.Figure, g.Turned)
	piece := p.piece(of, g.Figure)
	at := p.Modelled(s.Sheet, Placed{Of: of.Figure, Box: g.Figure, Piece: piece})[0]
	if !at.Empty() {
		s.Spot(at, TouchBody, 0)
		p.namesBeside(s, of, piece, at)
	}
	for i, r := range g.Layers {
		label := application.Layer(i).String()
		if !g.Sided() {
			label, _, _ = strings.Cut(label, " ")
		}
		s.Choice(r, label, i == int(of.Layer), ShowLayer, i)
	}
	front, back := atlas.Button{Label: "Front", Act: ShowSide, On: !of.Back}, atlas.Button{Label: "Back", Act: ShowSide, At: 1, On: of.Back}
	s.Pressed(g.Sides, []atlas.Button{front, back}[:len(g.Sides)]...)
	y := g.Words.TitleY
	if len(of.Keys) > 0 {
		y = s.keys(of.Keys, atlas.Column{X: g.Words.X, Room: g.Words.Room, TitleY: y}, false)
	}
	foot := g.NoteY - notePx
	if s.WidthOf(of.Note, atlas.LeastPx, canvas.SerifItalic) > g.Words.Room {
		foot -= noteStep
		s.InTwo(of.Note, image.Pt(g.Words.X, g.NoteY-noteStep/2), g.Words.Room, notePx, canvas.SerifItalic, canvas.Start)
	} else {
		s.Shrunk(of.Note, image.Pt(g.Words.X, g.NoteY), g.Words.Room, canvas.SerifItalic, canvas.Start, notePx, atlas.LeastPx)
	}
	p.told(s, of.Chosen, atlas.Column{X: g.Words.X, Room: g.Words.Room, TitleY: y}, foot)

	strip := []atlas.Button{{Label: "Regions", Act: SeeRegions}, {Label: whereFrom, Act: SeeOrigin}}
	open := "Open " + of.Chosen.Name
	if !g.Sided() {
		other := back
		if of.Back {
			other = front
		}
		other.On, strip, open = false, append([]atlas.Button{other}, strip...), "Open"
	}
	if of.Chosen.Opens() {
		strip = append(strip, atlas.Button{Label: open, Act: OpenChosen})
	}
	strip = append(strip, atlas.Button{Label: "Quiz", Act: SeeQuiz}, atlas.Button{Label: allInAList, Act: ListBody})
	s.Pressed(p.byWords(s, strip), strip...)
	return s.Finish(h)
}

// byWords are the places of some buttons in the strip, each as wide as its words with the room left
// over shared among them.
func (p *Painter) byWords(s *sheet, of []atlas.Button) []image.Rectangle {
	const inside, gap = 15, 14
	strip := p.g.Along(1)[0]
	var wide []int
	left := 0
	for px := atlas.LongPx; px >= atlas.LeastPx; px-- {
		wide, left = nil, strip.Dx()-(len(of)-1)*gap
		for _, b := range of {
			w := s.WidthOf(b.Label, px, canvas.SansBold) + inside + inside
			wide, left = append(wide, w), left-w
		}
		if left >= 0 {
			break
		}
	}
	var out []image.Rectangle
	x, spare := strip.Min.X, max(left, 0)
	for i, w := range wide {
		w += spare*(i+1)/len(of) - spare*i/len(of)
		out = append(out, image.Rect(x, strip.Min.Y, x+w, strip.Max.Y))
		x += w + gap
	}
	return out
}

// told draws the name of a part white on black from the top of a column and under it as many
// sentences of its sources as have room down to foot. A part with no page says so (FR-026); where its
// name is longer than the bar it stands under it.
func (p *Painter) told(s *sheet, of application.Chosen, c atlas.Column, foot int) {
	const from, to, down, inside = 42, atlas.AxisPx, 50, 16
	bar, said, must := of.Name, []string(nil), 1
	for _, words := range of.Told {
		said = append(said, atlas.Legible(words, p.has))
	}
	switch {
	case !of.Opens():
		said = []string{noPageOf}
		if s.WidthOf(of.Name, atlas.AxisPx, canvas.SansBold) > c.Room-inside-inside {
			bar, said, must = "The part touched", []string{of.Name + ".", noPageOf}, 2
		}
	case len(said) == 0:
		said = []string{"No source was read for it."}
	}
	s.Barred(image.Rect(c.X, c.TitleY, c.X+c.Room, c.TitleY+atlas.HeadBar), bar)
	c.TitleY += atlas.HeadBar + down
	s.Told(said, must, atlas.Flow{Beside: c, Foot: foot}, from, to)
}

// keys says what some colours stand for, one after another in as many lines as they take from the
// top of a column; it answers where the next part starts. Centred ones stand in its middle.
func (s *sheet) keys(of []application.Key, c atlas.Column, centred bool) int {
	const box, edge, drop = 34, 3, 28
	lines := s.keyLines(of, c.Room)
	for i, line := range lines {
		x, y := c.X, c.TitleY+i*keyStep
		if centred {
			wide := -keyApart
			for _, k := range line {
				wide += s.keyWide(k) + keyApart
			}
			x += (c.Room - wide) / 2
		}
		for _, k := range line {
			hue, _ := theme.Named(k.Hue)
			s.Panel(image.Rect(x, y, x+box, y+box), 0, edge, hue, theme.Black)
			x = s.Label(k.Words, image.Pt(x+keyWords, y+drop), c.X+c.Room-x-keyWords, keyPx, canvas.Sans, canvas.Start) + keyApart
		}
	}
	return c.TitleY + len(lines)*keyStep + edge
}

// The words of a key: their size, from line to line, from the box to them and from one key to the next.
const keyPx, keyStep, keyWords, keyApart = atlas.LeastPx + 1, 44, 44, 22

// keyWide is how wide a key is with its box.
func (s *sheet) keyWide(k application.Key) int {
	return keyWords + s.WidthOf(k.Words, keyPx, canvas.Sans)
}

// keyLines are the keys that stand in each line of so much room.
func (s *sheet) keyLines(of []application.Key, room int) (lines [][]application.Key) {
	left := 0
	for _, k := range of {
		wide := s.keyWide(k)
		if len(lines) == 0 || wide > left {
			lines, left = append(lines, nil), room
		}
		lines[len(lines)-1] = append(lines[len(lines)-1], k)
		left -= wide + keyApart
	}
	return lines
}
