package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"anatomica/internal/application"
	"anatomica/internal/ui/paint"
)

func (p drawn) Structure(h worded.Head, of application.StructurePage, says string) atlas.Drawn {
	return p.Said(p.Painter.Structure(h, of, says), "structure: %s, picture %d, says %q", h.Title, of.Now, says)
}

func (p drawn) StructureHeld(h worded.Head, of []worded.Group, page int) atlas.Drawn {
	return p.Said(p.Painter.StructureHeld(h, of, page), "held: %s, %d groups", h.Title, len(of))
}

func (p drawn) Inside(h worded.Head, of application.InsidePage) atlas.Drawn {
	return p.Said(p.Painter.Inside(h, of), "inside: %s", h.Title)
}

func (p drawn) CompareStructures(h worded.Head, of application.BesidePage, asks application.BesideAsks) atlas.Drawn {
	names := ""
	for _, s := range of.Of {
		names += s.Name + ";"
	}
	return p.Said(p.Painter.CompareStructures(h, of, asks), "beside: %s asks %d, %s", names, asks, of.Turn)
}

func (p drawn) PickStructure(h worded.Head, of application.PickStructurePage, page int) atlas.Drawn {
	return p.Said(p.Painter.PickStructure(h, of, page), "pick: %s page %d", of.Question, page)
}

// structure is the page of one, as a bookmark keeps it.
func structure(id string) application.Page {
	return application.Page{Subject: application.Systems, Systems: application.SystemsAt{View: application.OneStructure, Structure: id}}
}

// FR-001, FR-008: the structure of the day opens, turns with the tablet, leads to the next one and
// back to the front page.
func TestTheStructureOfTheDay(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Front)
	r.Does(paint.SeeDay, 0)
	r.Sees("structure: ")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("structure: ")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-041, FR-043: from the heart to its other picture, a part, all of its parts, what it leads to,
// itself cut open and how it works.
func TestTheWaysOfTheHeart(t *testing.T) {
	t.Parallel()
	r := over(t, structure("heart"))
	back := func() {
		t.Helper()
		r.Does(atlas.Go, atlas.NavContents)
		r.Sees("front")
		r.Does(atlas.Go, atlas.NavBookmarks)
		r.Sees("bookmarks 1")
		r.Does(atlas.Bookmark, 0)
		r.Sees("structure: Heart")
	}
	r.Sees("structure: Heart, picture 0")
	r.Does(paint.SeeStructurePart, 0)
	r.Sees("structure: Right atrium")
	back()
	r.Does(paint.SeeStructureParts, 0)
	r.Sees("structures: Heart, 18 of them", "The parts of: Heart.")
	r.Does(paint.SeeStructureWhole, 0)
	r.Sees("structure: Heart")
	r.Does(paint.SeeStructureLead, 0)
	r.Sees("processes: ")
	back()
	r.Does(paint.SeeStructureInside, 0)
	r.Sees("inside: The heart cut open")
	r.Does(paint.SeeStructureWhole, 0)
	r.Sees("structure: Heart")
	r.Does(paint.SeeStructureInside, 0)
	r.Sees("inside: The heart cut open")
	r.Does(paint.SeeStructureProcess, 0)
	r.Sees("processes: ")
}

// FR-032, FR-041, FR-042: another picture of a muscle, where its body is from and every fact of a
// structure with too many for its page.
func TestThePicturesAndTheFacts(t *testing.T) {
	t.Parallel()
	r := over(t, structure("biceps-brachii"))
	r.Sees("structure: Biceps brachii, picture 0")
	r.Does(paint.SeeStructurePicture, 1)
	r.Sees("structure: Biceps brachii, picture 1")
	r.Does(paint.SeeOrigin, 0)
	r.Sees("body: ")
	r = over(t, structure("aorta"))
	r.Sees("structure: Aorta")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("structure: Aorta")
	r.Does(paint.SeeStructureFacts, 0)
	r.Sees("held: Aorta, 2 groups")
	r.Does(paint.SeeStructureWhole, 0)
	r.Sees("structure: Aorta")
}

// FR-044, FR-045: one is picked, another added, one changed, one taken out; the question asked is
// taken back by its own button; they turn; one of them leads to its page.
func TestTheWaysSideBySide(t *testing.T) {
	t.Parallel()
	r := over(t, structure("femur"))
	r.Sees("structure: Femur")
	r.Does(paint.CompareStructure, 0)
	r.Sees("pick: Which is to stand beside: Femur? page -1")
	r.Does(atlas.Turn, 6)
	r.Sees("pick: ", "page 6")
	first := func() int {
		t.Helper()
		at, ok := r.Places.Page.First(paint.PickedStructure)
		if !ok {
			t.Fatal("nothing to pick")
		}
		return at
	}
	r.Does(paint.PickedStructure, first())
	r.Sees("beside: Femur;", "asks 0")
	r.Does(paint.AddStructure, 2)
	r.Sees("pick: ")
	r.Does(paint.KeepStructures, 0)
	r.Sees("beside: Femur;", "asks 0")
	r.Does(paint.AskWhichGoes, 0)
	r.Sees("beside: Femur;", "asks 2")
	r.Does(paint.AskWhichGoes, 0)
	r.Sees("beside: Femur;", "asks 0")
	r.Does(paint.AskWhichChanges, 0)
	r.Sees("beside: Femur;", "asks 1")
	r.Does(paint.ChangeStructure, 1)
	r.Sees("pick: ")
	r.Does(paint.PickedStructure, first())
	r.Sees("beside: Femur;", "asks 0, From the back")
	r.Does(paint.TurnStructures, 0)
	r.Sees("beside: Femur;", "asks 0, From the front")
	r.Does(paint.SeeStructureBeside, 0)
	r.Sees("structure: Femur")
	r.Does(paint.CompareStructure, 0)
	r.Sees("beside: Femur;")
	r.Does(paint.AskWhichGoes, 0)
	r.Sees("beside: Femur;", "asks 2")
	r.Does(paint.TakeOutStructure, 1)
	r.Sees("structure: Femur")
}
