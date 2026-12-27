package fit

import (
	"testing"

	ui "remarkablepro-common/ui/atlas"

	"anatomica/internal/application"
	"anatomica/internal/domain/things"
)

// FR-070, FR-072: every page of the list fits its places, for each part of the world to choose by,
// as do those parts.
func TestPeopleFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.People)
		for i := range r.Homes() {
			r.ChooseHome(i)
			of := r.ThePeople()
			for _, p := range of.Tiles {
				r.Letters(p.ID, p.Name+p.Role+p.Dates)
			}
			for page := range len(of.Tiles)/len(r.p.Geometry().People.Cards) + 1 {
				r.Boxes("the people", r.p.People(r.Head(), of, page))
			}
			r.EachPage("the people", func(page int) ui.Drawn { return r.p.People(r.Head(), of, page) })
			r.Fits("where they are from", r.p.Homes(r.Head(), r.Homes()))
		}
	})
}

// FR-071, FR-072: the page of every person fits its places with whatever comes of asking for the
// article.
func TestEveryPersonFits(t *testing.T) {
	const parts = 2
	parted(t, parts, func(r rig, part int) {
		for i, p := range r.People.All() {
			if i%parts != part {
				continue
			}
			r.See(things.Ref{Kind: things.Person, ID: p.ID})
			of := r.ThePerson()
			r.letters(p.ID, of.Told, append(names(of.Ways, of.Moments), of.Caption)...)
			r.whole(p.ID, func(says string) ui.Drawn { return r.p.Person(r.Head(), r.ThePerson(), says) })
		}
	})
}
