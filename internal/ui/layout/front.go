package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Tile is a subject's on the front page, with a line under its name.
type Tile struct {
	atlas.Tile
	UnderY int
}

// Day is the structure of the day: its picture with the caption under it, its name and what is told
// of it. In landscape the words stand under the picture, the lines over the sentences in the middle
// of the box, so that X is their middle; in portrait they stand beside it.
type Day struct {
	Box, Picture                   image.Rectangle
	Caption, Heading, Name, Credit atlas.Column
	Told                           atlas.Column
	Foot                           int // where the sentences end
}

// front places the structure of the day beside two rows of tiles or over them.
func (g *Geometry) front() {
	const (
		across, down, apart   = 4, 2, 24
		inside, words, nameUp = 16, 130, 74 // round a drawing; under it
		underUp               = 26
	)
	tiles := rect(60, 736, 1500, 1244)
	g.Day = Day{
		Box: rect(60, 152, 1500, 560), Picture: rect(80, 172, 600, 480),
		Caption: atlas.Column{X: 380, Room: 620, TitleY: 688}, Heading: atlas.Column{X: 710, Room: 830, TitleY: 212}, Name: atlas.Column{X: 710, Room: 830, TitleY: 290},
		Told: atlas.Column{X: 710, Room: 830, TitleY: 356}, Foot: 652, Credit: atlas.Column{X: 710, Room: 830, TitleY: 688},
	}
	if g.Wide() {
		tiles = rect(704, 152, 1416, 1290)
		g.Day = Day{
			Box: rect(40, 152, 640, 1290), Picture: rect(60, 236, 600, 520),
			Caption: atlas.Column{X: 360, Room: 620, TitleY: 792}, Heading: atlas.Column{X: 360, Room: 620, TitleY: 208}, Name: atlas.Column{X: 360, Room: 600, TitleY: 876},
			Told: atlas.Column{X: 70, Room: 580, TitleY: 952}, Foot: 1372, Credit: atlas.Column{X: 360, Room: 620, TitleY: 1418},
		}
	}
	for _, t := range atlas.Tiles(atlas.Grid(tiles, across, down, apart), inside, words, nameUp) {
		g.Front = append(g.Front, Tile{Tile: t, UnderY: t.Box.Max.Y - underUp})
	}
}
