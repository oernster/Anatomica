package shot

import (
	"anatomica/internal/application"
	"anatomica/internal/domain/things"
	"anatomica/internal/ui/paint"
)

// structureShots are the pages of one structure and of some side by side.
func structureShots(add adds, p *paint.Painter, d *application.Desk) {
	for _, of := range [...]struct{ name, id string }{{"structure-muscle", "biceps-brachii"}, {"structure-differs", "gastrocnemius"}, {"structure", "heart"}} {
		d.See(things.Ref{Kind: things.Structure, ID: of.id})
		add(of.name, p.Structure(d.Head(), d.TheStructure(), ""))
	}
	d.SeeInside()
	add("structure-inside", p.Inside(d.Head(), d.TheInside()))
	d.See(things.Ref{Kind: things.Structure, ID: "femur"})
	for _, id := range []string{"tibia", "humerus"} {
		d.PickBeside(len(d.TheBeside(application.BesideNothing).Of))
		d.PickedBeside(d.PickPlace(id))
	}
	add("structure-beside", p.CompareStructures(d.Head(), d.TheBeside(application.BesideNothing), application.BesideNothing))
}
