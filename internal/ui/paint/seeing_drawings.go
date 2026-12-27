package paint

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"anatomica/internal/ui/theme"
)

// scene is a drawing of one of the ways, laid out on a sheet of its own size and drawn as large as
// its place holds it. Its words stay one size.
type scene struct {
	*sheet
	x, y, by float64
}

// The size of those sheets.
const sceneWide, sceneTall = 960, 400

func (s *sheet) scene(r image.Rectangle) scene { return s.sceneOf(r, sceneWide) }

// sceneOf is that on a sheet of another width.
func (s *sheet) sceneOf(r image.Rectangle, wide float64) scene {
	by := min(float64(r.Dx())/wide, float64(r.Dy())/sceneTall)
	return scene{s, float64(r.Min.X) + (float64(r.Dx())-by*wide)/2, float64(r.Min.Y) + (float64(r.Dy())-by*sceneTall)/2, by}
}

func (c scene) at(x, y float64) [2]float64 { return [2]float64{c.x + x*c.by, c.y + y*c.by} }

func (c scene) box(x, y, w, h float64) image.Rectangle {
	a, b := c.at(x, y), c.at(x+w, y+h)
	return image.Rect(int(a[0]), int(a[1]), int(b[0]), int(b[1]))
}

// The lines of a scene: round a thing, of what is sent and that of its head.
const (
	sceneEdge  = 4
	sceneLine  = 7
	sceneHead  = 28
	sceneFine  = 4
	sceneRound = 72 // the steps of a ring
)

func (c scene) line(width float64, col color.Color, of ...[2]float64) {
	line := make(points, len(of))
	for i, p := range of {
		line[i] = c.at(p[0], p[1])
	}
	screens.Strokes(c.Canvas, col, width, line)
}

func (c scene) arrow(x1, y1, x2, y2 float64, col color.Color) {
	atlas.Pointed(c.Canvas, c.at(x1, y1), c.at(x2, y2), sceneLine, sceneHead, col)
}

func (c scene) disc(x, y, radius float64, col color.Color) {
	p := c.at(x, y)
	c.Disc(p[0], p[1], radius*c.by+sceneEdge/2, theme.Black)
	c.Disc(p[0], p[1], radius*c.by-sceneEdge/2, col)
}

// oval draws a filled one with its edge.
func (c scene) oval(x, y, wide, tall float64, col color.Color) {
	ring := make(points, sceneRound+1)
	for i := range ring {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / sceneRound)
		ring[i] = c.at(x+wide*cos, y+tall*sin)
	}
	c.Polygon(ring[:sceneRound], col)
	screens.Strokes(c.Canvas, theme.Black, sceneEdge, ring)
}

func (c scene) words(words string, x, y float64, a canvas.Anchor) {
	p := c.at(x, y)
	c.Haloed(words, image.Pt(int(p[0]), int(p[1])), saysPx, canvas.Sans, a)
}

// inside is words on a white ground that has room for no halo.
func (c scene) inside(words string, x, y float64) {
	p := c.at(x, y)
	c.Say(words, image.Pt(int(p[0]), int(p[1])), saysPx, canvas.Sans, theme.Black, canvas.Middle)
}

// xRayDrawn draws rays from a source through a body, whose bone stops some, to a detector as far
// away as there is room.
func (s *sheet) xRayDrawn(r image.Rectangle) {
	const (
		tube, mid, high      = 70, 170, 140
		bone, boneWide, wide = 42, 60, 110
		round, plate         = 32, 26
		names                = 358
		stops                = .6 // of the way from the middle to the outermost ray: those within it meet the bone
	)
	across := max(sceneWide, sceneTall*float64(r.Dx())/float64(r.Dy()))
	c, film := s.sceneOf(r, across), across-tube
	body := (tube + film) / 2
	c.Panel(c.box(body-wide, mid-high, 2*wide, 2*high), 0, sceneEdge, theme.Flesh, theme.Black)
	c.Panel(c.box(film, mid-high-10, plate, 2*high+20), 0, sceneEdge, theme.White, theme.Black)
	cast := bone * (film - tube) / (body - boneWide - tube) // how far up and down the shadow reaches
	c.Fill(c.box(film, mid-cast, plate, 2*cast), theme.Black)
	for _, up := range []float64{-1, -.8, -.4, 0, .4, .8, 1} {
		end := film
		if math.Abs(up) < stops {
			end = body - boneWide
		}
		c.line(sceneLine, theme.Sent, [2]float64{tube, mid}, [2]float64{end, mid + up*high*.95*(end-tube)/(film-tube)})
	}
	c.Panel(c.box(body-boneWide, mid-bone, 2*boneWide, 2*bone), 0, sceneEdge, theme.White, theme.Black)
	c.disc(tube, mid, round, theme.Sender)
	c.inside("bone", body, mid+12)
	c.words("source", tube, mid+80, canvas.Middle)
	c.words("body", body, names, canvas.Middle)
	c.words("detector", film+plate, names+8, canvas.End)
}

// ctDrawn draws a source that goes round a body with a narrow beam, then the slice worked out.
func (s *sheet) ctDrawn(r image.Rectangle) {
	const (
		x, y, round   = 240, 200, 160
		wide, tall    = 96, 66
		source, plate = 24, 90
		from, to      = 25, 75 // of the arrow that says which way it goes, in degrees
		boxX, boxWide = 490, 190
		slice, high   = 840, 90
	)
	c := s.scene(r)
	ring := make(points, sceneRound+1)
	for i := range ring {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / sceneRound)
		ring[i] = c.at(x+round*cos, y+round*sin)
	}
	c.Dashed(ring, sceneFine, atlas.Dashes{On: 16, Off: 12}, theme.Black)
	c.oval(x, y, wide, tall, theme.Flesh)
	c.line(sceneLine, theme.Sent, [2]float64{x, y - round}, [2]float64{x, y + round})
	c.Panel(c.box(x-plate/2, y+round-8, plate, 24), 0, sceneEdge, theme.White, theme.Black)
	c.disc(x, y-round, source, theme.Sender)
	turn := atlas.Arc(x, y, round+26, -to, -from)
	for i := range turn {
		turn[i] = c.at(turn[i][0], turn[i][1])
	}
	n := len(turn) - 1
	screens.Strokes(c.Canvas, theme.Black, sceneLine, turn)
	atlas.Pointed(c.Canvas, turn[n-1], turn[n], sceneLine, sceneHead, theme.Black)
	c.words("source", x-source-14, y-round-4, canvas.End)
	c.words("body", x-10, y+tall+34, canvas.End)
	c.words("signals", x+plate/2+14, y+round+22, canvas.Start)
	c.arrow(x+round+36, y, boxX-10, y, theme.Back)
	c.Panel(c.box(boxX, y-50, boxWide, 100), 0, sceneEdge, theme.White, theme.Black)
	c.inside("computer", boxX+boxWide/2, y+12)
	c.arrow(boxX+boxWide+10, y, slice-wide-14, y, theme.Black)
	c.oval(slice, y, wide, tall, theme.White)
	for i := -2; i <= 2; i++ { // the slice is made of small squares
		part := float64(i) / 3
		reach := math.Sqrt(1 - part*part)
		c.line(sceneFine/2, theme.Black, [2]float64{slice + part*wide, y - reach*tall}, [2]float64{slice + part*wide, y + reach*tall})
		c.line(sceneFine/2, theme.Black, [2]float64{slice - reach*wide, y + part*tall}, [2]float64{slice + reach*wide, y + part*tall})
	}
	c.words("a slice", slice, y+high+30, canvas.Middle)
}

// mriDrawn draws protons whose axes a field turns and which give energy back as they realign.
func (s *sheet) mriDrawn(r image.Rectangle) {
	const (
		first, apart, wide     = 20, 320, 280
		top, tall              = 40, 230
		round, reach, tilt     = 26, 46, 60 // of a proton, of its arrow and how far that is turned
		names, step            = 312, 44
		rows, columns, spacing = 2, 3, 84
	)
	c := s.scene(r)
	for i, of := range []struct {
		tilt  float64
		words [2]string
	}{{0, [2]string{"in the", "magnetic field"}}, {tilt, [2]string{"radiofrequency", "field on"}}, {0, [2]string{"field off: energy", "is released"}}} {
		x := float64(first + apart*i)
		c.Panel(c.box(x, top, wide, tall), 0, sceneEdge, theme.White, theme.Black)
		sin, cos := math.Sincos(of.tilt * math.Pi / 180)
		for n := range rows * columns {
			px, py := x+wide/2+spacing*float64(n%columns-1), top+tall*(.28+.46*float64(n/columns))
			c.disc(px, py, round, theme.Flesh)
			col := color.Color(theme.Black)
			if of.tilt != 0 {
				col = theme.Sent
			}
			c.arrow(px-reach*sin, py+reach*cos, px+reach*sin, py-reach*cos, col)
		}
		if i > 0 {
			c.arrow(x-apart+wide+4, top+tall/2, x-4, top+tall/2, theme.Black)
		}
		for n, l := range of.words {
			c.words(l, x+wide/2, names+step*float64(n)/c.by, canvas.Middle)
		}
	}
	x := float64(first + apart*2 + wide/2)
	c.arrow(x+100, top+50, x+100, 6, theme.Back)
	c.words("to the sensors", x+80, 26, canvas.End)
}

// ultrasoundDrawn draws sound into a body and back from two structures at two depths.
func (s *sheet) ultrasoundDrawn(r image.Rectangle) {
	const (
		left, right, top, foot  = 60, 900, 110, 390
		one, two                = 300, 640
		near, deep              = 220, 330
		sender, senderTall, off = 84, 46, 22
		wide, tall              = 96, 24
	)
	c := s.scene(r)
	c.Panel(c.box(left, top, right-left, foot-top), 0, sceneEdge, theme.Flesh, theme.Black)
	for _, at := range [][2]float64{{one, near}, {two, deep}} {
		x, y := at[0], at[1]
		c.oval(x, y, wide, tall, theme.White)
		c.arrow(x-off, top, x-off, y-tall, theme.Sent)
		c.arrow(x+off, y-tall, x+off, top, theme.Back)
		c.Panel(c.box(x-sender, top-senderTall, 2*sender, senderTall), 0, sceneEdge, theme.Sender, theme.Black)
	}
	c.words("sender and sensor", (one+two)/2, top-senderTall-14, canvas.Middle)
	c.words("sound in", two-off-22, (top+deep)/2, canvas.End)
	c.words("sound back", two+off+22, (top+deep)/2, canvas.Start)
	c.words("a structure", one, near+tall+36, canvas.Middle)
	c.words("body", left+20, foot-18, canvas.Start)
}

// petDrawn draws photons from a tracer in a body to a ring of detectors, then the picture that is
// worked out of them.
func (s *sheet) petDrawn(r image.Rectangle) {
	const (
		x, y, inner, outer = 210, 200, 150, 186
		wide, tall         = 96, 66
		detectors, tracer  = 16, 14
		boxX, boxWide      = 490, 190
		image3, side, deep = 770, 110, 44
	)
	c := s.scene(r)
	c.oval(x, y, outer, outer, theme.Sender)
	c.oval(x, y, inner, inner, theme.White)
	for i := range detectors {
		sin, cos := math.Sincos(2 * math.Pi * (float64(i) + .5) / detectors)
		c.line(sceneEdge, theme.Black, [2]float64{x + inner*cos, y + inner*sin}, [2]float64{x + outer*cos, y + outer*sin})
	}
	c.oval(x, y, wide, tall, theme.Flesh)
	for _, turn := range []float64{20, 145, 200, 325} {
		sin, cos := math.Sincos(turn * math.Pi / 180)
		c.arrow(x+tracer*cos, y+tracer*sin, x+inner*cos, y+inner*sin, theme.Sent)
	}
	c.disc(x, y, tracer, theme.Back)
	c.words("tracer", x, y+tall+34, canvas.Middle)
	c.words("photons", x, y-tall-14, canvas.Middle)
	c.arrow(x+outer+12, y, boxX-10, y, theme.Black)
	c.words("detectors", x+outer+16, y-90, canvas.Start)
	c.Panel(c.box(boxX, y-50, boxWide, 100), 0, sceneEdge, theme.White, theme.Black)
	c.inside("computer", boxX+boxWide/2, y+12)
	c.arrow(boxX+boxWide+10, y, image3-10, y, theme.Black)
	front := c.box(image3, y-side/2, side, side)
	c.Panel(front, 0, sceneEdge, theme.White, theme.Black)
	c.line(sceneEdge, theme.Black, [2]float64{image3, y - side/2}, [2]float64{image3 + deep, y - side/2 - deep}, [2]float64{image3 + deep + side, y - side/2 - deep}, [2]float64{image3 + deep + side, y + side/2 - deep}, [2]float64{image3 + side, y + side/2})
	c.line(sceneEdge, theme.Black, [2]float64{image3 + side, y - side/2}, [2]float64{image3 + side + deep, y - side/2 - deep})
	c.words("a 3D image", image3+(side+deep)/2, y+side/2+44, canvas.Middle)
}

// microscopeDrawn draws light through a thing and a system of lenses to a larger image of it.
func (s *sheet) microscopeDrawn(r image.Rectangle) {
	const (
		y, lamp, object    = 190, 60, 250
		one, two, seen     = 390, 640, 890
		small, large       = 26, 130
		reach, bulge       = 110, 20
		round, names, wide = 30, 366, 11
		between            = 516 // where the first lens makes its image
		first              = 24  // how far that reaches from the axis
	)
	c := s.scene(r)
	c.line(sceneFine/2, theme.Black, [2]float64{lamp, y}, [2]float64{seen + 40, y})
	for _, x := range []float64{one, two} {
		p := c.at(x, y)
		c.glass(p[0], p[1], reach*c.by, bulge*c.by, sceneEdge)
	}
	for _, side := range []float64{-1, 1} {
		c.arrow(lamp+round, y+side*12, object-16, y+side*18, theme.Sent)
		// A ray from the top of the thing by each half of the lenses to where the image stands.
		c.line(sceneLine, theme.Sent, [2]float64{object, y - small}, [2]float64{one, y + side*first*1.5}, [2]float64{between, y + first}, [2]float64{two, y + first + side*first*1.6 + 24}, [2]float64{seen, y - large})
	}
	c.disc(lamp, y, round, theme.Sender)
	thing := func(x, high float64) {
		a, b := c.at(x, y+high*.6), c.at(x, y-high)
		atlas.Pointed(c.Canvas, a, b, wide, min(sceneHead, high*c.by), theme.Black)
	}
	thing(object, small)
	thing(seen, large)
	c.words("light", lamp, y+round+44, canvas.Middle)
	c.words("a small object", object-10, y+small+50, canvas.Middle)
	c.words("lenses", (one+two)/2, names-20, canvas.Middle)
	c.words("a larger image", seen+60, names-60, canvas.End)
}
