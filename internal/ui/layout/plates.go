package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Plates is where the parts of the pages of the plates sit: Cards those of the list, Plate those of
// one and Closer the room for a part of it in its own pixels.
type Plates struct {
	Cards  []image.Rectangle
	Plate  Story
	Closer image.Rectangle
}

func (g *Geometry) plates() {
	plate := g.story(640, g.End()-atlas.PageTop, 60, false)
	if !g.Wide() {
		plate = g.story(760, 1330, 50, true)
	}
	x, w := g.Across()
	g.Plates = Plates{Cards: g.pictureCards(), Plate: plate, Closer: image.Rect(x, atlas.PageTop, x+w, g.End())}
}
