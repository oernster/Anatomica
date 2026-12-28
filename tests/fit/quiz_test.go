package fit

import (
	"slices"
	"testing"

	"remarkablepro-common/ui/atlas"

	"anatomica/internal/application"
	"anatomica/internal/ui/paint"
)

// FR-103, FR-104: whatever a quiz asks for, the question, the right answer, each other part touched
// with the longest name and the part shown all fit.
func TestTheQuizFits(t *testing.T) {
	const parts = 8
	parted(t, parts, func(r rig, part int) {
		p := r.real()
		all := r.Body.Asks()
		for i := part; i < len(all); i += parts {
			r.own.Picks = i
			r.SeeQuiz()
			for tries := 0; tries < len(all) && r.TheQuiz().Chosen.Of.ID != all[i].Structure; tries++ {
				r.AskAnother() // the one before is left out of the count
			}
			of := r.TheQuiz()
			if of.Chosen.Of.ID != all[i].Structure {
				r.Errorf("%s is never asked for", all[i].Structure)
			}
			what := of.Chosen.Name + " asked for"
			d := p.Quiz(r.Head(), of)
			r.holds(what, d)
			r.way(what, d, paint.TouchQuiz)
			v := r.Body.Views.One(of.Figure.View)
			mine := v.Holding(of.Chosen.Of.ID)
			longest, name := 0, ""
			for n, one := range v.Parts {
				if len(one.Name) > len(name) && !slices.Contains(mine, n+1) {
					longest, name = n+1, one.Name
				}
			}
			for state, touch := range map[application.QuizState]func(){
				application.Right: func() { r.TouchQuiz(mine[0]) }, application.Missed: func() { r.TouchQuiz(longest) }, application.Handed: r.ShowAsked,
			} {
				touch()
				of := r.TheQuiz()
				if of.State != state {
					r.Errorf("%s: %d, not %d", what, of.State, state)
				}
				d := p.Quiz(r.Head(), of)
				r.holds(what+", answered", d)
				for _, act := range []atlas.Act{paint.OpenAsked, paint.AskAnother, paint.LeaveQuiz} {
					r.way(what+", answered", d, act)
				}
			}
		}
	})
}
