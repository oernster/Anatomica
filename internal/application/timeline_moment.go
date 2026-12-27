package application

import (
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"

	"anatomica/internal/domain/history"
	"anatomica/internal/domain/things"
)

// Passage is whole sentences of one source; From names it.
type Passage struct{ Words, From string }

// passages are the words of a thing.
func passages(of []cited.Words) (out []Passage) {
	for _, w := range of {
		out = append(out, Passage{Words: strings.Join(w.Sentences, " "), From: credits.Source(w.From, "page")})
	}
	return out
}

// MomentFace is a picture on the page of something it is not a picture of: a plate or a portrait with
// its own name under it. Kind is what it is of; one with no Kind is none.
type MomentFace struct {
	things.Ref
	Caption string
}

// What the page of a moment says of it in the app's own words.
const (
	Disputed   = "The sources do not settle this"
	Mistaken   = "Now known to be wrong"
	LeadsTo    = "It leads to"
	SeeAlso    = "See also"
	CloseTo    = "Close to it in time"
	Imagined   = "imagined later"
	apartAfter = " (" + ApartInAList + ")"
)

// MomentPage is one moment (FR-067): its date as printed, what it is said to be, its words with
// their sources, what stands beside them and what it leads to. Marks are Disputed and Mistaken
// where they hold (FR-068); Near are the moments before and after it.
type MomentPage struct {
	Date       string
	Facts      []atlas.Row
	Marks      []string
	Told       []Passage
	Beside     MomentFace
	Ways, Near atlas.Ways
}

// OnAMoment, OnAPerson and OnAPlate report whether the page is that of one of them.
func (d *Desk) OnAMoment() bool { return d.moment() != nil }

// TheMoment is the one last looked at.
func (d *Desk) TheMoment() MomentPage {
	m := d.Moments.One(d.page.Timeline.Moment)
	of := MomentPage{
		Date: m.Date, Told: passages(m.Words), Beside: d.faceOf(m),
		Facts: []atlas.Row{atlas.Plain("Sort", m.Sort), atlas.Plain("Place", or(m.Place, NotKnown))},
	}
	for _, mark := range []struct {
		holds bool
		says  string
	}{{m.Contested, Disputed}, {m.Error, Mistaken}} {
		if mark.holds {
			of.Marks = append(of.Marks, mark.says)
		}
	}
	var to []things.Ref
	for _, id := range m.People {
		to = append(to, things.Ref{Kind: things.Person, ID: id})
	}
	of.Ways = d.marked(append(to, m.Leads...))
	at := d.Moments.Place(m.ID)
	for _, i := range []int{at - 1, at + 1} {
		if i >= 0 && i < len(d.Moments.All()) {
			of.Near = append(of.Near, d.dated(&d.Moments.All()[i]))
		}
	}
	return of
}

// faceOf is what may stand on the page of a moment: the first plate it leads to that is not kept
// apart, else the portrait of the first with a part in it of whom one is held.
func (d *Desk) faceOf(m *history.Moment) MomentFace {
	for _, to := range m.Leads {
		if to.Kind != things.Plate {
			continue
		}
		if p := d.Plates.One(to.ID); d.Shows(p.Apart, keyOf(to)) {
			return MomentFace{to, "Plate: " + strings.TrimSuffix(p.Shows, ".") + ". " + p.Maker + ", " + or(p.Date, YearNotKnown) + "."}
		}
	}
	for _, id := range m.People {
		if p := d.People.One(id); p.Portrait != nil {
			caption := p.Name
			if p.Portrait.Later {
				caption += ", " + Imagined
			}
			return MomentFace{things.Ref{Kind: things.Person, ID: id}, caption}
		}
	}
	return MomentFace{}
}

// besideCredit credits that picture.
func (d *Desk) besideCredit(m *history.Moment) string {
	switch of := d.faceOf(m); of.Kind {
	case things.Plate:
		return " " + credits.Picture("Plate", &d.Plates.One(of.ID).Picture)
	case things.Person:
		return " " + credits.Picture("Portrait", &d.People.One(of.ID).Portrait.Picture)
	}
	return ""
}

// marked are the ways to some things, one that is kept apart named so.
func (d *Desk) marked(of []things.Ref) (out atlas.Ways) {
	for _, r := range of {
		for _, w := range d.Ways([]things.Ref{r}) {
			name, other := w.Name, w.Name+": "+strings.ToLower(r.Kind.Word())
			if d.isApart(r) {
				name, other = name+apartAfter, other+apartAfter
			}
			out = out.To(name, other, w.See)
		}
	}
	return out
}

// isApart reports whether a moment or a plate is kept apart now.
func (d *Desk) isApart(of things.Ref) bool {
	marked := false
	switch of.Kind {
	case things.Moment:
		marked = d.Moments.One(of.ID).Apart
	case things.Plate:
		marked = d.Plates.One(of.ID).Apart
	}
	return !d.Shows(marked, keyOf(of))
}

// dated is the way to a moment by its date and its name.
func (d *Desk) dated(m *history.Moment) atlas.Way {
	to := things.Ref{Kind: things.Moment, ID: m.ID}
	name := m.Date + ": " + m.Label
	if d.isApart(to) {
		name += apartAfter
	}
	return atlas.Way{Name: name, See: func() { d.See(to) }}
}
