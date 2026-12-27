package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// People is where the parts of the pages of the people sit: Cards those of the list, Homes the
// parts of the world to choose from and Person those of one, on whose page a plate is SmallPlate tall.
type People struct {
	Cards  []image.Rectangle
	Homes  atlas.Options
	Person Story

	SmallPlate int
}

// pictureCards are the places of a list of pictures.
func (g *Geometry) pictureCards() []image.Rectangle {
	const apart = 24
	x, w := g.Across()
	across, down := 4, 2
	if !g.Wide() {
		across, down = 3, 3
	}
	return atlas.Grid(image.Rect(x, atlas.PageTop, x+w, g.End()), across, down, apart)
}

func (g *Geometry) people() {
	const homes = 9 // with the choice of all of them
	x, w := g.Across()
	across, person, plate := 3, g.story(640, 900, 60, false), 272
	if !g.Wide() {
		across, person, plate = 2, g.story(560, 780, 60, true), 330
	}
	g.People = People{Cards: g.pictureCards(), Homes: atlas.OptionsFrom(x, atlas.PageTop, w, across, (homes+across-1)/across), Person: person, SmallPlate: plate}
}
