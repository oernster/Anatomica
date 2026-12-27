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

// toScale is said of the lengths along the axis.
const toScale = "Distances to scale"

// lensDrawn draws a lens with a thing before it, distances along the axis to scale, with the three
// rays that make its image; where there is no image they go on until the edge of the drawing.
func (s *sheet) lensDrawn(of application.LensDrawing, r image.Rectangle) {
	const (
		side, axis, says        = 60, .47, 48
		tall, most              = .2, .33 // of the height: of the thing and the most the image may take
		glass, bulge            = 190, 26
		ray, thin, focus, edge  = 6, 3, 10, 4
		past                    = 1.5 // of the focal length: how far is shown behind a lens with no image
		dims, inside, textInset = 76, 8, 24
		thingWide, thingHead    = 12, 34
		focusPx, under          = 32, 48
	)
	wide, high := float64(r.Dx()), float64(r.Dy())
	before, behind := max(of.Object, of.Focal), max(of.Image, of.Focal)
	if of.None != "" {
		behind = past * of.Focal
	}
	scale := (wide - 2*side) / (before + behind)
	x, y := float64(r.Min.X)+side+before*scale, float64(r.Min.Y)+axis*high
	up := tall * high
	if size := math.Abs(of.Size); size*up > most*high {
		up = most * high / size
	}
	thing, image1 := x-of.Object*scale, x+of.Image*scale

	first := image.Pt(r.Min.X+textInset, r.Min.Y+says)
	if of.None == "" {
		s.Say(toScale, first, scalePx, canvas.Sans, theme.Black, canvas.Start)
	} else { // why there is none stands clear of the lens
		s.Shrunk(of.None, first, r.Dx()-textInset-textInset, canvas.SansBold, canvas.Start, saysPx, atlas.LeastPx)
		s.Say(toScale, image.Pt(r.Max.X-textInset, r.Max.Y-dims+under), scalePx, canvas.Sans, theme.Black, canvas.End)
	}
	s.Line(float64(r.Min.X+textInset), y, float64(r.Max.X-textInset), y, thin, theme.Black)
	s.glass(x, y, glass, bulge, edge)
	crowd := &atlas.Crowd{Room: r.Inset(inside), Taken: []image.Rectangle{image.Rect(r.Min.X, r.Min.Y, r.Min.X+r.Dx()/2, r.Min.Y+says+inside)}}
	rays := [3]points{}
	if of.None == "" {
		for i, at := range []float64{up, 0, of.Size * up} {
			rays[i] = points{{thing, y - up}, {x, y - at}, {image1, y - of.Size*up}}
		}
	} else {
		clip := r.Inset(textInset)
		for i, at := range []float64{up, 0, -up / 2} {
			// A thin lens turns a ray by its height over the focal length.
			slope := (at-up)/of.Object - at/of.Focal
			end := float64(clip.Max.X)
			if drop := -slope / scale; drop > 0 {
				end = min(end, x+(float64(clip.Max.Y-dims)-(y-at))/drop)
			}
			rays[i] = points{{thing, y - up}, {x, y - at}, {end, y - at - slope*(end-x)/scale}}
		}
	}
	for i, line := range rays {
		screens.Strokes(s.Canvas, theme.Rays[i], ray, line)
		crowd.Lines = append(crowd.Lines, line)
	}
	s.stands(thing, y, up, thingWide, thingHead)
	if of.None == "" {
		s.stands(image1, y, of.Size*up, thingWide, thingHead)
	}
	for _, f := range []float64{x - of.Focal*scale, x + of.Focal*scale} {
		s.Disc(f, y, focus, theme.Black)
		s.Disc(f, y, focus-edge, theme.White)
	}
	low := float64(r.Max.Y - dims)
	below := atlas.Beside{Y: 46, Anchor: canvas.Middle}
	s.measured(crowd, thing, x, low, of.ObjectSays)
	if of.None == "" {
		s.measured(crowd, x, image1, low, of.ImageSays)
		s.Beside(crowd, "image", [2]float64{image1, y - of.Size*up}, saysPx, canvas.Sans, atlas.Beside{Y: 44, Anchor: canvas.Middle}, atlas.Beside{X: 20, Y: 12, Anchor: canvas.Start})
	}
	s.Beside(crowd, "object", [2]float64{thing, y}, saysPx, canvas.Sans, atlas.Beside{X: 4, Y: 46, Anchor: canvas.Start}, atlas.Beside{X: -4, Y: 46, Anchor: canvas.End}, atlas.Beside{Y: -int(up) - 20, Anchor: canvas.Middle})
	s.Beside(crowd, "focus", [2]float64{x - of.Focal*scale, y}, focusPx, canvas.Sans, below)
}

// measured draws how far it is between two places with what it is, under the line where that has
// room.
func (s *sheet) measured(c *atlas.Crowd, from, to, y float64, says string) {
	const in, under = 4, 50
	s.span([2]float64{from + in, y}, [2]float64{to - in, y})
	c.Lines = append(c.Lines, points{{from, y}, {to, y}})
	mid := (from + to) / 2
	s.Beside(c, says, [2]float64{mid, y}, settingPx, canvas.SansBold, atlas.Beside{Y: under, Anchor: canvas.Middle},
		atlas.Beside{X: int(to-from) / 2, Y: under, Anchor: canvas.End}, atlas.Beside{X: -int(to-from) / 2, Y: under, Anchor: canvas.Start})
}

// stands draws the arrow that stands for a thing or its image: up from the axis, down where high
// is less than 0. A low one has a small head.
func (s *sheet) stands(x, y, high, wide, head float64) {
	const part = .6
	least := math.Abs(high) * part
	atlas.Pointed(s.Canvas, [2]float64{x, y}, [2]float64{x, y - high}, min(wide, least), min(head, least), theme.Black)
}

// glass draws a lens about a place, so far up and down and so far to each side.
func (s *sheet) glass(x, y, reach, bulge, edge float64) {
	// Each face is a part of a circle through both ends of the lens and its own middle.
	radius := (reach*reach + bulge*bulge) / (2 * bulge)
	open := math.Asin(reach/radius) * 180 / math.Pi
	glass := append(atlas.Arc(x+bulge-radius, y, radius, -open, open), atlas.Arc(x-bulge+radius, y, radius, 180-open, 180+open)...)
	s.Polygon(glass, theme.Glass)
	screens.Strokes(s.Canvas, theme.Black, edge, append(glass, glass[0]))
}

// cardDrawn draws what an experiment is of on its card.
func (s *sheet) cardDrawn(v application.LaboratoryView, r image.Rectangle) {
	const channel, lines = .15, 5 // over and under the channel, of the height
	switch v {
	case application.TubeBench:
		in := int(channel * float64(r.Dy()))
		s.Channel(image.Rect(r.Min.X, r.Min.Y+in, r.Max.X, r.Max.Y-in), atlas.Flowing{Lines: lines, Way: 1, Liquid: theme.Liquid, Strokes: theme.Strokes})
	case application.LeverBench:
		s.leverCard(r)
	case application.LensBench:
		s.lensCard(r)
	case application.SheetBench:
		s.sheetCard(r)
	case application.ScannerBench:
		s.scannerCard(r)
	default:
		s.hounsfieldCard(r)
	}
}

func (s *sheet) leverCard(r image.Rectangle) {
	const (
		pivotX, half, wide, tall, edge = 70, 14, 40, 76, 5
		in, held                       = 30, .34
		shaft, head                    = 14, 36
	)
	x, y := float64(r.Min.X), float64(r.Min.Y+r.Dy()/2)
	s.pivot(x+pivotX, y+half, wide, tall, edge)
	s.Panel(image.Rect(r.Min.X+in, int(y)-half, r.Max.X-in, int(y)+half), 0, edge, theme.Bar, theme.Black)
	right, left := float64(r.Max.X-in-in), x+held*float64(r.Dx())
	atlas.Pointed(s.Canvas, [2]float64{right, y + half}, [2]float64{right, float64(r.Max.Y)}, shaft, head, theme.Turning)
	atlas.Pointed(s.Canvas, [2]float64{left, y - half}, [2]float64{left, float64(r.Min.Y)}, shaft, head, theme.Holding)
}

func (s *sheet) lensCard(r image.Rectangle) {
	const (
		at, axis, tall        = .62, .42, .32
		in, bulge, edge, thin = 20, 24, 4, 3
		ray, wide, head       = 6, 12, 32
	)
	w, h := float64(r.Dx()), float64(r.Dy())
	x, y, up := float64(r.Min.X)+at*w, float64(r.Min.Y)+axis*h, tall*h
	s.Line(float64(r.Min.X), y, float64(r.Max.X), y, thin, theme.Black)
	s.glass(x, y, y-float64(r.Min.Y), bulge, edge)
	thing := float64(r.Min.X + in)
	behind := (x - thing) / 2 // as far as an image of half the size stands
	for i, hits := range []float64{up, 0, -up / 2} {
		screens.Strokes(s.Canvas, theme.Rays[i], ray, points{{thing, y - up}, {x, y - hits}, {x + behind, y + up/2}})
	}
	s.stands(thing, y, up, wide, head)
	s.stands(x+behind, y, -up/2, wide, head)
}

func (s *sheet) sheetCard(r image.Rectangle) {
	const (
		from, to, reach    = .42, .6, .2
		edge, in           = 4, 14
		rows, columns      = 6, 9
		radius, side, room = 9, 24, 40
		byRow, byColumn    = 5, 7
		most               = 7 // of nine places
		shaft, head        = 16, 42
	)
	w := float64(r.Dx())
	a, b := float64(r.Min.X)+from*w, float64(r.Min.X)+to*w
	s.Panel(r, 0, edge, theme.White, theme.Black)
	s.Panel(image.Rect(int(a), r.Min.Y, int(b), r.Max.Y), 0, edge, theme.Film, theme.Black)
	for col := range columns {
		for row := range rows {
			if (col*byColumn+row*byRow)%columns < most {
				s.Disc(float64(r.Min.X+side)+(a-float64(r.Min.X+room))*float64(col)/(columns-1), float64(r.Min.Y)+float64(r.Dy())*(float64(row)+.5)/rows, radius, theme.Substance)
			}
		}
	}
	y := float64(r.Min.Y + r.Dy()/2)
	atlas.Pointed(s.Canvas, [2]float64{a + in, y}, [2]float64{b + reach*w, y}, shaft, head, theme.Passing)
}

func (s *sheet) scannerCard(r image.Rectangle) {
	const from, to, edge, rays, through = .36, .64, 4, 9, 1
	block := image.Rect(r.Min.X+int(from*float64(r.Dx())), r.Min.Y, r.Min.X+int(to*float64(r.Dx())), r.Max.Y)
	s.Panel(block, 0, edge, theme.Grey, theme.Black)
	s.beams(r, block, rays, through)
}

// hounsfieldCard has the shape of the chart: a number that falls from one energy to the next.
func (s *sheet) hounsfieldCard(r image.Rectangle) {
	const axis, joins, on, off = 5, 5, 16, 12
	// Where the points stand on the card, in hundredths across and up.
	falls := points{{8, 88}, {16, 64}, {24, 51}, {40, 39}, {56, 33}, {96, 29}}
	screens.Strokes(s.Canvas, theme.Black, axis, points{{float64(r.Min.X), float64(r.Min.Y)}, {float64(r.Min.X), float64(r.Max.Y)}, {float64(r.Max.X), float64(r.Max.Y)}})
	for i, p := range falls {
		falls[i] = [2]float64{float64(r.Min.X) + p[0]/100*float64(r.Dx()), float64(r.Max.Y) - p[1]/100*float64(r.Dy())}
	}
	s.Dashed(falls, joins, atlas.Dashes{On: on, Off: off}, theme.Black)
	for _, p := range falls {
		s.Spotted(p, true)
	}
}
