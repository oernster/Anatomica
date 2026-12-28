package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Laboratory is where the parts of the pages of the experiments sit.
type Laboratory struct {
	Cards   []Card
	Buttons []image.Rectangle
	// Facts are where the results start, on TitleY only where Settled says no other place.
	Facts atlas.Column
	// Beside is the column of what a result stands on where that is not under the results; it has no
	// room where it is.
	Beside     atlas.Column
	Chart      image.Rectangle // where the results are over it only its foot is fixed
	Hounsfield Hounsfield
}

// Card is that of an experiment: its drawing over or beside its name and its question, which stand
// about the middle of Words.
type Card struct{ Box, Art, Words image.Rectangle }

// Hounsfield is the page of that chart.
type Hounsfield struct {
	Chart atlas.Charted
	Words atlas.Column
}

// settingHigh is how tall a setting is with its limits under it.
const settingHigh = 108

func (g *Geometry) laboratory() {
	const (
		buttons                           = 3
		wideX, wideRoom, tallRows         = 1080, 1040, 806
		besideX, besideRoom               = 830, 730
		chartX, chartY, chartW, chartHigh = 150, 800, 870, 400
		tallChartX, tallChartW, underEnd  = 160, 610, 200
	)
	l := Laboratory{Cards: g.cards(), Buttons: g.Along(buttons)}
	if g.Wide() {
		l.Facts = atlas.Column{X: wideX, Room: wideRoom}
		l.Chart = rect(chartX, chartY, chartW, chartHigh)
		l.Hounsfield = Hounsfield{
			Chart: atlas.Charted{Title: atlas.Column{X: atlas.Margin, Room: 1110, TitleY: 184}, Box: rect(190, 220, 960, 900)}, Words: atlas.Column{X: 1230, Room: 890, TitleY: atlas.PageTop},
		}
	} else {
		l.Facts = atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: tallRows}
		l.Beside = atlas.Column{X: besideX, Room: besideRoom}
		l.Chart = image.Rect(tallChartX, tallRows, tallChartX+tallChartW, g.End()-underEnd)
		l.Hounsfield = Hounsfield{
			Chart: atlas.Charted{Title: atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: 184}, Box: rect(210, 220, 1330, 700)}, Words: atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: 1050},
		}
	}
	g.Laboratory = l
}

// Bench is where the drawing of an experiment and its settings are; Foot is where the settings end.
type Bench struct {
	Drawing  image.Rectangle
	Settings []image.Rectangle
	Foot     int
}

// Bench is that of so many settings. An abreast one has a drawing of several side by side: where the
// page is tall that is as wide as the page with the settings under it, two in a row; elsewhere they
// are beside it, closer together.
func (g *Geometry) Bench(n int, abreast bool) Bench {
	const (
		apart, wideGap, closeGap = 20, 16, 10
		tallX, tallRoom          = 810, 750
		few, fewGap, manyGap     = 4, 54, 14
		pair                     = 2
		wideColumn, wideAcross   = 1080, 1040
		wideDraw, wideHigh       = 1000, 560
		tallDraw, tallHigh       = 720, 596
		abreastHigh, under       = 440, 24
	)
	b := Bench{Drawing: rect(atlas.Margin, atlas.PageTop, wideDraw, wideHigh)}
	x, room, y, across, gap := wideColumn, wideAcross, atlas.PageTop, pair, wideGap
	switch {
	case g.Wide() && abreast:
		gap = closeGap
	case g.Wide():
	case abreast:
		b.Drawing = rect(atlas.Side, atlas.PageTop, atlas.SideRoom, abreastHigh)
		x, room, y, gap = atlas.Side, atlas.SideRoom, b.Drawing.Max.Y+under, manyGap
	default:
		b.Drawing = rect(atlas.Side, atlas.PageTop, tallDraw, tallHigh)
		x, room, across, gap = tallX, tallRoom, 1, fewGap
		if n > few {
			gap = manyGap
		}
	}
	for left := n; left > 0; left -= across {
		b.Settings = append(b.Settings, atlas.Grid(rect(x, y, room, settingHigh), min(left, across), 1, apart)...)
		y += settingHigh + gap
	}
	b.Foot = y
	return b
}

// cards are the experiments with the chart beside them.
func (g *Geometry) cards() (out []Card) {
	const (
		gap, overStrip                = 20, 110 // the cards reach where other pages have their buttons
		in, over, words, inside       = 34, 40, 230, 12
		tallIn, tallOver, art, beside = 26, 46, 300, 24
		more, fewer                   = 5, 2
	)
	x, w := g.Across()
	across, down := fewer, more
	if g.Wide() {
		across, down = more, fewer
	}
	for _, b := range atlas.Grid(image.Rect(x, atlas.PageTop, x+w, g.End()+overStrip), across, down, gap) {
		c := Card{Box: b, Art: rect(b.Min.X+tallIn, b.Min.Y+tallOver, art, b.Dy()-tallOver-tallOver)}
		c.Words = image.Rect(c.Art.Max.X+beside, b.Min.Y, b.Max.X-inside, b.Max.Y)
		if g.Wide() {
			c.Words = image.Rect(b.Min.X+inside, b.Max.Y-words, b.Max.X-inside, b.Max.Y)
			c.Art = image.Rect(b.Min.X+in, b.Min.Y+over, b.Max.X-in, c.Words.Min.Y-inside)
		}
		out = append(out, c)
	}
	return out
}
