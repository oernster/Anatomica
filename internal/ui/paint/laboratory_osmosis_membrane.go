package paint

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"anatomica/internal/application"
	"anatomica/internal/ui/theme"
)

// A dot of something dissolved: how large it is where there is room and the line round it.
const dotRadius, dotEdge = 13, 3

// dot draws one.
func (s *sheet) dot(x, y, radius float64) {
	s.Disc(x, y, radius+dotEdge/2, theme.Black)
	s.Disc(x, y, radius-dotEdge/2, theme.Dissolved)
}

// scattered draws so many dots evenly over a box in rows set off against one another, smaller where
// they stand close.
func (s *sheet) scattered(n int, r image.Rectangle) {
	const early, late, part = .32, .68, .45 // where a dot stands in its place; how much of that it fills
	if n == 0 {
		return
	}
	wide, high := float64(r.Dx()), float64(r.Dy())
	across := min(max(int(math.RoundToEven(math.Sqrt(float64(n)*wide/high))), 1), n)
	down := (n + across - 1) / across
	apart, below := wide/float64(across), high/float64(down)
	radius := min(dotRadius, part*min(apart, below))
	for i := range n {
		in := late
		if i/across%2 == 1 {
			in = early
		}
		s.dot(float64(r.Min.X)+apart*(float64(i%across)+in), float64(r.Min.Y)+below*(float64(i/across)+.5), radius)
	}
}

// osmosisDrawn draws water and a solution with a sheet between that only water passes, under the lid
// that holds it back.
func (s *sheet) osmosisDrawn(of application.OsmosisDrawing, r image.Rectangle) {
	const (
		side, wideFoot, tallFoot        = 60, 118, 160
		top, rim, wall                  = 176, 60, 7
		sheetUp, piece, apart, thick    = 40, 28, 46, 9
		first, second                   = .3, .62 // of the depth: where water passes
		before, after, shaft, head      = 96, 34, 11, 34
		lid, lidEdge, push, pushHead    = 26, 4, 15, 40
		pushFrom, pushTo, says          = 74, 30, 54
		scaleX, scaleY                  = 24, 50
		wordsDown, wordsStep            = 44, 44
		wideKeyX, tallKeyX, keyX, drop  = 78, 40, 24, 12
		wideKeyDown, tallKeyDown, clear = 84, 122, 20
		in, dotsIn, dotsDown, dotsUp    = 12, 40, 26, 14
		sheetWords, lidWords            = "the sheet lets only water through", "the lid holds the water back"
	)
	wide := s.g.Wide()
	foot, keyAt, keyDown := r.Max.Y-tallFoot, r.Min.X+tallKeyX, tallKeyDown
	if wide {
		foot, keyAt, keyDown = r.Max.Y-wideFoot, r.Min.X+wideKeyX, wideKeyDown
	}
	tank := image.Rect(r.Min.X+side, r.Min.Y+top, r.Max.X-side, foot)
	mid, deep := r.Min.X+r.Dx()/2, float64(tank.Dy())
	s.Fill(tank, theme.Tank)
	s.scattered(of.Dots, image.Rect(mid+dotsIn, tank.Min.Y+dotsDown, tank.Max.X-clear, tank.Max.Y-dotsUp))
	screens.Strokes(s.Canvas, theme.Black, wall, points{
		{float64(tank.Min.X), float64(tank.Min.Y - rim)}, {float64(tank.Min.X), float64(foot)}, {float64(tank.Max.X), float64(foot)}, {float64(tank.Max.X), float64(tank.Min.Y - rim)},
	})
	x := float64(mid)
	for y := tank.Min.Y - sheetUp; y < foot; y += apart {
		s.Line(x, float64(y), x, float64(min(y+piece, foot)), thick, theme.Black)
	}
	s.Say("water", image.Pt((tank.Min.X+mid)/2-clear, tank.Min.Y+tank.Dy()/2), settingPx, canvas.SansBold, theme.Black, canvas.Middle)
	s.Panel(image.Rect(mid+in, tank.Min.Y-lid, tank.Max.X-in/2, tank.Min.Y), 0, lidEdge, theme.Grey, theme.Black)
	over := (mid + tank.Max.X) / 2
	if of.Draws {
		for _, part := range []float64{first, second} {
			y := float64(tank.Min.Y) + part*deep
			atlas.Pointed(s.Canvas, [2]float64{x - before, y}, [2]float64{x + after, y}, shaft, head, theme.Crowding)
		}
		atlas.Pointed(s.Canvas, [2]float64{float64(over), float64(r.Min.Y + pushFrom)}, [2]float64{float64(over), float64(tank.Min.Y - pushTo)}, push, pushHead, theme.HoldingBack)
	}
	s.Say(of.Pressure, image.Pt(over, r.Min.Y+says), atlas.SmallPx, canvas.SansBold, theme.Black, canvas.Middle)
	s.Say("Not to scale", image.Pt(r.Min.X+scaleX, r.Min.Y+scaleY), scalePx, canvas.Sans, theme.Black, canvas.Start)
	lines := []string{sheetWords, lidWords}
	if wide {
		lines = []string{sheetWords + "; the lid holds it back"}
	}
	for i, l := range lines {
		s.Shrunk(l, image.Pt(mid, foot+wordsDown+i*wordsStep), r.Dx()-side, canvas.Sans, canvas.Middle, saysPx, atlas.LeastPx)
	}
	s.dotKey(of.Key, image.Pt(keyAt, foot+keyDown), keyX, drop, r)
}

// dotKey says what a dot stands for, in as many lines as it takes to the edge of r.
func (s *sheet) dotKey(says string, at image.Point, aside, drop int, r image.Rectangle) {
	const step, inside = 42, 16
	s.dot(float64(at.X), float64(at.Y), dotRadius)
	for i, l := range s.Broken(says, r.Max.X-at.X-aside-inside, saysPx, canvas.Sans) {
		s.Say(l, at.Add(image.Pt(aside, drop+i*step)), saysPx, canvas.Sans, theme.Black, canvas.Start)
	}
}

// membraneDrawn draws both sides of a membrane with one kind of ion, the two pushes that balance and a
// meter between the sides.
func (s *sheet) membraneDrawn(of application.MembraneDrawing, r image.Rectangle) {
	const (
		side, top, wideFoot, tallFoot  = 40, 150, 190, 232
		half, edge, way                = 20, 4, 40 // of the membrane; the way through it
		nameUp, dotsIn, dotsAside      = 18, 18, 24
		clear                          = 66 // beside the membrane, where its charges stand
		near, next                     = 34, 84
		signOut, signDown, signPx      = 26, 14, 44
		wireIn, wireUp                 = 8, 62
		meterUp, meterFoot, meterRoom  = 24, 100, 25
		meterSays, meterPx, meterEdge  = 78, 44, 5
		pushX, pushTo, wordsX          = 40, 160, 190
		pushDown, pushStep             = 44, 48
		up, shaft, head                = 12, 11, 32
		keyX, keyDown, keyAside, inset = 54, 128, 30, 20
	)
	foot := r.Max.Y - tallFoot
	if s.g.Wide() {
		foot = r.Max.Y - wideFoot
	}
	box, mid := image.Rect(r.Min.X+side, r.Min.Y+top, r.Max.X-side, foot), r.Min.X+r.Dx()/2
	outside, inside := box, box
	outside.Max.X, inside.Min.X = mid-half, mid+half
	s.Panel(outside, 0, edge, theme.White, theme.Black)
	s.Panel(inside, 0, edge, theme.Within, theme.Black)
	for _, h := range []struct {
		says string
		in   image.Rectangle
	}{{of.Outside, outside}, {of.Inside, inside}} {
		s.Shrunk(h.says, image.Pt((h.in.Min.X+h.in.Max.X)/2, h.in.Min.Y-nameUp), h.in.Dx(), canvas.SansBold, canvas.Middle, benchTitlePx, atlas.LeastPx)
	}
	s.scattered(of.OutsideDots, image.Rect(outside.Min.X+dotsAside, box.Min.Y+dotsIn, outside.Max.X-clear, foot-dotsIn))
	s.scattered(of.InsideDots, image.Rect(inside.Min.X+clear, box.Min.Y+dotsIn, inside.Max.X-dotsAside, foot-dotsIn))
	through := (box.Min.Y + foot) / 2
	s.Panel(image.Rect(mid-half, box.Min.Y, mid+half, through-way), 0, edge, theme.Grey, theme.Black)
	s.Panel(image.Rect(mid-half, through+way, mid+half, foot), 0, edge, theme.Grey, theme.Black)
	if of.Charged != 0 {
		for _, y := range []int{box.Min.Y + near, box.Min.Y + next, foot - next, foot - near} {
			s.Haloed("+", image.Pt(mid+of.Charged*(half+signOut), y+signDown), signPx, canvas.SansBold, canvas.Middle)
			s.Haloed("−", image.Pt(mid-of.Charged*(half+signOut), y+signDown), signPx, canvas.SansBold, canvas.Middle)
		}
	}
	left, right, wire := float64(box.Min.X+wireIn), float64(box.Max.X-wireIn), float64(r.Min.Y+wireUp)
	screens.Strokes(s.Canvas, theme.Black, edge, points{{left, float64(box.Min.Y)}, {left, wire}, {right, wire}, {right, float64(box.Min.Y)}})
	long := s.WidthOf(of.Shows, meterPx, canvas.SansBold)/2 + meterRoom
	s.Panel(image.Rect(mid-long, r.Min.Y+meterUp, mid+long, r.Min.Y+meterFoot), 0, meterEdge, theme.White, theme.Black)
	s.Say(of.Shows, image.Pt(mid, r.Min.Y+meterSays), meterPx, canvas.SansBold, theme.Black, canvas.Middle)

	low := foot + pushDown
	if of.Crowds == 0 {
		s.Shrunk("alike on both sides: nothing pushes X", image.Pt(r.Min.X+pushX, low), r.Dx()-pushX-inset, canvas.Sans, canvas.Start, saysPx, atlas.LeastPx)
	} else {
		for i, push := range []struct {
			hue   color.Color
			words string
		}{{theme.Crowding, "crowding pushes X across"}, {theme.HoldingBack, "the charge pushes X back"}} {
			y := low + i*pushStep
			from, to := [2]float64{float64(r.Min.X + pushX), float64(y - up)}, [2]float64{float64(r.Min.X + pushTo), float64(y - up)}
			if (of.Crowds > 0) != (i == 0) {
				from, to = to, from
			}
			atlas.Pointed(s.Canvas, from, to, shaft, head, push.hue)
			s.Shrunk(push.words, image.Pt(r.Min.X+wordsX, y), r.Dx()-wordsX-inset, canvas.Sans, canvas.Start, saysPx, atlas.LeastPx)
		}
	}
	s.dotKey(of.Key, image.Pt(r.Min.X+keyX, foot+keyDown), keyAside, up, r)
}

// osmosisCard has a tank with its sheet and membraneCard a membrane with its charges.
func (s *sheet) osmosisCard(r image.Rectangle) {
	const (
		over, pieces, long, thick = .12, 5, .1, 8
		edge, from, to, deep      = 5, .18, 20, .56
		gap, shaft, head, radius  = 6, 11, 32, 12
	)
	wide, high := float64(r.Dx()), float64(r.Dy())
	at := func(x, y float64) [2]float64 {
		return [2]float64{float64(r.Min.X) + x*wide, float64(r.Min.Y) + y*high}
	}
	tank := r
	tank.Min.Y = int(at(0, over)[1])
	s.Panel(tank, 0, edge, theme.Tank, theme.Black)
	mid := at(.5, 0)[0]
	for i := range pieces {
		y := at(0, over+(1-over)*float64(i)/pieces)[1]
		s.Line(mid, y+gap, mid, y+long*high, thick, theme.Black)
	}
	for _, p := range [][2]float64{{.62, .36}, {.8, .3}, {.92, .5}, {.68, .62}, {.84, .74}, {.62, .86}} {
		dot := at(p[0], p[1])
		s.dot(dot[0], dot[1], radius)
	}
	y := at(0, deep)[1]
	atlas.Pointed(s.Canvas, [2]float64{at(from, 0)[0], y}, [2]float64{mid + to, y}, shaft, head, theme.Crowding)
}

func (s *sheet) membraneCard(r image.Rectangle) {
	const half, edge, aside, down, px, charges = 14, 4, 46, 16, 48, 3
	mid := r.Min.X + r.Dx()/2
	s.Panel(image.Rect(r.Min.X, r.Min.Y, mid-half, r.Max.Y), 0, edge, theme.White, theme.Black)
	s.Panel(image.Rect(mid+half, r.Min.Y, r.Max.X, r.Max.Y), 0, edge, theme.Within, theme.Black)
	s.Panel(image.Rect(mid-half, r.Min.Y, mid+half, r.Max.Y), 0, edge, theme.Grey, theme.Black)
	for i := range charges {
		y := r.Min.Y + r.Dy()*(2*i+1)/(2*charges) + down
		s.Say("−", image.Pt(mid-aside, y), px, canvas.SansBold, theme.Black, canvas.Middle)
		s.Say("+", image.Pt(mid+aside, y), px, canvas.SansBold, theme.Black, canvas.Middle)
	}
}
