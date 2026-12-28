package application_test

import (
	"slices"

	. "anatomica/internal/application"
	"anatomica/internal/domain/body"
	"anatomica/internal/domain/tissues"
	"anatomica/testkit"
)

// Altered is a copy of what is built in, for a case the data does not hold.
type Altered struct {
	structures  []body.Structure
	systems     []body.System
	regions     []body.Region
	views       []body.View
	micrographs []tissues.Micrograph
}

func (a *Altered) structure(id string) *body.Structure {
	return &a.structures[slices.IndexFunc(a.structures, func(s body.Structure) bool { return s.ID == id })]
}

func (a *Altered) system(id string) int {
	return slices.IndexFunc(a.systems, func(s body.System) bool { return s.ID == id })
}

// altered is the desk over such a copy.
func altered(change func(*Altered)) desk {
	d := opened()
	from := testkit.Sources()
	of := Altered{slices.Clone(from.Body.All()), slices.Clone(from.Body.Systems.All()), slices.Clone(from.Body.Regions.All()), slices.Clone(from.Body.Views.All()), slices.Clone(from.Tissues.Micrographs.All())}
	change(&of)
	from.Body = body.New(of.structures, of.systems, of.regions, of.views, from.Body.Differing(""), from.Body.Asks())
	from.Tissues = tissues.New(from.Tissues.All(), of.micrographs, from.Tissues.Steps)
	d.Desk = Open(from, d.own.Kept(), d.kept, d.books, d.log)
	return d
}
