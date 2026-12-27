package fit

import (
	"fmt"
	"testing"

	"anatomica/internal/application"
)

// The words of the experiments' cards and of the chart fit their places (FR-085, FR-096).
func TestLaboratoryFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Laboratory)
		d := r.p.Laboratory(r.Head(), r.TheLaboratory())
		r.Boxes("laboratory", d)
		r.Fits("laboratory", d)
		r.SeeHounsfield()
		d = r.p.Hounsfield(r.Head(), r.TheHounsfield())
		r.Boxes("the chart", d)
		r.Fits("the chart", d)
	})
}

// far is more taps than any dial has, so that a setting stands at its limit.
const far = 1000

// bench holds the page of an experiment to its place as it is set now.
func (r rig) bench() {
	of := r.TheExperiment()
	what := r.Head().Title
	for _, s := range of.Settings {
		what += fmt.Sprint(", ", s.Label, " ", s.Value)
	}
	d := r.p.Experiment(r.Head(), of)
	r.Boxes(what, d)
	r.Fits(what, d)
}

// FR-086, FR-087: at every mix of the least, the first and the most of its settings an experiment
// fits its page, with all that its drawing and its chart say.
func TestEveryExperimentFitsAtItsLimits(t *testing.T) {
	const parts, states = 6, 3
	parted(t, parts, func(r rig, part int) {
		at := 0
		for _, v := range application.Benches {
			r.SeeExperiment(v)
			settings, all := r.TheExperiment().Settings, 1
			for range settings {
				all *= states
			}
			for n := range all {
				if at++; at%parts != part {
					continue
				}
				r.ResetExperiment()
				for i, left := 0, n; i < len(settings); i, left = i+1, left/states {
					for range far * min(left%states, 1) {
						r.Change(settings[i].Knob, 2*(left%states)-states)
					}
				}
				r.bench()
			}
		}
	})
}

// FR-086: at every step of each of its settings, the others as they start, it fits as well.
func TestEveryStepFits(t *testing.T) {
	const parts = 8
	parted(t, parts, func(r rig, part int) {
		at := 0
		for _, v := range application.Benches {
			r.SeeExperiment(v)
			for i, s := range r.TheExperiment().Settings {
				if at++; at%parts != part {
					continue
				}
				r.ResetExperiment()
				for range far {
					r.Change(s.Knob, -1)
				}
				for {
					r.bench()
					if !r.TheExperiment().Settings[i].More {
						break
					}
					r.Change(s.Knob, 1)
				}
			}
		}
	})
}
