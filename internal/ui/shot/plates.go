package shot

import (
	"remarkablepro-common/ui/atlas/loop"

	"anatomica/internal/application"
	"anatomica/internal/domain/things"
	"anatomica/internal/ui/paint"
)

// platesShots are the pages of the plates: one that nothing is known to be wrong with, the page of
// the list that has it, one with a known error and a part of that in its own pixels.
func platesShots(add adds, p *paint.Painter, d *application.Desk) {
	d.See(things.Ref{Kind: things.Plate, ID: "vesalius-muscles"})
	add("plate", p.Plate(d.Head(), d.ThePlate(), ""))
	d.First()
	add("plates", p.Plates(d.Head(), d.ThePlates(), loop.LastLookedAt))
	d.See(things.Ref{Kind: things.Plate, ID: "golgi"})
	add("plate-wrong", p.Plate(d.Head(), d.ThePlate(), ""))
	add("plate-closer", p.PlateCloser(d.Head(), d.ThePlate(), [2]float64{.5, .5}))
}
