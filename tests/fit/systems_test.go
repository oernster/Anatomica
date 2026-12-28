package fit

import (
	"testing"

	"remarkablepro-common/ui/atlas"

	"anatomica/internal/application"
)

// FR-035, FR-036, FR-046: all the systems and each of them hold their words; every one has a picture.
func TestTheSystemsFit(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Systems)
		of := r.TheSystems()
		for _, tile := range of.Tiles {
			if tile.Shown.Nothing() {
				t.Errorf("%s has no picture", tile.Name)
			}
		}
		r.Boxes("the systems", r.p.Systems(r.Head(), of))
		r.Fits("the systems", r.p.Systems(r.Head(), of))
		for i, tile := range of.Tiles {
			r.SeeSystemAt(i)
			page := r.p.System(r.Head(), r.TheSystem(), "")
			r.Boxes(tile.Name, page)
			r.Fits(tile.Name, page)
		}
	})
}

// FR-037, FR-039: every page of the lists: all of them, those of each system, those of each region and
// those in no system.
func TestTheListsOfStructuresFit(t *testing.T) {
	over(t, func(r rig) {
		pages := func(what string) {
			r.EachPage(what, func(page int) atlas.Drawn { return r.p.Structures(r.Head(), r.TheStructures(), page) })
		}
		r.SeeUnplaced()
		pages("in no system")
		r.SeeChosenStructures()
		pages("all of them")
		for i, s := range r.Body.Systems.All() {
			r.SeeSystemAt(i)
			r.SeeAllOfIt()
			pages(s.Name)
		}
		r.ClearStructureChoices()
		for i, region := range r.Body.Regions.All() {
			r.ChooseStructures(application.ByRegion, i)
			pages(region.Name)
		}
	})
}

// FR-101: every page of how bodies differ, all of them and those of each sort.
func TestHowBodiesDifferFits(t *testing.T) {
	over(t, func(r rig) {
		r.SeeHowTheyDiffer()
		for i, sort := range r.HowTheyDiffer().Sorts {
			r.ChooseSort(i)
			r.EachPage(sort.Name, func(page int) atlas.Drawn {
				d := r.p.HowTheyDiffer(r.Head(), r.HowTheyDiffer(), page)
				r.Boxes(sort.Name, d)
				return d
			})
		}
	})
}

// FR-039, FR-040: the page of the choices with each of them taken alone, with all of them and with
// none that fits.
func TestTheChoicesFit(t *testing.T) {
	over(t, func(r rig) {
		r.StartChoosingStructures()
		fits := func(what string) { r.Fits(what, r.p.ChooseStructures(r.Head(), r.TheStructureChoices())) }
		fits("nothing chosen")
		for of, options := range r.TheStructureChoices().Of {
			for i, o := range options {
				r.ChooseStructures(application.ChoiceOf(of), i)
				fits(o.Name)
				r.ClearStructureChoices()
			}
			for i := range options {
				r.ChooseStructures(application.ChoiceOf(of), i)
			}
			fits("all under " + application.ChoiceHeadings[of])
		}
		r.ClearStructureChoices()
		r.ChooseStructures(application.BySystem, r.Body.Systems.Place("urinary"))
		r.ChooseStructures(application.ByRegion, r.Body.Regions.Place("upper-limb"))
		fits("none that fits")
		r.SeeChosenStructures()
		r.Fits("a list of none", r.p.Structures(r.Head(), r.TheStructures(), 0))
	})
}
