package fit

import (
	"testing"

	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"

	"anatomica/internal/domain/things"
	"anatomica/internal/ui/paint"
)

// The words of the ways of seeing, of each way and of each word of anatomists fit their places, in
// letters the font has (FR-080, FR-081, FR-014).
func TestSeeingFits(t *testing.T) {
	over(t, func(r rig) {
		r.SeeWays()
		d := r.p.Seeing(r.Head(), r.TheSeeing())
		r.Boxes("seeing", d)
		r.Fits("seeing", d)
		for _, w := range r.Seeing.All() {
			r.See(things.Ref{Kind: things.Way, ID: w.ID})
			of := r.TheWay()
			for _, s := range of.Says {
				r.Letters(w.ID, s.Tells+s.Words)
			}
			d := r.p.Method(r.Head(), of)
			r.Boxes(w.ID, d)
			r.Fits(w.ID, d)
		}
		for i, term := range r.Seeing.Terms.All() {
			r.See(things.Ref{Kind: things.Term, ID: term.ID})
			d := r.p.Term(r.Head(), r.TheTerm(), atlaskit.Coming[i%len(atlaskit.Coming)])
			r.Boxes(term.ID, d)
			r.Fits(term.ID, d)
		}
		r.SeeTerms()
		rows := r.turned("the words", paint.OpenTerm, func(page int) atlas.Drawn { return r.p.Terms(r.Head(), r.TheTerms(), page) })
		r.once("the words", rows, len(r.Seeing.Terms.All()))
	})
}
