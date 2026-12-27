package shot

import (
	"remarkablepro-common/ui/atlas/loop"

	"anatomica/internal/application"
	"anatomica/internal/domain/things"
	"anatomica/internal/ui/paint"
)

// peopleShots are the pages of the people: Andreas Vesalius, the page of the list with Galen, the
// parts of the world to choose by and somebody of whom no portrait is held.
func peopleShots(add adds, p *paint.Painter, d *application.Desk) {
	d.See(things.Ref{Kind: things.Person, ID: "vesalius"})
	add("person", p.Person(d.Head(), d.ThePerson(), ""))
	d.See(things.Ref{Kind: things.Person, ID: "ibn-al-nafis"})
	add("person-unpictured", p.Person(d.Head(), d.ThePerson(), ""))
	d.See(things.Ref{Kind: things.Person, ID: "galen"})
	d.First()
	add("people", p.People(d.Head(), d.ThePeople(), loop.LastLookedAt))
	add("people-places", p.Homes(d.Head(), d.Homes()))
}
