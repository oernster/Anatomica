package fit

import (
	"fmt"
	"testing"

	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/atlas"

	"anatomica/internal/application"
	"anatomica/internal/domain/things"
	"anatomica/internal/infrastructure/packed"
	"anatomica/internal/ui/paint"
)

// inParts is how many parts the work on every structure is cut into.
const inParts = 6

// FR-005, FR-031, FR-033, FR-041, FR-042, FR-043, FR-046: the page of every structure with each of its
// pictures, everything held of it, its parts in a list and it cut open.
func TestEveryStructureFits(t *testing.T) {
	parted(t, inParts, func(r rig, part int) {
		for i, s := range r.Body.All() {
			if i%inParts != part {
				continue
			}
			r.See(things.Ref{Kind: things.Structure, ID: s.ID})
			of := r.TheStructure()
			for k := range max(1, len(of.Pictures)) {
				r.SeePicture(k)
				page := r.p.Structure(r.Head(), r.TheStructure(), "")
				r.Boxes(s.ID, page)
				r.Fits(fmt.Sprintf("%s, picture %d", s.ID, k), page)
			}
			if len(of.Parts) > 0 {
				r.SeeItsParts()
				r.EachPage("the parts of "+s.ID, func(page int) atlas.Drawn { return r.p.Structures(r.Head(), r.TheStructures(), page) })
			}
			r.SeeItsFacts()
			r.EachPage("what is held of "+s.ID, func(page int) atlas.Drawn { return r.p.StructureHeld(r.Head(), r.StructureHeld(), page) })
			if of.Cut {
				r.SeeInside()
				page := r.p.Inside(r.Head(), r.TheInside())
				r.Boxes(s.ID+" cut open", page)
				r.Fits(s.ID+" cut open", page)
			}
		}
	})
}

// FR-044, FR-045: every structure that has others to stand beside is asked for one, then stands beside
// the first and the last of them, from the front and from the back.
func TestStructuresSideBySideFit(t *testing.T) {
	parted(t, inParts, func(r rig, part int) {
		for i, s := range r.Body.All() {
			r.See(things.Ref{Kind: things.Structure, ID: s.ID})
			if i%inParts != part || !r.TheStructure().Compares {
				continue
			}
			r.PickBeside(1)
			r.Fits("to pick beside "+s.ID, r.p.PickStructure(r.Head(), r.ThePickBeside(), -1))
			for _, first := range []bool{true, false} {
				place, most := 0, 0
				for _, g := range r.ThePickBeside().Groups {
					most += len(g.Of)
				}
				if !first {
					place = most - 1
				}
				if most == 0 {
					break
				}
				r.PickedBeside(place)
				for _, asks := range []application.BesideAsks{application.BesideNothing, application.BesideWhichChanges, application.BesideWhichGoes} {
					page := r.p.CompareStructures(r.Head(), r.TheBeside(asks), asks)
					r.Boxes("beside "+s.ID, page)
					r.Fits("beside "+s.ID, page)
				}
				r.TurnBeside()
				r.PickBeside(len(r.TheBeside(application.BesideNothing).Of))
			}
		}
	})
}

// FR-027, FR-041, FR-046: with the pictures as they are built in, every system and every structure is
// drawn with the names of its parts beside it; nothing is cut and no box is empty.
func TestTheRealPicturesFit(t *testing.T) {
	parted(t, inParts, func(r rig, part int) {
		log := faults{r.T}
		r.p = r.p.Showing(atlas.Pictures{Read: commonkit.Picture, Log: log}, paint.Models{Read: packed.View, Log: log})
		for i, s := range r.Body.All() {
			if i%inParts != part {
				continue
			}
			r.See(things.Ref{Kind: things.Structure, ID: s.ID})
			for k := range r.TheStructure().Pictures {
				r.SeePicture(k)
				page := r.p.Structure(r.Head(), r.TheStructure(), "")
				r.Boxes(s.ID, page)
				r.Fits(s.ID, page)
			}
		}
	})
}

// faults is a log on which nothing may be written.
type faults struct{ *testing.T }

func (f faults) Printf(format string, args ...any) { f.Errorf(format, args...) }
