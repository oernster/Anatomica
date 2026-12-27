package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"

	"anatomica/internal/application"
	"anatomica/internal/ui/paint"
)

// tissuesPainter draws the pages of tissues, cells and molecules.
type tissuesPainter interface {
	Tissues(h worded.Head, of application.TissuesPage) atlas.Drawn
	Entries(h worded.Head, of application.EntriesPage, page int) atlas.Drawn
	Entry(h worded.Head, of application.EntryPage, hidden *application.HiddenPage, article bool, says string) atlas.Drawn
	Closer(h worded.Head, of application.MicroPhoto) atlas.Drawn
	SideBySide(h worded.Head, of application.EntriesCompared) atlas.Drawn
}

func (a *pages) tissues(p Painter, says string) atlas.Drawn {
	h := a.desk.Head()
	switch a.desk.Page().Tissues.View {
	case application.AllOfAKind, application.PickEntry:
		return p.Entries(h, a.desk.TheEntries(), a.view.page)
	case application.EntriesBeside:
		return p.SideBySide(h, a.desk.SideBySide())
	case application.OneEntry, application.CloserEntry:
		of := a.desk.TheEntry()
		// A page kept from closer shows the entry when its photograph has been put apart since.
		if a.desk.Page().Tissues.View == application.CloserEntry && of.Photo != nil {
			return p.Closer(h, *of.Photo)
		}
		var apart *application.HiddenPage
		if hidden, is := a.desk.Hidden(); is {
			apart = &hidden
		}
		return p.Entry(h, of, apart, a.desk.Article() != "", says)
	}
	return p.Tissues(h, a.desk.TheTissues())
}

// tissuesTap answers a tap on one of them.
func (a *pages) tissuesTap(_ Painter, s atlas.Spot, _ image.Point) {
	a.view = view{}
	switch s.Act {
	case paint.OpenStep:
		a.desk.SeeStep(s.At)
	case paint.OpenSize:
		a.desk.SeeSize(s.At)
	case paint.OnlyPictured:
		a.desk.TurnPictured()
	case paint.OpenEntry:
		a.desk.SeeEntry(s.At)
	case paint.FollowEntry:
		a.desk.FollowEntry(s.At)
	case paint.CloserPhoto:
		a.desk.SeeCloser()
	case paint.WholePhoto:
		a.desk.BackToEntry()
	case paint.CompareEntry:
		a.desk.PickEntryBeside()
		a.view.page = loop.LastLookedAt
	case paint.OpenOneOfTwo:
		a.desk.SeeOneOfTwo(s.At)
	}
}
