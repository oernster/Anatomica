package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Laboratory is where the parts of the pages of the experiments sit.
type Laboratory struct {
	Cards   []Card
	Buttons []image.Rectangle
	// Drawing is the box of an experiment's drawing.
	Drawing image.Rectangle
	// Facts are where the results start, on TitleY only where Settled says no other place.
	Facts atlas.Column
	// Beside is the column of what a result stands on where that is not under the results; it has no
	// room where it is.
	Beside     atlas.Column
	Chart      image.Rectangle // where the results are over it only its foot is fixed
	Hounsfield Hounsfield
}

// Card is that of an experiment: its drawing over its name and its question, whose X is the middle.
type Card struct {
	Box, Art   image.Rectangle
	Name, Asks atlas.Column
}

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
		tallDraw, tallHigh                = 720, 596
		chartX, chartY, chartW, chartHigh = 150, 800, 870, 400
		tallChartX, tallChartW, underEnd  = 160, 610, 200
	)
	l := Laboratory{Cards: g.cards(), Buttons: g.Along(buttons)}
	if g.Wide() {
		l.Drawing = rect(atlas.Margin, atlas.PageTop, 1000, 560)
		l.Facts = atlas.Column{X: wideX, Room: wideRoom}
		l.Chart = rect(chartX, chartY, chartW, chartHigh)
		l.Hounsfield = Hounsfield{
			Chart: atlas.Charted{Title: atlas.Column{X: atlas.Margin, Room: 1110, TitleY: 184}, Box: rect(190, 220, 960, 900)}, Words: atlas.Column{X: 1230, Room: 890, TitleY: atlas.PageTop},
		}
	} else {
		l.Drawing = rect(atlas.Side, atlas.PageTop, tallDraw, tallHigh)
		l.Facts = atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: tallRows}
		l.Beside = atlas.Column{X: besideX, Room: besideRoom}
		l.Chart = image.Rect(tallChartX, tallRows, tallChartX+tallChartW, g.End()-underEnd)
		l.Hounsfield = Hounsfield{
			Chart: atlas.Charted{Title: atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: 184}, Box: rect(210, 220, 1330, 700)}, Words: atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: 1050},
		}
	}
	g.Laboratory = l
}

// Settings are the places of so many settings beside the drawing, two in a row where the page is
// wide; foot is where the last ends.
func (g *Geometry) Settings(n int) (out []image.Rectangle, foot int) {
	const (
		apart, wideGap         = 20, 16
		tallX, tallRoom        = 810, 750
		few, fewGap, manyGap   = 4, 54, 14
		pair                   = 2
		wideColumn, wideAcross = 1080, 1040
	)
	y := atlas.PageTop
	for left := n; left > 0; {
		if !g.Wide() {
			gap := fewGap
			if n > few {
				gap = manyGap
			}
			out = append(out, rect(tallX, y, tallRoom, settingHigh))
			y, left = y+settingHigh+gap, left-1
			continue
		}
		row := min(left, pair)
		out = append(out, atlas.Grid(rect(wideColumn, y, wideAcross, settingHigh), row, 1, apart)...)
		y, left = y+settingHigh+wideGap, left-row
	}
	return out, y
}

// cards are the experiments with the chart beside them.
func (g *Geometry) cards() (out []Card) {
	const (
		gap, overStrip            = 24, 110 // the cards reach where other pages have their buttons
		in, over, under           = 40, 30, 180
		nameUp, asksUp, besideTxt = 78, 28, 14 // from the card's foot; the air beside its words
		more, fewer               = 3, 2
	)
	x, w := g.Across()
	across, down := fewer, more
	if g.Wide() {
		across, down = more, fewer
	}
	for _, b := range atlas.Grid(image.Rect(x, atlas.PageTop, x+w, g.End()+overStrip), across, down, gap) {
		mid, room := b.Min.X+b.Dx()/2, b.Dx()-besideTxt-besideTxt
		out = append(out, Card{
			Box: b, Art: rect(b.Min.X+in, b.Min.Y+over, b.Dx()-in-in, b.Dy()-under),
			Name: atlas.Column{X: mid, Room: room, TitleY: b.Max.Y - nameUp}, Asks: atlas.Column{X: mid, Room: room, TitleY: b.Max.Y - asksUp},
		})
	}
	return out
}
