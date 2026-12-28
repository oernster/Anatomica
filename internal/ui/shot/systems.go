package shot

import (
	"anatomica/internal/application"
	"anatomica/internal/domain/things"
	"anatomica/internal/ui/paint"
)

// systemsShots are the pages of the systems and the lists of structures.
func systemsShots(add adds, p *paint.Painter, d *application.Desk) {
	d.Show(application.Systems)
	add("systems", p.Systems(d.Head(), d.TheSystems()))
	d.See(things.Ref{Kind: things.System, ID: "cardiovascular"})
	add("system", p.System(d.Head(), d.TheSystem(), ""))
	d.See(things.Ref{Kind: things.System, ID: "skeletal"})
	d.SeeAllOfIt()
	add("structures", p.Structures(d.Head(), d.TheStructures(), 0))
	d.ClearStructureChoices()
	d.StartChoosingStructures()
	d.ChooseStructures(application.BySystem, d.Body.Systems.Place("muscular"))
	d.ChooseStructures(application.ByRegion, d.Body.Regions.Place("upper-limb"))
	add("structures-choose", p.ChooseStructures(d.Head(), d.TheStructureChoices()))
	d.ClearStructureChoices()
	d.SeeHowTheyDiffer()
	add("differ", p.HowTheyDiffer(d.Head(), d.HowTheyDiffer(), 0))
}
