package paint

import (
	"image"
	"math"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"anatomica/internal/application"
	"anatomica/internal/ui/theme"
)

// rodDrawn draws a rod at rest and under its pull, then two rods cut across to one scale.
func (s *sheet) rodDrawn(of application.RodDrawing, r image.Rectangle) {
	const (
		side, says, down       = 50, 44, 74
		thick, apart           = 60, 40
		wideTo, tallTo, longer = .66, .54, .07 // of the width: where the rod ends and what it grows by
		reach                  = .13           // of the width: how long the pull's arrow is
		capWide, capOver, edge = 22, 10, 5
		shaft, head            = 16, 44
		drop, ruleTo, ruleWide = 13, 36, 4
		cutsDown, cutsFoot     = 66, 24
		pullIn                 = 20
	)
	wide := s.g.Wide()
	to := tallTo
	if wide {
		to = wideTo
	}
	left, at := r.Min.X+side, r.Min.X+int(to*float64(r.Dx()))
	grown := at
	says2 := "no pull"
	if of.Pulled {
		grown, says2 = at+int(longer*float64(r.Dx())), "pulled"
	}
	s.Say("Stretch drawn far too large", image.Pt(r.Min.X+cutsFoot, r.Min.Y+says), scalePx, canvas.Sans, theme.Black, canvas.Start)
	for i, end := range []int{at, grown} {
		top := r.Min.Y + down + i*(thick+apart)
		s.Panel(image.Rect(left, top, end, top+thick), 0, edge, theme.Rod, theme.Black)
		s.Panel(image.Rect(left-capWide, top-capOver, left, top+thick+capOver), 0, edge, theme.Grey, theme.Black)
		words := "at rest, " + of.Length
		if i == 1 {
			words = says2
			if of.Pulled {
				mid := float64(top) + thick/2
				atlas.Pointed(s.Canvas, [2]float64{float64(end), mid}, [2]float64{float64(end) + reach*float64(r.Dx()), mid}, shaft, head, theme.Pulling)
			}
			s.Say(of.Pull, image.Pt(r.Max.X-pullIn, top-capOver), settingPx, canvas.SansBold, theme.Black, canvas.End)
		}
		s.Say(words, image.Pt((left+at)/2, top+thick/2+drop), benchTitlePx, canvas.Sans, theme.Black, canvas.Middle)
	}
	foot := r.Min.Y + down + thick + apart + thick
	for _, x := range []int{at, grown} {
		s.Line(float64(x), float64(foot+ruleWide), float64(x), float64(foot+ruleTo), ruleWide, theme.Black)
	}
	s.Say(of.Grows, image.Pt(grown+capOver+edge, foot+ruleTo), benchTitlePx, canvas.SansBold, theme.Black, canvas.Start)
	s.cutsDrawn(of.Cuts, image.Rect(r.Min.X, foot+cutsDown, r.Max.X, r.Max.Y-cutsFoot))
}

// cutsDrawn draws two rods cut across, their words beside each where the page is wide, else under it.
func (s *sheet) cutsDrawn(of [2]application.RodCut, r image.Rectangle) {
	const (
		edge, in, aside, up  = 6, 40, 18, 34
		underWords, under    = 134, 46
		first, second        = 42, 82
		tallFirst, tallApart = .27, .46
	)
	size := r.Dy()
	if !s.g.Wide() {
		size -= underWords
	}
	radius := float64(size) / 2
	for i, c := range of {
		x, y := float64(r.Min.X+in)+radius+float64(i*r.Dx()/2), float64(r.Min.Y)+radius
		words, anchor := image.Pt(int(x+radius)+aside, int(y)-up), canvas.Start
		if !s.g.Wide() {
			x = float64(r.Min.X) + (tallFirst+tallApart*float64(i))*float64(r.Dx())
			words, anchor = image.Pt(int(x), int(y+radius)+under), canvas.Middle
		}
		s.Disc(x, y, radius, theme.Black)
		s.Disc(x, y, radius-edge, theme.Rod)
		if c.Hole > 0 {
			hole := (radius - edge/2) * c.Hole
			s.Disc(x, y, hole+edge/2, theme.Black)
			s.Disc(x, y, hole-edge/2, theme.White)
		}
		s.Say(c.Says, words, benchTitlePx, canvas.SansBold, theme.Black, anchor)
		s.Say(c.Grows, words.Add(image.Pt(0, first)), saysPx, canvas.Sans, theme.Black, anchor)
		s.Say(c.Inner, words.Add(image.Pt(0, second)), saysPx, canvas.Sans, theme.Black, anchor)
	}
}

// heatDrawn draws the three ways heat goes side by side: through a wall, off with the air and in
// rays. Between two sides that are alike nothing goes.
func (s *sheet) heatDrawn(of application.HeatDrawing, r image.Rectangle) {
	const (
		says, foot, watts, edge  = 50, 130, 22, 4
		down, under              = 80, 58
		wallFrom, wallWide       = .3, .34 // of a third of the width
		plateFrom, plateWide     = .1, .23
		drop, up, aside          = 12, 40, 12
		shaft, head, over, after = 14, 40, 50, 60
		spanDown, inside         = 20, 20
	)
	for i, way := range of.Ways {
		at := image.Rect(r.Min.X+r.Dx()*i/len(of.Ways), r.Min.Y, r.Min.X+r.Dx()*(i+1)/len(of.Ways), r.Max.Y)
		each, mid := float64(at.Dx()), at.Min.X+at.Dx()/2
		if i > 0 {
			s.Fill(image.Rect(at.Min.X-edge/2, at.Min.Y, at.Min.X+edge/2, at.Max.Y), theme.Black)
		}
		s.Shrunk(way.Name, image.Pt(mid, at.Min.Y+says), at.Dx()-inside, canvas.Sans, canvas.Middle, atlas.SmallPx, atlas.LeastPx)
		s.Say(way.Watts, image.Pt(mid, at.Max.Y-watts), atlas.SmallPx, canvas.SansBold, theme.Black, canvas.Middle)
		from, wide, hue := plateFrom, plateWide, theme.Warm
		if application.LineOf(i) == application.OfAWall {
			from, wide, hue = wallFrom, wallWide, theme.Wall
		}
		warm := image.Rect(at.Min.X+int(from*each), at.Min.Y+down, at.Min.X+int((from+wide)*each), at.Max.Y-foot)
		s.Panel(warm, 0, edge, hue, theme.Black)
		y := warm.Min.Y + warm.Dy()/2
		low := image.Pt(mid, warm.Max.Y+under)
		free := image.Rect(warm.Max.X, warm.Min.Y, at.Max.X, warm.Max.Y)
		if application.LineOf(i) != application.OfAWall {
			s.Say(of.Warm, image.Pt(warm.Min.X+warm.Dx()/2, y+drop), saysPx, canvas.SansBold, theme.Black, canvas.Middle)
		}
		switch application.LineOf(i) {
		case application.OfAWall:
			s.Say(of.Warm, image.Pt(warm.Min.X-aside, y-up), benchTitlePx, canvas.SansBold, theme.Black, canvas.End)
			s.Say(of.Cool, image.Pt(warm.Max.X+aside, y-up), benchTitlePx, canvas.SansBold, theme.Black, canvas.Start)
			if of.Passes {
				atlas.Pointed(s.Canvas, [2]float64{float64(warm.Min.X - over), float64(y)}, [2]float64{float64(warm.Max.X + after), float64(y)}, shaft, head, theme.Ways[i])
			}
			line := float64(warm.Max.Y + spanDown)
			s.span([2]float64{float64(warm.Min.X), line}, [2]float64{float64(warm.Max.X), line})
			s.Say(of.Thickness, image.Pt(warm.Min.X+warm.Dx()/2, low.Y), saysPx, canvas.Sans, theme.Black, canvas.Middle)
		case application.OfAir:
			s.Say("air "+of.Cool, low, saysPx, canvas.Sans, theme.Black, canvas.Middle)
			if of.Passes {
				s.airDrawn(free, each)
			}
		case application.OfRays:
			s.Say("around it "+of.Cool, low, saysPx, canvas.Sans, theme.Black, canvas.Middle)
			if of.Passes {
				s.raysDrawn(free, each)
			}
		}
	}
}

// waved is a line of so many steps from a place, so far along with so many waves of a height; upward
// says that it goes up and not to the right.
func waved(from [2]float64, along, high, waves float64, upward bool) (out points) {
	const steps = 48
	for i := range steps + 1 {
		part := float64(i) / steps
		aside := high * math.Sin(part*waves*2*math.Pi)
		if upward {
			out = append(out, [2]float64{from[0] + aside, from[1] - along*part})
		} else {
			out = append(out, [2]float64{from[0] + along*part, from[1] + aside})
		}
	}
	return out
}

// airDrawn draws air going up beside a warm side.
func (s *sheet) airDrawn(r image.Rectangle, each float64) {
	const lines, first, apart, high, waves, thick, head, top, over = 3, 40, .13, 12, 2, 7, 26, 40, 14
	for i := range lines {
		x := float64(r.Min.X+first) + float64(i)*apart*each
		line := waved([2]float64{x, float64(r.Max.Y)}, float64(r.Dy()-top), high, waves, true)
		screens.Strokes(s.Canvas, theme.Ways[application.OfAir], thick, line)
		end := line[len(line)-1]
		atlas.Pointed(s.Canvas, [2]float64{end[0], end[1] + over}, [2]float64{end[0], float64(r.Min.Y) + stepEdge}, thick, head, theme.Ways[application.OfAir])
	}
}

// raysDrawn draws rays that leave a warm side.
func (s *sheet) raysDrawn(r image.Rectangle, each float64) {
	const lines, first, long, less, high, waves, thick, head, over = 5, 10, .42, 30, 11, 4, 6, 24, 30
	for i := range lines {
		y := float64(r.Min.Y) + float64(r.Dy())*(float64(i)+.5)/lines
		line := waved([2]float64{float64(r.Min.X + first), y}, long*each-less, high, waves, false)
		screens.Strokes(s.Canvas, theme.Ways[application.OfRays], thick, line)
		end := line[len(line)-1]
		atlas.Pointed(s.Canvas, [2]float64{end[0] - stepEdge, y}, [2]float64{end[0] + over, y}, thick, head, theme.Ways[application.OfRays])
	}
}

// rodCard and heatCard are what stands on the cards of those experiments.
func (s *sheet) rodCard(r image.Rectangle) {
	const long, thick, capWide, capTall, edge, shaft, head = .6, 68, 20, 120, 5, 16, 42
	y := r.Min.Y + r.Dy()/2
	end := r.Min.X + capWide + int(long*float64(r.Dx()))
	s.Panel(image.Rect(r.Min.X, y-capTall/2, r.Min.X+capWide, y+capTall/2), 0, edge, theme.Grey, theme.Black)
	s.Panel(image.Rect(r.Min.X+capWide, y-thick/2, end, y+thick/2), 0, edge, theme.Rod, theme.Black)
	atlas.Pointed(s.Canvas, [2]float64{float64(end), float64(y)}, [2]float64{float64(r.Max.X), float64(y)}, shaft, head, theme.Pulling)
}

func (s *sheet) heatCard(r image.Rectangle) {
	const from, to, edge, lines, shaft, head = .34, .62, 4, 3, 11, 34
	w := float64(r.Dx())
	s.Panel(image.Rect(r.Min.X+int(from*w), r.Min.Y, r.Min.X+int(to*w), r.Max.Y), 0, edge, theme.Warm, theme.Black)
	for i := range lines {
		y := float64(r.Min.Y) + float64(r.Dy())*(float64(i)+.5)/lines
		atlas.Pointed(s.Canvas, [2]float64{float64(r.Min.X), y}, [2]float64{float64(r.Max.X), y}, shaft, head, theme.Pulling)
	}
}
