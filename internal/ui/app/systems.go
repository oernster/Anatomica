package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"

	"anatomica/internal/application"
	"anatomica/internal/ui/paint"
)

// systemsPainter draws the pages of the systems and the lists of structures.
type systemsPainter interface {
	Systems(h worded.Head, of application.SystemsPage) atlas.Drawn
	System(h worded.Head, of application.SystemPage, says string) atlas.Drawn
	Structures(h worded.Head, of application.StructuresPage, page int) atlas.Drawn
	ChooseStructures(h worded.Head, of application.ChooseStructuresPage) atlas.Drawn
	HowTheyDiffer(h worded.Head, of application.DifferPage, page int) atlas.Drawn
}

func (a *pages) systems(p Painter, says string) atlas.Drawn {
	h := a.desk.Head()
	switch a.desk.Page().Systems.View {
	case application.OneSystem:
		return p.System(h, a.desk.TheSystem(), says)
	case application.InNoSystem, application.AllStructures:
		return p.Structures(h, a.desk.TheStructures(), a.view.page)
	case application.Choosing:
		return p.ChooseStructures(h, a.desk.TheStructureChoices())
	case application.HowBodiesDiffer:
		return p.HowTheyDiffer(h, a.desk.HowTheyDiffer(), a.view.page)
	}
	return p.Systems(h, a.desk.TheSystems())
}

// systemsTap answers a tap on one of them. Each leads to a page as it opens.
func (a *pages) systemsTap(_ Painter, s atlas.Spot, _ image.Point) {
	a.view = view{}
	d := a.desk
	switch s.Act {
	case paint.SeeSystem:
		d.SeeSystemAt(s.At)
	case paint.SeeSystemList:
		d.SeeAllOfIt()
	case paint.SeeSystemStructure:
		d.TheSystem().Structures[s.At].See()
	case paint.SeeSystemProcess:
		d.TheSystem().Processes[s.At].See()
	case paint.SeeUnplaced:
		d.SeeUnplaced()
	case paint.SeeListedStructure:
		d.SeeListed(s.At)
	case paint.ChooseAmongStructures:
		d.StartChoosingStructures()
	case paint.ChooseSystem:
		d.ChooseStructures(application.BySystem, s.At)
	case paint.ChooseRegion:
		d.ChooseStructures(application.ByRegion, s.At)
	case paint.ChoosePicture:
		d.ChooseStructures(application.ByPicture, s.At)
	case paint.ClearStructureChoices:
		d.ClearStructureChoices()
	case paint.SeeChosenStructures:
		d.SeeChosenStructures()
	case paint.SeeHowBodiesDiffer:
		d.SeeHowTheyDiffer()
		a.view.page = loop.LastLookedAt
	case paint.ChooseDiffering:
		d.ChooseSort(s.At)
	case paint.SeeDiffering:
		d.SeeDiffering(s.At)
	}
}
