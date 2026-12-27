package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"anatomica/internal/application"
	"anatomica/internal/domain/things"
	"anatomica/internal/ui/paint"
)

// seeingPainter draws the pages of the ways of seeing and of their words.
type seeingPainter interface {
	Seeing(h worded.Head, of application.SeeingPage) atlas.Drawn
	Method(h worded.Head, of application.WayPage) atlas.Drawn
	Term(h worded.Head, of application.TermPage, says string) atlas.Drawn
	Terms(h worded.Head, of application.TermsListed, page int) atlas.Drawn
}

func (a *pages) seeing(p Painter, says string) atlas.Drawn {
	switch a.desk.Page().Laboratory.View {
	case application.OneWay:
		return p.Method(a.desk.Head(), a.desk.TheWay())
	case application.OneTerm:
		return p.Term(a.desk.Head(), a.desk.TheTerm(), says)
	case application.EveryTerm:
		return p.Terms(a.desk.Head(), a.desk.TheTerms(), a.view.page)
	}
	return p.Seeing(a.desk.Head(), a.desk.TheSeeing())
}

// seeingTap answers a tap on one of them. A page it leads to opens as it does from anywhere.
func (a *pages) seeingTap(_ Painter, s atlas.Spot, _ image.Point) {
	switch s.Act {
	case paint.SeeWay:
		a.desk.See(things.Ref{Kind: things.Way, ID: a.desk.TheSeeing().Cards[s.At].ID})
	case paint.SeeWayLead:
		a.desk.TheWay().Leads[s.At].See()
	case paint.SeeOldPlate:
		a.desk.See(things.Ref{Kind: things.Plate, ID: a.desk.TheWay().Plate.ID})
	case paint.SeeOtherTerm:
		a.desk.TheTerm().Others[s.At].See()
	case paint.SeeTerms:
		a.view = view{}
		a.desk.SeeTerms()
	case paint.OpenTerm:
		a.desk.OpenTerm(s.At)
	}
}
