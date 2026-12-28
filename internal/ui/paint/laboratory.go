package paint

import (
	"image"
	"image/color"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"anatomica/internal/application"
	"anatomica/internal/ui/theme"
)

// What the pages of the experiments ask for. The comment says what a Spot's At is.
const (
	SeeExperiment   = LaboratoryActs + iota // the number of its page
	StepLess                                // the knob
	StepMore                                // the knob
	ResetExperiment                         // nothing
	SeeCT                                   // nothing
)

// Laboratory draws the page the subject opens on: a card for each experiment and for the chart
// (FR-085).
func (p *Painter) Laboratory(h worded.Head, of application.LaboratoryPage) atlas.Drawn {
	s := p.head(h)
	for i, c := range of.Cards {
		at := p.g.Laboratory.Cards[i]
		s.Card(at.Box)
		s.cardDrawn(c.View, at.Art)
		s.cardSaid(c.Name, c.Asks, at.Words)
		s.Spot(at.Box, SeeExperiment, int(c.View))
	}
	return s.Finish(h)
}

// cardSaid draws the name of an experiment over its question, both about the middle of a box.
func (s *sheet) cardSaid(name, asks string, r image.Rectangle) {
	const nameStep, asksStep, wide, air = 50, 44, atlas.AxisPx, 4
	namePx, asksPx := atlas.LongPx, wide
	if !s.g.Wide() {
		namePx, asksPx = atlas.LabelPx, benchTitlePx
	}
	names, words := s.Broken(name, r.Dx(), namePx, canvas.SansBold), s.Broken(asks, r.Dx(), asksPx, canvas.Sans)
	x, y := r.Min.X+r.Dx()/2, r.Min.Y+(r.Dy()-nameStep*len(names)-asksStep*len(words))/2+asksPx
	for _, l := range names {
		s.Say(l, image.Pt(x, y), namePx, canvas.SansBold, theme.Black, canvas.Middle)
		y += nameStep
	}
	for _, l := range words {
		s.Say(l, image.Pt(x, y+air), asksPx, canvas.Sans, theme.Black, canvas.Middle)
		y += asksStep
	}
}

// The sizes of what is told on the page of an experiment.
const (
	benchTitlePx = 36
	benchPx      = atlas.AxisPx
	benchStep    = 43
	benchLines   = 7 // the most of any passage
)

// Experiment draws the page of one: its drawing, its settings, its results, what they stand on, what
// it does not tell and its chart (FR-086, FR-097).
func (p *Painter) Experiment(h worded.Head, of application.ExperimentPage) atlas.Drawn {
	const (
		toIdeal               = 16
		tallGrounds, tallPlot = 26, 66
		under                 = 16 // the results
		overIdeal, titleUp    = 104, 28
	)
	s, l := p.head(h), p.g.Laboratory
	several := abreast(of.Drawing)
	b, set := p.g.Bench(len(of.Settings), several), roomy
	switch {
	case several && s.g.Wide():
		set = closeWide
	case several:
		set = closeTall
	}
	s.Panel(b.Drawing, 0, boxEdge, theme.White, theme.Black)
	s.drawn(of.Drawing, b.Drawing)
	for i, one := range of.Settings {
		s.Stepper(b.Settings[i], one.Stepper, atlas.Asks{Act: StepLess, At: int(one.Knob)}, atlas.Asks{Act: StepMore, At: int(one.Knob)})
	}
	facts, wide := l.Facts, l.Beside.Room == 0
	if wide || several {
		facts.TitleY = b.Foot + set.toFacts
	}
	y := facts.TitleY + set.step*len(of.Rows)
	s.Rows(of.Rows, facts, facts.TitleY, set.step, y+under, set.px)
	if of.Near != "" {
		y = s.near(of, facts, y)
	}
	box, end := l.Chart, 0
	if wide {
		y = s.grounds(of, atlas.Column{X: facts.X, Room: facts.Room, TitleY: y + set.toGrounds}, set.formulas, true)
		end = s.Para(of.Ideal, image.Pt(facts.X, y+toIdeal), facts.Room, benchLines, benchPx, benchStep)
	} else {
		box.Min.Y = y + tallPlot
		low := s.grounds(of, atlas.Column{X: l.Beside.X, Room: l.Beside.Room, TitleY: y + tallGrounds}, set.formulas, false)
		end = s.Para(of.Ideal, image.Pt(facts.X, max(box.Max.Y+overIdeal, low+toIdeal)), facts.Room, benchLines, benchPx, benchStep)
	}
	if end-benchStep > s.g.End() {
		s.Cut = append(s.Cut, "what is under the results of "+h.Title)
	}
	left, _ := s.g.Across()
	s.plotted(of, atlas.Charted{Box: box, Title: atlas.Column{X: left, Room: box.Max.X - left, TitleY: box.Min.Y - titleUp}})
	button := func(v application.LaboratoryView) atlas.Button {
		return atlas.Button{Label: v.Name(), Act: SeeExperiment, At: int(v)}
	}
	s.Pressed(l.Buttons, button(of.Before), button(of.After), atlas.Button{Label: "Reset", Act: ResetExperiment})
	return s.Finish(h)
}

// benchSet is how close the results of an experiment stand: from its settings, one to the next, their
// size, to the formulas and the size of those.
type benchSet struct{ toFacts, step, px, toGrounds, formulas int }

// They are roomy but where a drawing of several side by side has more settings.
var (
	roomy     = benchSet{40, 60, atlas.SmallPx, 20, atlas.SmallPx}
	closeWide = benchSet{34, 54, atlas.KeyPx, 8, benchTitlePx}
	closeTall = benchSet{36, 58, atlas.SmallPx, 20, atlas.KeyPx}
)

// abreast says that a drawing is of several side by side.
func abreast(of any) bool {
	switch of.(type) {
	case application.HeatDrawing, application.PumpDrawing:
		return true
	}
	return false
}

// boxEdge is the line round a drawing.
const boxEdge = 4

// near draws the sentence under the results, red and bold where it warns.
func (s *sheet) near(of application.ExperimentPage, at atlas.Column, y int) int {
	if !of.Warns {
		return s.Para(of.Near, image.Pt(at.X, y), at.Room, benchLines, benchPx, benchStep)
	}
	for _, l := range s.Broken(of.Near, at.Room, benchPx, canvas.SansBold) {
		s.Say(l, image.Pt(at.X, y), benchPx, canvas.SansBold, theme.Warned, canvas.Start)
		y += benchStep
	}
	return y
}

// grounds draws the formulas, those of a line beside each other where along says so, what their
// letters are and what is taken for granted; it answers the baseline of a line after them.
func (s *sheet) grounds(of application.ExperimentPage, at atlas.Column, px int, along bool) int {
	const (
		first, apart, step, air = 50, 56, 52, 10 // to the first formula, between two of a line and of a column
		granted                 = 44
	)
	head := func(words string, y int) {
		s.Say(words, image.Pt(at.X, y), benchTitlePx, canvas.SansBold, theme.Black, canvas.Start)
	}
	head("Formula", at.TitleY)
	y := at.TitleY + first
	for _, line := range of.Formulas {
		x := at.X
		for i, one := range line {
			if i > 0 && !along {
				x, y = at.X, y+step
			}
			x = apart + s.Label(one, image.Pt(x, y), at.X+at.Room-x, px, canvas.Sans, canvas.Start)
		}
		y += step
	}
	y = s.Para(of.Letters, image.Pt(at.X, y), at.Room, benchLines, benchPx, benchStep) + air
	head("Taken for granted", y)
	return s.Para(of.Granted, image.Pt(at.X, y+granted), at.Room, benchLines, benchPx, benchStep)
}

// Hounsfield draws the chart of one mixture at several energies (FR-096).
func (p *Painter) Hounsfield(h worded.Head, of application.HounsfieldPage) atlas.Drawn {
	const (
		level, joins, over, aside = 9, 5, 18, 20
		on, off                   = 16, 12
		toWords, between, step    = 48, 24, 50
		air                       = 12 // over the second passage of a section
		mixtureX, mixtureY        = 100, 2500
		inside                    = 8
		chartPx                   = atlas.KeyPx
	)
	s, l := p.head(h), p.g.Laboratory.Hounsfield
	s.Label(of.Chart.Title, image.Pt(l.Chart.Title.X, l.Chart.Title.TitleY), l.Chart.Title.Room, chartPx, canvas.SansBold, canvas.Start)
	c := atlas.Scales{Box: l.Chart.Box, Across: of.Chart.Across, Up: of.Chart.Up}
	s.Scaled(c)
	crowd := &atlas.Crowd{Room: c.Box.Inset(inside)}
	flat := func(v application.Level, col color.Color) {
		line := c.Along([2]float64{c.Across.From, v.At}, [2]float64{c.Across.To, v.At})
		s.Line(line[0][0], line[0][1], line[1][0], line[1][1], level, col)
		s.Label(v.Says, image.Pt(c.Box.Max.X-aside, int(line[1][1])-over), c.Box.Dx(), benchTitlePx, canvas.Sans, canvas.End)
	}
	flat(of.Water, theme.Water)
	flat(of.Air, theme.Air)
	line := c.Along(of.Chart.Curve...)
	s.Dashed(line, joins, atlas.Dashes{On: on, Off: off}, theme.Black)
	crowd.Lines, crowd.Points = append(crowd.Lines, line), line
	for i, at := range line {
		crowd.Taken = append(crowd.Taken, s.Spotted(at, of.Chart.Points[i].Own))
	}
	name := c.To([2]float64{mixtureX, mixtureY})
	s.Haloed(of.Mixture, image.Pt(int(name[0]), int(name[1])), chartPx, canvas.SansBold, canvas.Middle)
	for i, at := range line {
		s.Beside(crowd, of.Chart.Points[i].Says, at, benchTitlePx, canvas.SansBold, atlas.Beside{X: aside, Y: -aside, Anchor: canvas.Start}, atlas.Beside{X: aside, Y: -aside - aside, Anchor: canvas.End})
	}
	y := l.Words.TitleY
	for _, part := range of.Sections {
		s.Barred(image.Rect(l.Words.X, y, l.Words.X+l.Words.Room, y+atlas.HeadBar), part.Title)
		y += atlas.HeadBar + toWords
		px := benchPx
		if part.Formula != "" {
			s.Shrunk(part.Formula, image.Pt(l.Words.X, y), l.Words.Room, canvas.Sans, canvas.Start, atlas.SmallPx, atlas.AxisPx)
			y += step
		} else {
			px = chartPx
		}
		for i, words := range part.Said {
			if i > 0 {
				y += air
			}
			y = s.Note(words, image.Pt(l.Words.X, y), l.Words.Room, benchLines, px)
		}
		y -= px - between
	}
	s.Pressed(p.g.Laboratory.Buttons, atlas.Button{Label: application.ScannerBench.Name(), Act: SeeExperiment, At: int(application.ScannerBench)}, atlas.Button{Label: "CT", Act: SeeCT}, atlas.Button{Label: "Ways of seeing", Act: SeeWays})
	return s.Finish(h)
}
