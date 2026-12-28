package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"anatomica/internal/application"
	"anatomica/internal/ui/paint"
)

// bodyPainter draws the pages of the body; WhereWhole and PartAt find what a tap on one of its
// pictures means.
type bodyPainter interface {
	Body(h worded.Head, of application.BodyPage) atlas.Drawn
	Region(h worded.Head, of application.RegionPage) atlas.Drawn
	Origin(h worded.Head, of application.OriginPage) atlas.Drawn
	BodyList(h worded.Head, of application.BodyListing, page int) atlas.Drawn
	Quiz(h worded.Head, of application.QuizPage) atlas.Drawn

	WhereWhole(of application.BodyPage, at image.Rectangle) image.Rectangle
	PartAt(view string, in image.Rectangle, tap image.Point, named func(number int) bool) int
}

// bodyView is the list that shows in the place of a page of the body; none at first.
type bodyView struct{ lists bodyLists }

type bodyLists int

const (
	noBodyList bodyLists = iota
	ofPicture
	ofRegions
)

func (a *pages) body(p Painter, _ string) atlas.Drawn {
	h := a.desk.Head()
	if a.view.body.lists != noBodyList {
		return p.BodyList(h, a.bodyListing(), a.view.page)
	}
	switch a.desk.Page().Body.View {
	case application.OneRegion:
		return p.Region(h, a.desk.TheRegion())
	case application.Origin:
		return p.Origin(h, a.desk.TheOrigin())
	case application.Quiz:
		return p.Quiz(h, a.desk.TheQuiz())
	}
	return p.Body(h, a.desk.TheBody())
}

func (a *pages) bodyListing() application.BodyListing {
	if a.view.body.lists == ofRegions {
		return a.desk.ListRegions()
	}
	return a.desk.ListBody()
}

// bodyTap answers a tap on one of them. s is the place it fell in: that of a picture is where the
// picture stands.
func (a *pages) bodyTap(p Painter, s atlas.Spot, at image.Point) {
	listing := a.view.body.lists
	switch s.Act {
	case paint.ShowLayer:
		a.desk.ShowLayer(application.Layer(s.At))
	case paint.ShowSide:
		a.desk.ShowSide(s.At == 1)
	case paint.TouchBody:
		of := a.desk.TheBody()
		a.desk.TouchBody(p.PartAt(of.Figure.View, p.WhereWhole(of, s.Box), at, a.desk.Named(of.Figure.View)))
	case paint.TouchRegion:
		view := a.desk.TheRegion().Layers[s.At].Figure.View
		a.desk.TouchRegion(s.At, p.PartAt(view, s.Box, at, a.desk.Named(view)))
	case paint.OpenBeside:
		of := a.desk.TheBody()
		a.desk.See(append(of.Left, of.Right...)[s.At].Of)
	case paint.OpenChosen:
		if a.desk.Page().Body.View == application.OneRegion {
			a.desk.See(a.desk.TheRegion().Chosen.Of)
		} else {
			a.desk.See(a.desk.TheBody().Chosen.Of)
		}
	case paint.OpenOfRegion:
		a.desk.See(a.desk.TheRegion().Some[s.At])
	case paint.OpenListed:
		a.desk.See(a.bodyListing().Of[s.At])
	case paint.SeeHuman:
		a.desk.SeeVisibleHuman()
	case paint.SeeQuiz:
		a.desk.SeeQuiz()
	case paint.QuizFor:
		a.desk.QuizFor(s.At)
	case paint.TouchQuiz:
		view := a.desk.TheQuiz().Figure.View
		a.desk.TouchQuiz(p.PartAt(view, s.Box, at, a.desk.Named(view)))
	case paint.ShowAsked:
		a.desk.ShowAsked()
	case paint.AskAnother:
		a.desk.AskAnother()
	case paint.OpenAsked:
		a.desk.See(a.desk.TheQuiz().Chosen.Of)
	case paint.LeaveQuiz:
		a.desk.Show(application.Body)
	case paint.LeaveList:
		if listing == ofRegions {
			a.desk.Show(application.Body)
		}
	}
	a.view = view{}
	switch s.Act {
	case paint.ListBody:
		a.view.body.lists = ofPicture
	case paint.ListRegions:
		a.view.body.lists = ofRegions
	}
}
