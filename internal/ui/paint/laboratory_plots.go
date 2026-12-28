package paint

import (
	"image"
	"image/color"
	"math"
	"strconv"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"anatomica/internal/application"
	"anatomica/internal/ui/theme"
)

// lineStyle is how one of several lines is drawn: whole where its dashes have no length.
type lineStyle struct {
	hue    color.Color
	wide   float64
	dashes atlas.Dashes
}

// lineStyles are those of the lines by what they are of, so that no two differ in their hue alone.
var lineStyles = [...]lineStyle{
	application.OfAWall:         {hue: theme.Ways[application.OfAWall], wide: 8},
	application.OfAir:           {hue: theme.Ways[application.OfAir], wide: 8, dashes: atlas.Dashes{On: 26, Off: 14}},
	application.OfRays:          {hue: theme.Ways[application.OfRays], wide: 8, dashes: atlas.Dashes{On: 6, Off: 14}},
	application.OfTheCarrier:    {hue: theme.Black, wide: 9},
	application.OfAnEvenOne:     {hue: theme.Even, wide: 7},
	application.OfTheChosen:     {hue: theme.Black, wide: 9},
	application.OfAnother:       {hue: theme.Black, wide: 5},
	application.OfAnotherCharge: {hue: theme.Another, wide: 5, dashes: atlas.Dashes{On: 16, Off: 12}},
}

// brokenOff are the dashes of a line where its formula is poor.
var brokenOff = atlas.Dashes{On: 10, Off: 14}

const plotPx = atlas.AxisPx // of the words on such a chart

// besideLine are the places for the name of a line, besidePlot those for what a point on one says.
var (
	besideLine = []atlas.Beside{{Y: 52, Anchor: canvas.Middle}, {Y: -28, Anchor: canvas.Middle}, {X: -24, Y: -20, Anchor: canvas.End}, {X: 24, Y: 44, Anchor: canvas.Start}}
	besidePlot = []atlas.Beside{{X: 28, Y: 14, Anchor: canvas.Start}, {X: -28, Y: 4, Anchor: canvas.End}, {Y: -34, Anchor: canvas.Middle}, {Y: 60, Anchor: canvas.Middle}}
)

// plotted draws the chart of an experiment: one curve as every app draws it, else its lines or its
// loop (FR-100).
func (s *sheet) plotted(of application.ExperimentPage, at atlas.Charted) {
	if of.Plot.Loop == "" && len(of.Plot.Lines) == 0 {
		s.Chart(of.Chart, at)
		return
	}
	s.Shrunk(of.Chart.Title, image.Pt(at.Title.X, at.Title.TitleY), at.Title.Room, canvas.SansBold, canvas.Start, benchTitlePx, atlas.LeastPx)
	c := atlas.Scales{Box: at.Box, Across: of.Chart.Across, Up: of.Chart.Up}
	s.Scaled(c)
	if of.Plot.Loop != "" {
		s.looped(c, c.Along(of.Chart.Curve...), of.Plot.Loop)
		return
	}
	s.linesPlotted(c, of)
}

// stroked draws a line in a style.
func (s *sheet) stroked(style lineStyle, line [][2]float64) {
	if style.dashes.On == 0 {
		screens.Strokes(s.Canvas, style.hue, style.wide, line)
		return
	}
	s.Dashed(line, style.wide, style.dashes, style.hue)
}

// linesPlotted draws several lines, each named beside it, with the reader's own points on them.
func (s *sheet) linesPlotted(c atlas.Scales, of application.ExperimentPage) {
	const inside, own, edge, hollow, rim = 6, 12, 4, 17, 5
	if of.Plot.Nought {
		across := c.Along([2]float64{c.Across.From, 0}, [2]float64{c.Across.To, 0})
		s.Line(across[0][0], across[0][1], across[1][0], across[1][1], edge, theme.Black)
	}
	crowd := &atlas.Crowd{Room: c.Box.Inset(inside)}
	for _, l := range of.Plot.Lines {
		for _, piece := range l.Pieces {
			style := lineStyles[l.Of]
			line := c.Along(piece.Of...)
			if piece.Broken {
				style.dashes = brokenOff
			}
			s.stroked(style, line)
			crowd.Lines = append(crowd.Lines, line)
		}
	}
	taken := func(at [2]float64, radius float64) {
		crowd.Points, crowd.Taken = append(crowd.Points, at), append(crowd.Taken, canvas.CircleBox(at[0], at[1], radius))
	}
	for _, l := range of.Plot.Lines {
		if l.Own != nil {
			at := c.To(*l.Own)
			s.Disc(at[0], at[1], own+edge/2, theme.Black)
			s.Disc(at[0], at[1], own-edge/2, lineStyles[l.Of].hue)
			taken(at, own)
		}
	}
	points := of.Chart.Points
	for _, p := range points {
		at := c.To(p.At)
		taken(at, hollow)
		s.Spotted(at, p.Own)
	}
	if p := of.Plot.Untold; p.Says != "" {
		at := c.To(p.At)
		s.Disc(at[0], at[1], hollow+rim/2, theme.Black)
		s.Disc(at[0], at[1], hollow-rim/2, theme.White)
		taken(at, hollow)
		points = append(points, p)
	}
	for _, p := range points {
		s.Beside(crowd, p.Says, c.To(p.At), plotPx, canvas.SansBold, besidePlot...)
	}
	crowd.Points = nil // a name is of a line and not of a point
	for i, l := range of.Plot.Lines {
		var own, others [][2]float64
		for n, one := range of.Plot.Lines {
			for _, piece := range one.Pieces {
				line := closely(c.Along(piece.Of...))
				if n == i {
					own = append(own, line...)
				} else {
					others = append(others, line...)
				}
			}
		}
		s.lineNamed(crowd, l.Says, c.To(l.At), lineStyles[l.Of], own, others)
	}
}

// The numbers round a loop: how large each is and how far from the line one stands that has no room
// on it.
const (
	stepRound, stepEdge = 26, 4
	stepAside           = 32
	stepFrom, stepTo    = 44, 78 // from the middle of a number: where its arrow starts and ends
	arrowThick          = 8
	arrowHead           = 34
)

// looped draws a loop whose sides are numbered as the steps are, each with an arrow the way it goes;
// says stands inside it. A number goes outside a loop that is too small for it and inside one that
// reaches the edge of the chart, whose scale it would cover.
func (s *sheet) looped(c atlas.Scales, loop [][2]float64, says string) {
	const thick, saysPx, inside, apart = 8, 44, 6, 8
	s.Polygon(loop[:len(loop)-1], theme.Loop)
	screens.Strokes(s.Canvas, theme.Black, thick, loop)
	crowd := &atlas.Crowd{Room: c.Box.Inset(inside), Lines: [][][2]float64{loop}}
	wide, high := math.Abs(loop[1][0]-loop[0][0]), math.Abs(loop[2][1]-loop[1][1])
	middle := [2]float64{(loop[0][0] + loop[1][0]) / 2, (loop[1][1] + loop[2][1]) / 2}
	for i := range len(loop) - 1 {
		p, q := loop[i], loop[i+1]
		at := [2]float64{(p[0] + q[0]) / 2, (p[1] + q[1]) / 2}
		long, between := wide, high
		if i%2 == 1 {
			long, between = high, wide
		}
		way := [2]float64{sign(q[0] - p[0]), sign(q[1] - p[1])}
		reach := float64(stepTo)
		if between < 2*stepRound+apart || long < 2*(stepTo+stepEdge) {
			out := [2]float64{at[0] + stepAside*sign(at[0]-middle[0]), at[1] + stepAside*sign(at[1]-middle[1])}
			if canvas.CircleBox(out[0], out[1], stepRound).In(crowd.Room) {
				at = out
			} else {
				reach = min(reach, long/2-stepEdge)
			}
		}
		if !canvas.CircleBox(at[0], at[1], stepRound).In(c.Box) && between > 2*(stepAside+stepRound) {
			at = [2]float64{at[0] - stepAside*sign(at[0]-middle[0]), at[1] - stepAside*sign(at[1]-middle[1])}
		}
		if reach >= stepFrom+arrowHead/2 {
			from, to := [2]float64{at[0] + way[0]*stepFrom, at[1] + way[1]*stepFrom}, [2]float64{at[0] + way[0]*reach, at[1] + way[1]*reach}
			atlas.Pointed(s.Canvas, from, to, arrowThick, arrowHead, theme.Black)
			crowd.Lines = append(crowd.Lines, [][2]float64{from, to})
		}
		s.stepNumber(at, i+1)
		crowd.Taken = append(crowd.Taken, canvas.CircleBox(at[0], at[1], stepRound))
	}
	s.Beside(crowd, says, middle, saysPx, canvas.SansBold, atlas.Beside{Y: 14, Anchor: canvas.Middle})
}

// stepNumber draws the number of a step in its ring.
func (s *sheet) stepNumber(at [2]float64, n int) {
	const px, down = 36, 13
	s.Disc(at[0], at[1], stepRound+stepEdge/2, theme.Black)
	s.Disc(at[0], at[1], stepRound-stepEdge/2, theme.White)
	s.Say(strconv.Itoa(n), image.Pt(int(at[0]), int(at[1])+down), px, canvas.SansBold, theme.Black, canvas.Middle)
}

// sign is 1, 0 or -1, as v is over nought, nought or under it.
func sign(v float64) float64 {
	switch {
	case v > 0:
		return 1
	case v < 0:
		return -1
	}
	return 0
}
