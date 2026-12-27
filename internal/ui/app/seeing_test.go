package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"anatomica/internal/application"
	"anatomica/internal/ui/paint"
)

func (p drawn) Seeing(h worded.Head, of application.SeeingPage) atlas.Drawn {
	return p.Said(p.Painter.Seeing(h, of), "seeing: %d ways", len(of.Cards))
}

func (p drawn) Method(h worded.Head, of application.WayPage) atlas.Drawn {
	return p.Said(p.Painter.Method(h, of), "way %s", of.ID)
}

func (p drawn) Term(h worded.Head, of application.TermPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Term(h, of, says), "term %s, %d others", h.Title, len(of.Others))
}

func (p drawn) Terms(h worded.Head, of application.TermsListed, page int) atlas.Drawn {
	return p.Said(p.Painter.Terms(h, of, page), "terms: %d sorts, page %d", len(of.Groups), page)
}

// FR-001, FR-008, FR-080: the ways of seeing open from the subject's strip, turn with the tablet and
// lead back to the front page.
func TestSeeingOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Laboratory)
	r.Sees("laboratory: ")
	r.Does(paint.SeeWays, 0)
	r.Sees("seeing: 6 ways")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("seeing: 6 ways")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-081: a card opens its way, whose old photograph and other pages open in their turn.
func TestAWayLeadsOn(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Laboratory)
	r.Sees("laboratory: ")
	r.Does(paint.SeeWays, 0)
	r.Sees("seeing: ")
	r.Does(paint.SeeWay, 0)
	r.Sees("way x-ray")
	r.Does(paint.SeeWayLead, 1)
	r.Sees("experiment What a scanner measures")
	r = over(t, application.Page{Subject: application.Laboratory, Laboratory: application.LaboratoryAt{View: application.OneWay, Way: "x-ray"}})
	r.Sees("way x-ray")
	r.Does(paint.SeeOldPlate, 0)
	r.Sees("plates: ")
}

// A word of anatomists leads to others of its sort.
func TestATermLeadsOn(t *testing.T) {
	t.Parallel()
	r := over(t, application.Page{Subject: application.Laboratory, Laboratory: application.LaboratoryAt{View: application.OneTerm, Term: "proximal-and-distal"}})
	r.Sees("term Proximal and distal, 8 others")
	r.Does(paint.SeeOtherTerm, 0)
	r.Sees("term Rostral, 8 others")
	r.Does(paint.SeeTerms, 0)
	r.Sees("terms: 4 sorts, page ")
	r.Does(paint.OpenTerm, 0)
	r.Sees("term ")
}
