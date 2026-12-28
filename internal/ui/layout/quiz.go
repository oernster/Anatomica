package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// LeastTouch is the side of the square that has room in every part a quiz asks for, which is that of a
// fingertip or of an unsteady pen (FR-103).
const LeastTouch = 24

// Quiz is the page of a question.
type Quiz struct {
	Turned    atlas.Column // the words over the picture
	Figure    image.Rectangle
	Names     atlas.Column // right of the picture, kept clear so that the picture never moves
	Top, Foot int          // between which they stand
	Sorts     []image.Rectangle
	Words     atlas.Column // from the bar on
}

func (g *Geometry) quiz() {
	const (
		over, top, air = 182, 200, 76
		clear          = 14 // between the picture and the names
		sorts, gap     = 4, 14
		under          = 6 // the choices
	)
	x, w := g.Across()
	q := &g.Body.Quiz
	if g.Wide() {
		const wide, names, px, pw, tall, across = 1180, 326, 1260, 860, 84, 2
		q.Figure = image.Rect(x, top, x+wide-names-clear, g.End())
		q.Names = atlas.Column{X: x + wide - names, Room: names}
		q.Turned = atlas.Column{X: x, Room: q.Figure.Dx(), TitleY: over}
		q.Sorts = atlas.Grid(rect(px, atlas.PageTop, pw, tall*sorts/across+gap), across, sorts/across, gap)
		q.Words = atlas.Column{X: px, Room: pw, TitleY: q.Sorts[sorts-1].Max.Y + gap + under}
	} else {
		const names, tall, high, down = 360, 980, 88, 24
		q.Figure = image.Rect(x+names+clear, top, x+w-names-clear, top+tall)
		q.Names = atlas.Column{X: x + w - names, Room: names}
		q.Turned = atlas.Column{X: x, Room: w, TitleY: over}
		q.Sorts = atlas.Grid(rect(x, top+tall+down, w, high), sorts, 1, gap)
		q.Words = atlas.Column{X: x, Room: w, TitleY: q.Sorts[0].Max.Y + gap + under}
	}
	q.Top, q.Foot = top+air, q.Figure.Max.Y-air
}
