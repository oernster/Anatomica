package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"

	"anatomica/internal/application"
	"anatomica/internal/ui/paint"
)

// structurePainter draws the pages of one structure and of some side by side.
type structurePainter interface {
	Structure(h worded.Head, of application.StructurePage, says string) atlas.Drawn
	StructureHeld(h worded.Head, of []worded.Group, page int) atlas.Drawn
	Inside(h worded.Head, of application.InsidePage) atlas.Drawn
	CompareStructures(h worded.Head, of application.BesidePage, asks application.BesideAsks) atlas.Drawn
	PickStructure(h worded.Head, of application.PickStructurePage, page int) atlas.Drawn
}

// structureView is what of those pages the desk does not keep: what a tap on one of those side by
// side does.
type structureView struct{ asks application.BesideAsks }

func (a *pages) structure(p Painter, says string) atlas.Drawn {
	h := a.desk.Head()
	switch a.desk.Page().Systems.View {
	case application.CutOpen:
		return p.Inside(h, a.desk.TheInside())
	case application.SideBySide:
		return p.CompareStructures(h, a.desk.TheBeside(a.view.structure.asks), a.view.structure.asks)
	case application.PickStructure:
		return p.PickStructure(h, a.desk.ThePickBeside(), a.view.page)
	case application.StructureParts:
		return p.Structures(h, a.desk.TheStructures(), a.view.page)
	case application.StructureFacts:
		return p.StructureHeld(h, a.desk.StructureHeld(), a.view.page)
	}
	return p.Structure(h, a.desk.TheStructure(), says)
}

// structureTap answers a tap on one of them. A question that is asked is there until the next tap.
func (a *pages) structureTap(_ Painter, s atlas.Spot, _ image.Point) {
	asked := a.view.structure.asks
	a.view = view{}
	d := a.desk
	pick := func(place int) {
		d.PickBeside(place)
		a.view.page = loop.LastLookedAt
	}
	switch s.Act {
	case paint.SeeStructurePicture:
		d.SeePicture(s.At)
	case paint.SeeStructurePart:
		d.SeePartOfIt(s.At)
	case paint.SeeStructureParts:
		d.SeeItsParts()
	case paint.SeeStructureFacts:
		d.SeeItsFacts()
	case paint.SeeStructureLead:
		d.TheStructure().Leads[s.At].See()
	case paint.SeeStructureInside:
		d.SeeInside()
	case paint.SeeStructureWhole:
		d.SeeWhole()
	case paint.SeeStructureProcess:
		d.SeeItsProcess()
	case paint.CompareStructure:
		d.StartBeside()
		a.view.page = loop.LastLookedAt
	case paint.SeeStructureBeside:
		d.SeeBeside(s.At)
	case paint.AskWhichChanges:
		a.ask(asked, application.BesideWhichChanges)
	case paint.AskWhichGoes:
		a.ask(asked, application.BesideWhichGoes)
	case paint.ChangeStructure, paint.AddStructure:
		pick(s.At)
	case paint.TakeOutStructure:
		d.TakeOutBeside(s.At)
	case paint.TurnStructures:
		d.TurnBeside()
	case paint.PickedStructure:
		d.PickedBeside(s.At)
	case paint.KeepStructures:
		d.BackToBeside()
	}
}

// ask puts a question about those side by side; the button of the one asked takes it back.
func (a *pages) ask(asked, asks application.BesideAsks) {
	if asked != asks {
		a.view.structure.asks = asks
	}
}
