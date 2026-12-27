package application

import (
	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/cited"

	"anatomica/internal/domain/history"
	"anatomica/internal/domain/things"
)

// What stands on the page of a plate about whether it is right (FR-078).
const (
	NoLesson  = "An old plate is no lesson in anatomy"
	NoneSaid  = "No source held says that this one is wrong. That is not to say that it is right."
	wrongHead = "Known to be wrong now: "
)

// PlatePage is one plate (FR-076). Shows is what it shows in our own words; Lesson heads what is
// known to be wrong in it with Wrong, the sentences that say so and their sources. With none of
// those NoneSaid stands there. Reads says that there is an article.
type PlatePage struct {
	ID, Shows string
	Facts     []atlas.Row
	Told      []Passage
	Lesson    string
	Wrong     []Passage
	Ways      atlas.Ways
	Reads     bool
}

// OnAPlate reports whether the page is that of one.
func (d *Desk) OnAPlate() bool { return d.plate() != nil }

// ThePlate is the one last looked at.
func (d *Desk) ThePlate() PlatePage {
	p := d.Plates.One(d.page.Plates.Plate)
	of := PlatePage{ID: p.ID, Shows: p.Shows, Told: passages(p.Words), Lesson: NoLesson, Wrong: passages(wrongWords(p)), Reads: p.Article != ""}
	of.Facts = []atlas.Row{atlas.Plain("Maker", p.Maker), atlas.Plain("From", or(p.Work, NotKnown)), atlas.Plain("Year", or(p.Date, NotKnown)), atlas.Plain("Place", or(p.Place, NotKnown))}
	if p.Animal != "" {
		of.Facts = append(of.Facts, atlas.Plain("Animal", p.Animal))
	}
	if p.Writing != "" {
		of.Facts = append(of.Facts, atlas.Plain("Writing", p.Writing))
	}
	if len(p.Wrong) > 0 {
		of.Lesson = wrongHead + whatIsWrong(p)
	}
	var to []things.Ref
	if p.Person != "" {
		to = append(to, things.Ref{Kind: things.Person, ID: p.Person})
	}
	of.Ways = d.marked(append(to, p.Leads...))
	return of
}

// wrongWords are the sentences that say what is wrong with a plate.
func wrongWords(p *history.Plate) (out []cited.Words) {
	for _, w := range p.Wrong {
		out = append(out, w.Words)
	}
	return out
}
