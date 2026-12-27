package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"anatomica/internal/application"
	"anatomica/internal/ui/paint"
)

func (p drawn) Tissues(h worded.Head, of application.TissuesPage) atlas.Drawn {
	return p.Said(p.Painter.Tissues(h, of), "tissues: %d steps", len(of.Steps))
}

func (p drawn) Entries(h worded.Head, of application.EntriesPage, page int) atlas.Drawn {
	return p.Said(p.Painter.Entries(h, of, page), "tissues: %s, page %d, with a photograph %v", h.Title, page, of.Pictured)
}

func (p drawn) Entry(h worded.Head, of application.EntryPage, hidden *application.HiddenPage, article bool, says string) atlas.Drawn {
	return p.Said(p.Painter.Entry(h, of, hidden, article, says), "tissues: %s, apart %v, photograph %v", of.Name, hidden != nil, of.Photo != nil)
}

func (p drawn) Closer(h worded.Head, of application.MicroPhoto) atlas.Drawn {
	return p.Said(p.Painter.Closer(h, of), "tissues: closer %s", of.ID)
}

func (p drawn) SideBySide(h worded.Head, of application.EntriesCompared) atlas.Drawn {
	return p.Said(p.Painter.SideBySide(h, of), "tissues: %s beside %s", of.Of[1].Name, of.Of[0].Name)
}

// entry is the kept page of one.
func entry(id string, v application.TissuesView) application.Page {
	return application.Page{Subject: application.Tissues, Tissues: application.TissuesAt{View: v, Entry: id}}
}

// FR-001, FR-008: one of the pages of tissues, cells and molecules opens, turns with the tablet and leads back to the front page.
func TestTissuesOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Tissues)
	r.Sees("tissues: 7 steps")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("tissues: 7 steps")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-050, FR-051: a step opens its example; a size its list, whose pages turn and which may show
// only those with a photograph; the list leads to an entry, whose foot leads back.
func TestFromTheScaleToAnEntry(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Tissues)
	r.Sees("7 steps")
	r.Does(paint.OpenStep, 4)
	r.Sees("tissues: Red blood cell")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("tissues: Cells, page -1")
	r.Does(paint.OpenSize, 2)
	r.Sees("tissues: Cell parts, page 0")
	r.Does(paint.OpenSize, 3)
	r.Sees("tissues: Molecules, page 0")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("7 steps")
	r.Does(paint.OpenSize, 0)
	r.Sees("tissues: Tissues, page 0, with a photograph false")
	r.Does(atlas.Turn, 1)
	r.Sees("page 1")
	r.Does(paint.OnlyPictured, 0)
	r.Sees("page 0, with a photograph true")
	r.Does(paint.OpenEntry, 0)
	r.Sees("photograph true")
}

// FR-052: closer and back; one beside another, each of which opens; what an entry leads to opens.
func TestTheWaysOfAnEntry(t *testing.T) {
	t.Parallel()
	r := over(t, entry("red-blood-cell", application.OneEntry))
	r.Sees("tissues: Red blood cell, apart false, photograph true")
	r.Does(paint.CloserPhoto, 0)
	r.Sees("tissues: closer blood")
	r.Does(paint.WholePhoto, 0)
	r.Sees("tissues: Red blood cell")
	r.Does(paint.CompareEntry, 0)
	r.Sees("tissues: Red blood cell: compare with")
	r.Does(paint.OpenEntry, 0)
	r.Sees("tissues: White blood cell beside Red blood cell")
	r.Does(paint.OpenOneOfTwo, 1)
	r.Sees("tissues: White blood cell, ")
	r.Does(paint.FollowEntry, 0)
	r.Sees()
}

// FR-011, FR-012: an entry whose photograph is kept apart shows its words with the way to see it;
// closer, kept from a time when it was not apart, does the same.
func TestAnEntryKeptApart(t *testing.T) {
	t.Parallel()
	r := over(t, entry("astrocyte", application.CloserEntry))
	r.Sees("tissues: Astrocyte, apart true, photograph false")
	r.Does(paint.ShowIt, 0)
	r.Sees("hidden", "asks true")
	r.Does(paint.ShowOne, 0)
	r.Sees("tissues: closer astrocyte")
}
