package application

import (
	"regexp"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/text"

	"anatomica/internal/domain/history"
	"anatomica/internal/domain/things"
)

// SmallPlate is a plate on the page of whoever made it, with its own name; At is its place among
// all of them.
type SmallPlate struct {
	At       int
	ID, Name string
}

// PersonPage is one person (FR-071): the portrait where one is Held with what is said of it, when
// they lived as printed, their words and what is joined to them. PlatesApart counts the plates kept
// apart. ReadAbout is what the button to the article says.
type PersonPage struct {
	ID          string
	Held        bool
	Caption     string
	Facts       []atlas.Row
	Told        []Passage
	Moments     atlas.Ways
	Plates      []SmallPlate
	PlatesApart int
	Ways        atlas.Ways
	ReadAbout   string
}

// OnAPerson reports whether the page is that of one.
func (d *Desk) OnAPerson() bool { return d.person() != nil }

// ThePerson is the one last looked at.
func (d *Desk) ThePerson() PersonPage {
	p := d.People.One(d.page.People.Person)
	of := PersonPage{
		ID: p.ID, Held: p.Portrait != nil, Told: passages(p.Words), ReadAbout: "Read about " + pronoun(p),
		Facts: []atlas.Row{atlas.Plain("Lived", or(p.Life, NotKnown)), atlas.Plain("Work", p.Role)},
	}
	if of.Held {
		of.Caption = portraitCaption(p.Portrait)
	} else {
		of.Facts = append(of.Facts, atlas.Plain("Portrait", NoPortrait))
	}
	var joined []things.Ref
	for _, m := range d.Moments.Of(p.ID) {
		of.Moments = append(of.Moments, d.dated(m))
		joined = append(joined, m.Leads...)
	}
	for _, q := range d.Plates.Of(p.ID) {
		joined = append(joined, q.Leads...)
		if d.isApart(things.Ref{Kind: things.Plate, ID: q.ID}) {
			of.PlatesApart++
			continue
		}
		of.Plates = append(of.Plates, SmallPlate{At: d.Plates.Place(q.ID), ID: q.ID, Name: plateName(q)})
	}
	// The moments and the plates stand on the page already.
	joined = slices.DeleteFunc(joined, func(r things.Ref) bool { return r.Kind == things.Moment || r.Kind == things.Plate })
	of.Ways = d.marked(joined)
	return of
}

// portraitCaption says that a portrait was imagined later (FR-072) and what else is known of it.
func portraitCaption(of *history.Portrait) string {
	if !of.Later {
		return of.About
	}
	return strings.TrimSpace(text.Capital(Imagined) + ". " + of.About)
}

func (d *Desk) portraitCredit(p *history.Person) string {
	if p.Portrait == nil {
		return ""
	}
	return " " + credits.Picture("Portrait", &p.Portrait.Picture)
}

// hers and his are the words that tell which one the sources use of somebody.
var (
	hers = regexp.MustCompile(`(?i)\b(she|her|hers)\b`)
	his  = regexp.MustCompile(`(?i)\b(he|him|his)\b`)
)

// pronoun is the one the sentences about somebody use, "it" for their article where they use none.
func pronoun(p *history.Person) string {
	var said strings.Builder
	for _, w := range p.Words {
		said.WriteString(strings.Join(w.Sentences, " ") + " ")
	}
	of := said.String()
	her, him := len(hers.FindAllString(of, -1)), len(his.FindAllString(of, -1))
	switch {
	case her > him:
		return "her"
	case him > her:
		return "him"
	}
	return "it"
}
