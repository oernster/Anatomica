package paint

import (
	"image"
	"image/color"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"anatomica/internal/application"
	"anatomica/internal/ui/theme"
)

// bindingDrawn draws the places of a carrier: those taken, those of which nothing is told and the
// free ones, with what each is beside them (under them on a tall page).
func (s *sheet) bindingDrawn(of application.BindingDrawing, r image.Rectangle) {
	const (
		side, says, down      = 24, 50, 80
		row                   = 10
		wideLess, tallLess    = 150, 250
		in, toKey, keyDown    = 40, 40, 36
		part, edge            = .36, 3
		round, words, step    = 18, 54, 46
		keyIn, wideAir, below = 20, 24, 24
		drop                  = 12
	)
	s.Label("100 places of a made-up carrier", image.Pt(r.Min.X+side, r.Min.Y+says), r.Dx()-side-side, saysPx, canvas.SansBold, canvas.Start)
	size := r.Dy() - tallLess
	if s.g.Wide() {
		size = r.Dy() - wideLess
	}
	left, top, each := r.Min.X+in, r.Min.Y+down, float64(size)/row
	disc := func(x, y, radius float64, hue color.Color) {
		s.Disc(x, y, radius+edge/2, theme.Black)
		s.Disc(x, y, radius-edge/2, hue)
	}
	for i := range application.Places {
		hue := color.Color(theme.White)
		switch {
		case i < of.Taken:
			hue = theme.Taken
		case i < of.Taken+of.Untold:
			hue = theme.Grey
		}
		disc(float64(left)+each*(float64(i%row)+.5), float64(top)+each*(float64(i/row)+.5), each*part, hue)
	}
	at, air := image.Pt(left, top+size+keyDown), 0
	if s.g.Wide() {
		at, air = image.Pt(left+size+toKey, top+in), wideAir
	}
	room := r.Max.X - at.X - words - drop
	for _, k := range []struct {
		says string
		hue  color.Color
	}{{of.TakenKey, theme.Taken}, {of.UntoldKey, theme.Grey}, {of.FreeKey, theme.White}} {
		if k.says == "" {
			continue
		}
		disc(float64(at.X+keyIn), float64(at.Y), round, k.hue)
		for _, l := range s.Broken(k.says, room, benchTitlePx, canvas.Sans) {
			s.Say(l, at.Add(image.Pt(words, drop)), benchTitlePx, canvas.Sans, theme.Black, canvas.Start)
			at.Y += step
		}
		at.Y += air
	}
	s.Say(of.Pressure, image.Pt(r.Min.X+side, r.Max.Y-below), benchTitlePx, canvas.Sans, theme.Black, canvas.Start)
}

// pumpDrawn draws the four steps of a pump, each with its number on the loop: its lid goes up or down
// while one valve is open and stands still while both are shut.
func (s *sheet) pumpDrawn(of application.PumpDrawing, r image.Rectangle) {
	const wideAcross, thin, inside, says = 2, 4, 20, 26
	across := len(application.PumpSteps)
	if s.g.Wide() {
		across = wideAcross
	}
	boxes := atlas.Grid(r, across, len(application.PumpSteps)/across, 0)
	for i, step := range application.PumpSteps {
		b := boxes[i]
		if i%across > 0 {
			s.Fill(image.Rect(b.Min.X-thin/2, b.Min.Y, b.Min.X+thin/2, b.Max.Y), theme.Black)
		} else if i > 0 {
			s.Fill(image.Rect(r.Min.X, b.Min.Y-thin/2, r.Max.X, b.Min.Y+thin/2), theme.Black)
		}
		s.chamber(of, i, b)
		s.Shrunk(step, image.Pt(b.Min.X+b.Dx()/2, b.Max.Y-says), b.Dx()-inside, canvas.Sans, canvas.Middle, benchTitlePx, atlas.LeastPx)
	}
}

// chamber draws a pump in one step of its cycle.
func (s *sheet) chamber(of application.PumpDrawing, step int, r image.Rectangle) {
	const (
		fills, squeezes, empties = 0, 1, 2
		part, up, less           = .34, 74, 150 // of the width; the foot; what the height leaves
		most                     = .86          // of the chamber: how high the lid is at the most it may hold
		wall, edge, lid          = 6, 4, 18
		near, far                = 4, 50 // from the lid to its arrow
		shaft, head              = 7, 24
		openTop, openFoot, gap   = 48, 14, 12
		out, in, flow, tip       = 70, 30, 9, 28
		numberX, numberY         = 40, 42
	)
	wide, tall := part*float64(r.Dx()), r.Dy()-less
	mid, foot := float64(r.Min.X)+float64(r.Dx())/2, r.Max.Y-up
	left, right := int(mid-wide/2), int(mid+wide/2)
	level, hue := of.Emptiest, theme.Drawn
	if step == fills || step == squeezes {
		level = of.Fullest
	}
	if step == squeezes || step == empties {
		hue = theme.Squeezed
	}
	top := foot - int(most*level*float64(tall))
	s.Fill(image.Rect(left, top, right, foot), hue)
	for _, l := range []points{{{float64(left), float64(foot - tall)}, {float64(left), float64(foot)}, {float64(right), float64(foot)}, {float64(right), float64(foot - tall)}}} {
		screens.Strokes(s.Canvas, theme.Black, wall, l)
	}
	s.Panel(image.Rect(left+wall/2, top-lid, right-wall/2, top), 0, edge, theme.Grey, theme.Black)
	from, to := [2]float64{mid, float64(top - lid - near)}, [2]float64{mid, float64(top - lid - far)}
	flows := func(x, before, after int) {
		s.Fill(image.Rect(x-gap/2, foot-openTop, x+gap/2, foot-openFoot), theme.White)
		y := float64(foot - (openTop+openFoot)/2)
		atlas.Pointed(s.Canvas, [2]float64{float64(x - before), y}, [2]float64{float64(x + after), y}, flow, tip, theme.Flowing)
	}
	switch step {
	case fills:
		atlas.Pointed(s.Canvas, from, to, shaft, head, theme.Black)
		flows(left, out, in)
	case empties:
		atlas.Pointed(s.Canvas, to, from, shaft, head, theme.Black)
		flows(right, in, out)
	}
	s.stepNumber([2]float64{float64(r.Min.X + numberX), float64(r.Min.Y + numberY)}, step+1)
}

// axes draws two lines that stand for the scales of a chart on a card.
func (s *sheet) axes(r image.Rectangle) {
	const thick = 5
	screens.Strokes(s.Canvas, theme.Black, thick, points{{float64(r.Min.X), float64(r.Min.Y)}, {float64(r.Min.X), float64(r.Max.Y)}, {float64(r.Max.X), float64(r.Max.Y)}})
}

// onCard is where so many hundredths across and up a card stand.
func onCard(r image.Rectangle, hundredths points) (out points) {
	for _, p := range hundredths {
		out = append(out, [2]float64{float64(r.Min.X) + p[0]/100*float64(r.Dx()), float64(r.Max.Y) - p[1]/100*float64(r.Dy())})
	}
	return out
}

// bindingCard has the shape of its curve and pumpCard that of its loop.
func (s *sheet) bindingCard(r image.Rectangle) {
	const thick, radius, edge = 9, 14, 4
	s.axes(r)
	rises := points{{0, 0}, {8, 1}, {14, 7}, {20, 16}, {25, 28}, {33, 47.5}, {42, 63}, {50, 73}, {62, 82}, {80, 88}, {100, 91.5}}
	screens.Strokes(s.Canvas, theme.Taken, thick, onCard(r, rises))
	half := onCard(r, points{{33, 47.5}})[0]
	s.Disc(half[0], half[1], radius+edge/2, theme.Black)
	s.Disc(half[0], half[1], radius-edge/2, theme.Pulling)
}

func (s *sheet) pumpCard(r image.Rectangle) {
	const thick, shaft, head = 7, 7, 30
	s.axes(r)
	loop := onCard(r, points{{22, 16}, {88, 16}, {88, 84}, {22, 84}, {22, 16}})
	s.Polygon(loop[:len(loop)-1], theme.Loop)
	screens.Strokes(s.Canvas, theme.Black, thick, loop)
	ways := onCard(r, points{{48, 16}, {66, 16}, {62, 84}, {44, 84}})
	atlas.Pointed(s.Canvas, ways[0], ways[1], shaft, head, theme.Black)
	atlas.Pointed(s.Canvas, ways[2], ways[3], shaft, head, theme.Black)
}
