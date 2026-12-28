package shot

import (
	"strings"

	"anatomica/internal/application"
	"anatomica/internal/ui/paint"
)

// laboratoryShots are the pages of the experiments.
func laboratoryShots(add adds, p *paint.Painter, d *application.Desk) {
	d.Show(application.Laboratory)
	add("laboratory", p.Laboratory(d.Head(), d.TheLaboratory()))
	for _, v := range application.Benches {
		d.SeeExperiment(v)
		add(strings.ToLower(v.Name()), p.Experiment(d.Head(), d.TheExperiment()))
	}
	d.SeeExperiment(application.BindingBench)
	for range application.Places { // to the least pressure, where the formula tells nothing
		d.Change(application.GasKnob, -1)
	}
	add("binding-untold", p.Experiment(d.Head(), d.TheExperiment()))
	d.ResetExperiment()
	d.SeeExperiment(application.MembraneBench)
	for range application.Places { // less outside than inside, so that all turns round
		d.Change(application.OutsideKnob, -1)
		d.Change(application.InsideKnob, 1)
	}
	add("membrane-less", p.Experiment(d.Head(), d.TheExperiment()))
	d.ResetExperiment()
	d.SeeHounsfield()
	add("hounsfield", p.Hounsfield(d.Head(), d.TheHounsfield()))
}
