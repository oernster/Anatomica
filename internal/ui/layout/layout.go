// Package layout is where everything sits on the app's screens, in pixels, in each layout: the
// places of the approved drawings. It draws nothing.
package layout

import (
	"image"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/screens"
)

func rect(x, y, w, h int) image.Rectangle { return screens.Rect(x, y, w, h) }

// Geometry is one layout: what the apps share, then each of this one's pages.
type Geometry struct {
	atlas.Geometry

	Front      []Tile
	Day        Day
	Apart      atlas.Column // of what is kept apart and of what is said on the first start
	Body       Body
	Systems    Systems
	Structure  Structure
	Tissues    Tissues
	Processes  Processes
	Timeline   Timeline
	People     People
	Plates     Plates
	Laboratory Laboratory
	Seeing     Seeing
}

// The two layouts.
var (
	Landscape = of(surface.Landscape)
	Portrait  = of(surface.Portrait)
)

// For is the geometry of layout l.
func For(l surface.Layout) Geometry {
	if l == surface.Portrait {
		return Portrait
	}
	return Landscape
}

func of(l surface.Layout) Geometry {
	g := Geometry{Geometry: atlas.For(l)}
	for _, place := range []func(){g.front, g.apart, g.body, g.systems, g.structure, g.tissues, g.processes, g.timeline, g.people, g.plates, g.laboratory, g.seeing} {
		place()
	}
	return g
}

// apart stands down the middle of the page.
func (g *Geometry) apart() {
	const down = 260
	g.Apart = atlas.Column{X: 160, Room: 1300, TitleY: down}
	if g.Wide() {
		g.Apart = atlas.Column{X: 420, Room: 1280, TitleY: down}
	}
}
