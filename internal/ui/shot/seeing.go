package shot

import (
	"anatomica/internal/application"
	"anatomica/internal/domain/things"
	"anatomica/internal/ui/paint"
)

// sampleTerm is the word whose page is drawn.
const sampleTerm = "proximal-and-distal"

// seeingShots are the pages of the ways of seeing and of their words.
func seeingShots(add adds, p *paint.Painter, d *application.Desk) {
	d.SeeWays()
	add("seeing", p.Seeing(d.Head(), d.TheSeeing()))
	for _, c := range d.TheSeeing().Cards {
		d.See(things.Ref{Kind: things.Way, ID: c.ID})
		add("way-"+c.ID, p.Method(d.Head(), d.TheWay()))
	}
	d.See(things.Ref{Kind: things.Term, ID: sampleTerm})
	add("term", p.Term(d.Head(), d.TheTerm(), ""))
	d.SeeTerms()
	add("terms", p.Terms(d.Head(), d.TheTerms(), 0))
}
