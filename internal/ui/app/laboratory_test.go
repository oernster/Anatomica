package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"anatomica/internal/application"
	"anatomica/internal/ui/paint"
)

func (p drawn) Laboratory(h worded.Head, of application.LaboratoryPage) atlas.Drawn {
	return p.Said(p.Painter.Laboratory(h, of), "laboratory: %d cards", len(of.Cards))
}

func (p drawn) Experiment(h worded.Head, of application.ExperimentPage) atlas.Drawn {
	return p.Said(p.Painter.Experiment(h, of), "experiment %s: %s, %s", h.Title, of.Settings[0].Value, of.Rows[0].Value)
}

func (p drawn) Hounsfield(h worded.Head, of application.HounsfieldPage) atlas.Drawn {
	return p.Said(p.Painter.Hounsfield(h, of), "hounsfield %s", of.Chart.Points[0].Says)
}

// FR-001, FR-008, FR-085: the experiments open from their cards, turn with the tablet and lead back
// to the front page.
func TestLaboratoryOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Laboratory)
	r.Sees("laboratory: 10 cards")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("laboratory: 10 cards")
	r.Does(paint.SeeExperiment, int(application.LeverBench))
	r.Sees("experiment ", "0.20 m, 2 N·m")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-086, FR-009: an arrow of a setting changes it with the result at once, Reset takes it back and
// the page left with a setting changed has it still.
func TestAnExperimentAnswers(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Laboratory)
	r.Sees("laboratory: ")
	r.Does(paint.SeeExperiment, int(application.TubeBench))
	r.Sees("0.50 mm, 0.012272 mL/s")
	r.Does(paint.StepMore, int(application.RadiusKnob))
	r.Sees("0.55 mm, 0.017967 mL/s")
	r.Does(paint.StepLess, int(application.RadiusKnob))
	r.Sees("0.50 mm, 0.012272 mL/s")
	r.Does(paint.StepLess, int(application.RadiusKnob))
	r.Sees("0.45 mm")
	r.Does(paint.SeeExperiment, int(application.LeverBench))
	r.Sees("0.20 m")
	r.Does(paint.SeeExperiment, int(application.TubeBench))
	r.Sees("0.45 mm")
	r.Does(paint.ResetExperiment, 0)
	r.Sees("0.50 mm")
}

// FR-096: the chart of one mixture opens from its card and leads to the way it is of.
func TestTheHounsfieldChartOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Laboratory)
	r.Sees("laboratory: ")
	r.Does(paint.SeeExperiment, int(application.HounsfieldChart))
	r.Sees("hounsfield 2,646 at 40 keV")
	r.Does(paint.SeeCT, 0)
	r.Sees("way ct")
}
