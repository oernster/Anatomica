package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"anatomica/internal/application"
	"anatomica/internal/ui/paint"
)

// laboratoryPainter draws the pages of the experiments.
type laboratoryPainter interface {
	Laboratory(h worded.Head, of application.LaboratoryPage) atlas.Drawn
	Experiment(h worded.Head, of application.ExperimentPage) atlas.Drawn
	Hounsfield(h worded.Head, of application.HounsfieldPage) atlas.Drawn
}

func (a *pages) laboratory(p Painter, _ string) atlas.Drawn {
	switch a.desk.Page().Laboratory.View {
	case application.AllExperiments:
		return p.Laboratory(a.desk.Head(), a.desk.TheLaboratory())
	case application.HounsfieldChart:
		return p.Hounsfield(a.desk.Head(), a.desk.TheHounsfield())
	}
	return p.Experiment(a.desk.Head(), a.desk.TheExperiment())
}

// laboratoryTap answers a tap on one of them.
func (a *pages) laboratoryTap(_ Painter, s atlas.Spot, _ image.Point) {
	switch s.Act {
	case paint.SeeExperiment:
		a.desk.SeeExperiment(application.LaboratoryView(s.At))
	case paint.StepLess:
		a.desk.Change(application.Knob(s.At), -1)
	case paint.StepMore:
		a.desk.Change(application.Knob(s.At), 1)
	case paint.ResetExperiment:
		a.desk.ResetExperiment()
	case paint.SeeCT:
		a.desk.SeeCT()
	}
}
