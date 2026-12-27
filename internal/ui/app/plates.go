package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"

	"anatomica/internal/application"
	"anatomica/internal/ui/paint"
)

// platesPainter draws the pages of the plates.
type platesPainter interface {
	Plates(h worded.Head, of application.PlatesPage, page int) atlas.Drawn
	Plate(h worded.Head, of application.PlatePage, says string) atlas.Drawn
	PlateCloser(h worded.Head, of application.PlatePage, about [2]float64) atlas.Drawn
}

// platesView is what of those pages the desk does not keep: whether a part of the plate is shown
// closer and what place on it that is about, in shares of its width and height (FR-077).
type platesView struct {
	closer bool
	about  [2]float64
}

// middle is that of a whole plate, which the button to look closer shows.
var middle = [2]float64{.5, .5}

func (a *pages) plates(p Painter, says string) atlas.Drawn {
	switch {
	case !a.desk.OnAPlate():
		return p.Plates(a.desk.Head(), a.desk.ThePlates(), a.view.page)
	case a.view.plates.closer:
		return p.PlateCloser(a.desk.Head(), a.desk.ThePlate(), a.view.plates.about)
	}
	return p.Plate(a.desk.Head(), a.desk.ThePlate(), says)
}

// platesTap answers a tap on one of them.
func (a *pages) platesTap(_ Painter, s atlas.Spot, at image.Point) {
	a.Leave()
	switch s.Act {
	case paint.SeePlate:
		a.desk.SeePlateAt(s.At)
	case paint.PlatesByYear, paint.PlatesByMaker:
		a.desk.ListPlates(s.Act == paint.PlatesByMaker)
		a.Turn(loop.LastLookedAt)
	case paint.PlateWay:
		a.desk.ThePlate().Ways[s.At].See()
	case paint.PlateCloser:
		a.view.plates = platesView{closer: true, about: middle}
	case paint.PlateParts:
		of := at.Sub(s.Box.Min)
		a.view.plates = platesView{closer: true, about: [2]float64{float64(of.X) / float64(s.Box.Dx()), float64(of.Y) / float64(s.Box.Dy())}}
	}
}
