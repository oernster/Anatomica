package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"

	"anatomica/internal/application"
	"anatomica/internal/ui/paint"
)

// peoplePainter draws the pages of the people.
type peoplePainter interface {
	People(h worded.Head, of application.PeoplePage, page int) atlas.Drawn
	Homes(h worded.Head, of []worded.Option) atlas.Drawn
	Person(h worded.Head, of application.PersonPage, says string) atlas.Drawn
}

// peopleView is what of those pages the desk does not keep: choosing says that the parts of the
// world to choose from stand in the place of the list.
type peopleView struct{ choosing bool }

func (a *pages) people(p Painter, says string) atlas.Drawn {
	switch {
	case a.desk.OnAPerson():
		return p.Person(a.desk.Head(), a.desk.ThePerson(), says)
	case a.view.people.choosing:
		return p.Homes(a.desk.Head(), a.desk.Homes())
	}
	return p.People(a.desk.Head(), a.desk.ThePeople(), a.view.page)
}

// peopleTap answers a tap on one of them.
func (a *pages) peopleTap(_ Painter, s atlas.Spot, _ image.Point) {
	a.Leave()
	switch s.Act {
	case paint.SeePerson:
		a.desk.SeePersonAt(s.At)
	case paint.ChoosePlace:
		a.view.people.choosing = true
	case paint.PickPlace:
		a.desk.ChooseHome(s.At)
	case paint.LeavePlaces:
		a.Turn(loop.LastLookedAt)
	case paint.PersonMoment:
		a.desk.ThePerson().Moments[s.At].See()
	case paint.PersonPlate:
		a.desk.SeePlateAt(s.At)
	case paint.PersonWay:
		a.desk.ThePerson().Ways[s.At].See()
	}
}
