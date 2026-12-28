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

// drawn draws what an experiment is of, with its settings where they belong.
func (s *sheet) drawn(of any, r image.Rectangle) {
	switch of := of.(type) {
	case application.TubeDrawing:
		s.tubeDrawn(of, r)
	case application.LeverDrawing:
		s.leverDrawn(of, r)
	case application.LensDrawing:
		s.lensDrawn(of, r)
	case application.SheetDrawing:
		s.sheetDrawn(of, r)
	case application.ScannerDrawing:
		s.scannerDrawn(of, r)
	case application.RodDrawing:
		s.rodDrawn(of, r)
	case application.HeatDrawing:
		s.heatDrawn(of, r)
	case application.BindingDrawing:
		s.bindingDrawn(of, r)
	case application.PumpDrawing:
		s.pumpDrawn(of, r)
	case application.OsmosisDrawing:
		s.osmosisDrawn(of, r)
	case application.MembraneDrawing:
		s.membraneDrawn(of, r)
	}
}

// The lines that measure something: how thick and how long the head at each end is.
const spanLine, spanHead = 5, 20

// span draws one, with a head at both ends where it is long enough for them.
func (s *sheet) span(a, b [2]float64) {
	if math.Hypot(b[0]-a[0], b[1]-a[1]) <= 2*spanHead {
		s.Line(a[0], a[1], b[0], b[1], spanLine, theme.Black)
		return
	}
	mid := [2]float64{(a[0] + b[0]) / 2, (a[1] + b[1]) / 2}
	atlas.Pointed(s.Canvas, mid, a, spanLine, spanHead, theme.Black)
	atlas.Pointed(s.Canvas, mid, b, spanLine, spanHead, theme.Black)
}

// The words of a drawing: those that say what something is and those of a setting.
const (
	saysPx    = atlas.AxisPx
	settingPx = atlas.KeyPx
	scalePx   = atlas.LeastPx // of whether it is to scale
)

// tubeDrawn draws a tube along its length, then the reader's and one of twice the radius end on.
func (s *sheet) tubeDrawn(of application.TubeDrawing, r image.Rectangle) {
	const (
		side, down, high, says = 40, 76, 200, 48
		lines                  = 5
		press, pressHead       = 16, 44
		long, radiusAt         = .2, .93 // of the length: how long the pressure's arrow is and where the radius is measured
		pressUp, aside         = 34, 8
		radiusDown, radiusRoom = 70, .24 // under the middle; how much of the length its words may take
		foot, under            = 26, 46
		toEnds, inside         = 66, 14
	)
	tube := image.Rect(r.Min.X+side, r.Min.Y+down, r.Max.X-side, r.Min.Y+down+high)
	wide := float64(tube.Dx())
	s.Say("Not to scale", image.Pt(tube.Min.X, r.Min.Y+says), scalePx, canvas.Sans, theme.Black, canvas.Start)
	flowing := atlas.Flowing{Lines: lines, Way: 1, Liquid: theme.Liquid, Strokes: theme.Strokes}
	words := "fastest in the middle"
	if !of.Even {
		flowing.Way, words = 0, "the law does not hold"
	}
	s.Say(words, image.Pt(tube.Max.X, r.Min.Y+says), saysPx, canvas.Sans, theme.Black, canvas.End)
	s.Channel(tube, flowing)
	mid, inner := float64(tube.Min.Y)+high/2, high/2-atlas.ChannelWall(tube)
	left := float64(tube.Min.X)
	atlas.Pointed(s.Canvas, [2]float64{left + aside, mid}, [2]float64{left + long*wide, mid}, press, pressHead, theme.Passing)
	s.Say(of.Pressure, image.Pt(tube.Min.X+aside, int(mid)-pressUp), settingPx, canvas.SansBold, theme.Black, canvas.Start)
	x := left + radiusAt*wide
	s.span([2]float64{x, mid}, [2]float64{x, mid - inner})
	s.Shrunk(of.Radius, image.Pt(tube.Max.X-aside, int(mid)+radiusDown), int(radiusRoom*wide), canvas.SansBold, canvas.End, saysPx, atlas.LeastPx)
	y := tube.Max.Y + foot
	s.span([2]float64{left, float64(y)}, [2]float64{float64(tube.Max.X), float64(y)})
	s.Say(of.Length, image.Pt(tube.Min.X+tube.Dx()/2, y+under), settingPx, canvas.SansBold, theme.Black, canvas.Middle)
	s.endsDrawn(of.Ends, image.Rect(tube.Min.X, y+toEnds, r.Max.X-inside, r.Max.Y-inside))
}

// endsDrawn draws two tubes end on, the second of twice the radius, each with what flows through.
// They are smaller where that is said in many letters.
func (s *sheet) endsDrawn(of [2]application.TubeEnd, r image.Rectangle) {
	const (
		most, edge, aside = 134, 6, 18
		both, gap         = 1.5, 10 // how wide the two are together, of the second; between the first's words and that
		up, down, low     = 26, 16, 56
	)
	words := 0
	for _, e := range of {
		words = max(words, s.WidthOf(e.Flow, atlas.LeastPx, canvas.SansBold)+aside)
	}
	big := float64(min(r.Dy(), most, int(float64(r.Dx()-words-words-gap)/both)))
	mid := float64(r.Min.Y) + float64(r.Dy())/2
	halves := [2]image.Rectangle{r, r}
	halves[1].Min.X = min((r.Min.X+r.Max.X)/2, r.Max.X-words-int(big))
	halves[0].Max.X = halves[1].Min.X
	for i, e := range of {
		radius := big/4*float64(1+i) - edge/2
		x := float64(halves[i].Min.X) + radius + edge/2
		s.Disc(x, mid, radius+edge/2, theme.Black)
		s.Disc(x, mid, radius-edge/2, theme.Liquid)
		at := image.Pt(int(x+radius)+aside, int(mid))
		room := halves[i].Max.X - at.X
		s.Shrunk(e.Radius, at.Sub(image.Pt(0, up)), room, canvas.Sans, canvas.Start, saysPx, atlas.LeastPx)
		s.Shrunk(e.Flow, at.Add(image.Pt(0, down)), room, canvas.SansBold, canvas.Start, benchTitlePx, atlas.LeastPx)
		s.Shrunk(e.Under, at.Add(image.Pt(0, low)), room, canvas.Sans, canvas.Start, saysPx, atlas.LeastPx)
	}
}

// leverDrawn draws a lever on its pivot with the two forces, the lengths of their arms to scale.
func (s *sheet) leverDrawn(of application.LeverDrawing, r image.Rectangle) {
	const (
		left, right, height      = 90, 140, .56
		turning, holding         = 132, 182 // how long the arrows are
		shaft, head, clear       = 16, 44, 30
		thick, over              = 36, 40 // of the arm and how far it goes past its ends
		wide, tall, edge         = 46, 82, 5
		pin, below, above        = 13, 74, 60
		toPivot, toForce, inside = 40, 14, 12
		says, shortest           = 48, 24
	)
	// Where the arrows end is within the box whatever their angles are.
	sin1, cos1 := math.Sincos(float64(of.Angle) * math.Pi / 180)
	sin2, cos2 := math.Sincos(float64(of.OtherAngle) * math.Pi / 180)
	before := max(left, -turning*cos1+clear, -holding*cos2+clear)
	after := max(right, turning*cos1+clear, holding*cos2+clear)
	scale := (float64(r.Dx()) - before - after) / max(of.Arm, of.Other)
	x, y := float64(r.Min.X)+before, float64(r.Min.Y)+height*float64(r.Dy())
	a, b := x+of.Arm*scale, x+of.Other*scale

	s.Say("Lengths to scale", image.Pt(r.Min.X+shortest, r.Min.Y+says), scalePx, canvas.Sans, theme.Black, canvas.Start)
	s.pivot(x, y+thick/2, wide, tall, edge)
	arm := image.Rect(int(x)-over, int(y)-thick/2, int(max(a, b))+over, int(y)+thick/2)
	s.Panel(arm, 0, edge, theme.Bar, theme.Black)
	from, to := [2]float64{a, y}, [2]float64{a + turning*cos1, y + turning*sin1}
	if sin1 > 0 {
		from[1], to[1] = y+thick/2*sin1, to[1]+thick/2*sin1
	}
	atlas.Pointed(s.Canvas, from, to, shaft, head, theme.Turning)
	crowd := &atlas.Crowd{Room: r.Inset(inside), Points: [][2]float64{to}, Lines: [][][2]float64{{from, to}}}
	crowd.Taken = append(crowd.Taken, arm, image.Rect(int(x)-wide, int(y), int(x)+wide, int(y)+thick/2+tall), image.Rect(r.Min.X, r.Min.Y, r.Min.X+r.Dx()/2, r.Min.Y+says+inside))
	held := [2]float64{b + holding*cos2, y - thick/2*sin2 - holding*sin2}
	if of.Holds {
		start := [2]float64{b, y - thick/2*sin2}
		atlas.Pointed(s.Canvas, start, held, shaft, head, theme.Holding)
		crowd.Points, crowd.Lines = append(crowd.Points, held), append(crowd.Lines, [][2]float64{start, held})
	}
	s.Disc(x, y, pin, theme.Black)
	s.Disc(x, y, pin-edge, theme.White)
	if one, two := x+toPivot, a-toForce; two-one > shortest {
		measure := [][2]float64{{one, y + below}, {two, y + below}}
		s.span(measure[0], measure[1])
		crowd.Lines = append(crowd.Lines, measure)
	}
	crowd.Points = nil // where a force is told of is said once more by its words
	s.Beside(crowd, of.ArmSays, [2]float64{(x + a) / 2, y + below}, settingPx, canvas.SansBold, atlas.Beside{X: 20, Y: 48, Anchor: canvas.Middle})
	s.Beside(crowd, of.Force, to, atlas.SmallPx, canvas.SansBold, atlas.Beside{Y: 48, Anchor: canvas.Middle})
	s.Beside(crowd, of.Holding, held, atlas.SmallPx, canvas.SansBold, atlas.Beside{X: 26, Y: 36, Anchor: canvas.Start}, atlas.Beside{X: -26, Y: 36, Anchor: canvas.End})
	s.Beside(crowd, of.OtherSays, [2]float64{b, y - above}, saysPx, canvas.SansBold, atlas.Beside{X: -20, Anchor: canvas.End}, atlas.Beside{X: 20, Anchor: canvas.Start})
	s.Beside(crowd, of.AngleSays, [2]float64{a, y}, saysPx, canvas.Sans, atlas.Beside{X: -46, Y: -36, Anchor: canvas.End}, atlas.Beside{X: 46, Y: -36, Anchor: canvas.Start})
}

// pivot draws what a lever turns on, its tip at a place.
func (s *sheet) pivot(x, y, wide, tall, edge float64) {
	tip := points{{x, y}, {x - wide, y + tall}, {x + wide, y + tall}, {x, y}}
	s.Polygon(tip[:3], theme.Grey)
	screens.Strokes(s.Canvas, theme.Black, edge, tip)
}

// sheetDrawn draws a sheet with a substance on both sides: more dots where there is more of it.
// Inside the sheet they grow fewer evenly.
func (s *sheet) sheetDrawn(of application.SheetDrawing, r image.Rectangle) {
	const (
		side, down, foot         = 24, 90, 76
		from, to                 = .38, .62
		edge, says               = 4, 62
		reach, shaft, head       = .13, 18, 48
		measured, under, asideIn = 24, 64, 20
	)
	box := image.Rect(r.Min.X+side, r.Min.Y+down, r.Max.X-side, r.Max.Y-foot)
	wide := float64(r.Dx())
	a, b := float64(r.Min.X)+from*wide, float64(r.Min.X)+to*wide
	s.Panel(box, 0, edge, theme.White, theme.Black)
	s.Panel(image.Rect(int(a), box.Min.Y, int(b), box.Max.Y), 0, edge, theme.Film, theme.Black)
	s.dots(box, a, b, of.One, of.Two)
	mid := float64(box.Min.Y+box.Max.Y) / 2
	switch start, end := a+asideIn, b+reach*wide; {
	case of.Way > 0:
		atlas.Pointed(s.Canvas, [2]float64{start, mid}, [2]float64{end, mid}, shaft, head, theme.Passing)
	case of.Way < 0:
		atlas.Pointed(s.Canvas, [2]float64{b - asideIn, mid}, [2]float64{a - reach*wide, mid}, shaft, head, theme.Passing)
	}
	y, middle := r.Min.Y+says, int(a+b)/2
	s.Shrunk(of.OneSays, image.Pt((box.Min.X+int(a))/2, y), int(a)-box.Min.X, canvas.SansBold, canvas.Middle, settingPx, atlas.LeastPx)
	s.Shrunk(of.TwoSays, image.Pt((box.Max.X+int(b))/2, y), box.Max.X-int(b), canvas.SansBold, canvas.Middle, settingPx, atlas.LeastPx)
	s.Say("sheet", image.Pt(middle, y), benchTitlePx, canvas.Sans, theme.Black, canvas.Middle)
	low := float64(box.Max.Y + measured)
	s.span([2]float64{a, low}, [2]float64{b, low})
	s.Say(of.Across, image.Pt(middle, box.Max.Y+under), benchTitlePx, canvas.SansBold, theme.Black, canvas.Middle)
	s.Say("Not to scale", image.Pt(box.Min.X, box.Max.Y+under), scalePx, canvas.Sans, theme.Black, canvas.Start)
}

// dots strews a substance over a box whose sheet is from a to b, as thick as its share of the most
// there may be on each side.
func (s *sheet) dots(box image.Rectangle, a, b, one, two float64) {
	const (
		rows, apart, first = 9, 26, 22
		radius, clear      = 8, 14
		byRow, byColumn    = 5, 7 // they are strewn in an order that looks like none
		most               = .8   // of the places
	)
	step := float64(box.Dy()) / rows
	for col := 0; ; col++ {
		x := float64(box.Min.X + first + apart*col)
		if x > float64(box.Max.X-clear) {
			return
		}
		if math.Abs(x-a) < clear || math.Abs(x-b) < clear {
			continue
		}
		part := one + (two-one)*min(max((x-a)/(b-a), 0), 1)
		for row := range rows {
			if (float64((row*byRow+col*byColumn)%rows)+.5)/rows < part*most {
				s.Disc(x, float64(box.Min.Y)+step*(float64(row)+.5), radius, theme.Substance)
			}
		}
	}
}

// scannerDrawn draws a beam going through a block over an echo from a layer.
func (s *sheet) scannerDrawn(of application.ScannerDrawing, r image.Rectangle) {
	const (
		side, says            = 24, 42
		from, wide            = .36, .3 // of the width: where the block starts and how wide it is
		down, foot, edge      = 60, 20, 4
		blockUp               = 16
		echoSays, top, bottom = 44, 66, 70
		sender, senderIn      = 90, 14
		layer, layerWide      = 150, 26
		apart, shaft, head    = 28, 10, 32
		over, measured, under = 46, 14, 56
		start                 = 40
	)
	half := r.Min.Y + r.Dy()/2
	s.Label(of.Says, image.Pt(r.Min.X+side, r.Min.Y+says), r.Dx()-side-side, saysPx, canvas.SansBold, canvas.Start)
	block := image.Rect(r.Min.X+int(from*float64(r.Dx())), r.Min.Y+down, r.Min.X+int((from+wide)*float64(r.Dx())), half-foot)
	if of.Solid {
		s.Panel(block, 0, edge, theme.Grey, theme.Black)
	}
	s.beams(image.Rect(r.Min.X+start, block.Min.Y, r.Max.X-start, block.Max.Y), block, of.Rays, of.Through)
	s.Haloed(of.Block, image.Pt((block.Min.X+block.Max.X)/2, block.Max.Y-blockUp), settingPx, canvas.SansBold, canvas.Middle)

	s.Line(float64(r.Min.X), float64(half), float64(r.Max.X), float64(half), edge, theme.Black)
	s.Say("Echo: there and back", image.Pt(r.Min.X+side, half+echoSays), saysPx, canvas.SansBold, theme.Black, canvas.Start)
	at := image.Rect(r.Min.X+start+sender, half+top, r.Max.X-layer, r.Max.Y-bottom)
	s.Panel(image.Rect(r.Min.X+start, at.Min.Y+senderIn, at.Min.X, at.Max.Y-senderIn), 0, edge, theme.Sender, theme.Black)
	s.Panel(image.Rect(at.Max.X, at.Min.Y, at.Max.X+layerWide, at.Max.Y), 0, edge, theme.Layer, theme.Black)
	a, b, mid := float64(at.Min.X), float64(at.Max.X), float64(at.Min.Y+at.Max.Y)/2
	atlas.Pointed(s.Canvas, [2]float64{a, mid - apart}, [2]float64{b, mid - apart}, shaft, head, theme.Sound)
	atlas.Pointed(s.Canvas, [2]float64{b, mid + apart}, [2]float64{a, mid + apart}, shaft, head, theme.Sound)
	middle := (at.Min.X + at.Max.X) / 2
	s.Say(of.Echo, image.Pt(middle, int(mid)-over), saysPx, canvas.Sans, theme.Black, canvas.Middle)
	low := float64(at.Max.Y + measured)
	s.span([2]float64{a, low}, [2]float64{b, low})
	s.Say(of.Depth, image.Pt(middle, at.Max.Y+under), settingPx, canvas.SansBold, theme.Black, canvas.Middle)
}

// beams draws rays across r of which some go on behind the block, spread evenly among them; every
// other one ends in it.
func (s *sheet) beams(r, block image.Rectangle, rays, through int) {
	const (
		thin, thick = 3, 6
		least, step = .12, .08 // of the block's width: how far in the first ends and how much farther others do
		by, ways    = 7, 11
	)
	for i := range rays {
		y := float64(r.Min.Y) + float64(r.Dy())*(float64(i)+.5)/float64(rays)
		if ((i+1)*through+rays/2)/rays > (i*through+rays/2)/rays {
			s.Line(float64(r.Min.X), y, float64(r.Max.X), y, thick, theme.Straight)
			continue
		}
		in := (least + step*float64(i*by%ways)) * float64(block.Dx())
		s.Line(float64(r.Min.X), y, float64(block.Min.X)+in, y, thin, theme.Black)
	}
}
