package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"anatomica/internal/application"
	"anatomica/internal/ui/paint"
	"anatomica/testkit"
)

func (p drawn) People(h worded.Head, of application.PeoplePage, page int) atlas.Drawn {
	return p.Said(p.Painter.People(h, of, page), "people: %d of %s", len(of.Tiles), h.Title)
}

func (p drawn) Homes(h worded.Head, of []worded.Option) atlas.Drawn {
	return p.Said(p.Painter.Homes(h, of), "homes: %d", len(of))
}

func (p drawn) Person(h worded.Head, of application.PersonPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Person(h, of, says), "person %s", h.Title)
}

// FR-001, FR-008: one of the pages of the people opens, turns with the tablet and leads back to the front page.
func TestPeopleOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.People)
	r.Sees("people: 48")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("people: 48")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-070: the parts of the world to choose from open over the list, lead back to it and list the
// people of the one chosen.
func TestChoosingWhereTheyAreFrom(t *testing.T) {
	t.Parallel()
	r := opened(t, application.People)
	r.Sees("people: 48")
	r.Does(paint.ChoosePlace, 0)
	r.Sees("homes: 8")
	r.Does(paint.LeavePlaces, 0)
	r.Sees("people: 48")
	r.Does(paint.ChoosePlace, 0)
	r.Sees("homes: 8")
	r.Does(paint.PickPlace, 1)
	r.Sees("people: 30 of People: Europe")
	r.Does(paint.SeePerson, 0)
	r.Sees("person Alcmaeon of Croton")
}

// FR-071: Vesalius leads to his moments, to the plates of his book and to the systems they show.
func TestTheWaysFromAPerson(t *testing.T) {
	t.Parallel()
	vesalius := application.Page{Subject: application.People, People: application.PeopleAt{View: application.OnePerson, Person: "vesalius"}}
	muscles := testkit.Sources().Plates.Place("vesalius-muscles")
	for _, c := range []struct {
		act  atlas.Act
		at   int
		sees string
	}{
		{paint.PersonMoment, 1, "moment On the Fabric of the Human Body"}, {paint.PersonPlate, muscles, "plates: one, Muscles"},
		{paint.PersonWay, 0, "system: Muscular system"}, {atlas.Go, atlas.NavFirst, "people: 48"},
	} {
		r := over(t, vesalius)
		r.Sees("person Andreas Vesalius")
		r.Does(c.act, c.at)
		r.Sees(c.sees)
	}
}
