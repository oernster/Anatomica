package app

import (
	"image"
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"anatomica/internal/application"
	"anatomica/internal/ui/paint"
)

func (p drawn) Plates(h worded.Head, of application.PlatesPage, page int) atlas.Drawn {
	return p.Said(p.Painter.Plates(h, of, page), "plates: %d, by maker %v", len(of.Tiles), of.ByMaker)
}

func (p drawn) Plate(h worded.Head, of application.PlatePage, says string) atlas.Drawn {
	return p.Said(p.Painter.Plate(h, of, says), "plates: one, %s", h.Title)
}

func (p drawn) PlateCloser(h worded.Head, of application.PlatePage, about [2]float64) atlas.Drawn {
	return p.Said(p.Painter.PlateCloser(h, of, about), "closer %.1f %.1f", about[0], about[1])
}

// FR-001, FR-008: one of the pages of the plates opens, turns with the tablet and leads back to the front page.
func TestPlatesOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Plates)
	r.Sees("plates: 40")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("plates: 40")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-075: the plates stand by their makers and by their years; a tap on one opens it.
func TestTheListsOfThePlates(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Plates)
	r.Sees("plates: 40", "by maker false")
	r.Does(paint.PlatesByMaker, 0)
	r.Sees("plates: 40", "by maker true")
	r.Does(paint.PlatesByYear, 0)
	r.Sees("plates: 40", "by maker false")
	r.Does(paint.SeePlate, 0)
	r.Sees("plates: one, The two eyes and the nerves that join behind them")
}

// FR-076: the plate of the muscles leads to Vesalius.
func TestTheWayFromAPlate(t *testing.T) {
	t.Parallel()
	r := over(t, plate("vesalius-muscles"))
	r.Sees("plates: one, Muscles")
	r.Does(paint.PlateWay, 0)
	r.Sees("person Andreas Vesalius")
}

// FR-077: the button shows the middle of a plate closer and a tap on the plate the part under it;
// each leads back to the whole plate, which has neither where it is held no larger.
func TestAPlateCloser(t *testing.T) {
	t.Parallel()
	const wide, high = 1600, 2400
	r := newRig(t)
	r.picture = func(string, bool) (image.Image, error) { return image.NewGray(image.Rect(0, 0, wide, high)), nil }
	r.store.State.Bookmarks = []application.Page{plate("vesalius-muscles")}
	r.start()
	r.Sees("front")
	r.Does(atlas.Go, atlas.NavBookmarks)
	r.Sees("bookmarks 1")
	r.Does(atlas.Bookmark, 0)
	r.Sees("plates: one, Muscles")
	r.Does(paint.PlateCloser, 0)
	r.Sees("closer 0.5 0.5")
	r.Does(paint.PlateWhole, 0)
	r.Sees("plates: one, Muscles")
	of := r.Box(paint.PlateParts, 0)
	r.Screen.Tap(of.Min.Add(image.Pt(of.Dx()/5, of.Dy()*4/5)))
	r.Sees("closer 0.2 0.8")
	r.Does(paint.PlateWhole, 0)
	r.Sees("plates: one, Muscles")
}
