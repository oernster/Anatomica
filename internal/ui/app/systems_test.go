package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"anatomica/internal/application"
	"anatomica/internal/ui/paint"
)

func (p drawn) Systems(h worded.Head, of application.SystemsPage) atlas.Drawn {
	return p.Said(p.Painter.Systems(h, of), "systems: %d", len(of.Tiles))
}

func (p drawn) System(h worded.Head, of application.SystemPage, says string) atlas.Drawn {
	return p.Said(p.Painter.System(h, of, says), "system: %s, %s, says %q", h.Title, of.Title, says)
}

func (p drawn) Structures(h worded.Head, of application.StructuresPage, page int) atlas.Drawn {
	return p.Said(p.Painter.Structures(h, of, page), "structures: %s, %d of them, page %d. %s%s", h.Title, len(of.Of), page, of.Said, of.None)
}

func (p drawn) ChooseStructures(h worded.Head, of application.ChooseStructuresPage) atlas.Drawn {
	return p.Said(p.Painter.ChooseStructures(h, of), "choose: %s", of.Show)
}

func (p drawn) HowTheyDiffer(h worded.Head, of application.DifferPage, page int) atlas.Drawn {
	return p.Said(p.Painter.HowTheyDiffer(h, of, page), "differ: %d of them from %d, page %d", len(of.Of), of.First, page)
}

// FR-101: the list of how bodies differ opens from the systems, from the page of the bodies shown and
// from a structure; it has the one last looked at; a sort is chosen from it.
func TestTheWaysToHowBodiesDiffer(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Systems)
	r.Sees("systems: 12")
	r.Does(paint.SeeHowBodiesDiffer, 0)
	r.Sees("differ: 41 of them from 0")
	r.Does(atlas.Turn, 1)
	r.Sees("differ: 41 of them", "page 1")
	r.Does(paint.ChooseDiffering, 2)
	r.Sees("differ: 10 of them", "page 0")
	r.Does(atlas.Turn, 1)
	r.Sees("differ: 10 of them", "page 1")
	r.Does(paint.SeeDiffering, 7)
	r.Sees("structure: ")
	r.Does(paint.SeeHowBodiesDiffer, 0)
	r.Sees("differ: 10 of them from 7, page -1")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("systems: 12")
}

// FR-001, FR-008, FR-035, FR-036: the systems open, turn with the tablet and lead to one, then to
// its list and to a structure; the way back goes to the first page of the subject.
func TestTheWaysOfTheSystems(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Systems)
	r.Sees("systems: 12")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("systems: 12")
	r.Does(paint.SeeSystem, 2)
	r.Sees("system: Cardiovascular system", "Its 65 structures")
	r.Screen.Turn(t, surface.Portrait)
	r.Sees("system: Cardiovascular system")
	r.Does(paint.SeeSystemList, 0)
	r.Sees("structures: Cardiovascular system, 65 of them", "page 0")
	r.Does(atlas.Turn, 1)
	r.Sees("structures: Cardiovascular system", "page 1")
	r.Does(paint.SeeListedStructure, 26)
	r.Sees("structure: ")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("structures: Cardiovascular system", "page -1")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-036: a structure and a process of a system are a tap away.
func TestWhatASystemLeadsTo(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Systems)
	r.Sees("systems: 12")
	r.Does(paint.SeeSystem, 2)
	r.Sees("system: Cardiovascular system")
	r.Does(paint.SeeSystemStructure, 0)
	r.Sees("structure: Heart")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
	r.Does(atlas.Open, 1)
	r.Sees("systems: 12")
	r.Does(paint.SeeSystem, 2)
	r.Sees("system: Cardiovascular system")
	r.Does(paint.SeeSystemProcess, 0)
	r.Sees("processes: ")
}

// FR-037, FR-039, FR-040: the choices under each heading, what they leave, none at all, all cleared.
func TestChoosingStructures(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Systems)
	r.Sees("systems: 12")
	r.Does(paint.SeeUnplaced, 0)
	r.Sees("structures: In no system, 11 of them", "Two sources of names")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
	r.Does(atlas.Open, 1)
	r.Sees("systems: 12")
	r.Does(paint.ChooseAmongStructures, 0)
	r.Sees("choose: Show the 399 structures")
	r.Does(paint.ChooseSystem, 1)
	r.Sees("choose: Show the 45 structures")
	r.Does(paint.ChooseRegion, 5)
	r.Sees("choose: Show the 13 structures")
	r.Does(paint.ChoosePicture, 0)
	r.Sees("choose: Show the 12 structures")
	r.Does(paint.SeeChosenStructures, 0)
	r.Sees("structures: Structures, 12 of them", "Chosen: Muscular; Upper limb; In the models.")
	r.Does(paint.ChooseAmongStructures, 0)
	r.Sees("choose: Show the 12 structures")
	r.Does(paint.ClearStructureChoices, 0)
	r.Sees("choose: Show the 399 structures")
}
