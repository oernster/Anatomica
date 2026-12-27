package application

import (
	"slices"

	"remarkablepro-common/application/atlas"

	"anatomica/internal/domain/history"
	"anatomica/internal/domain/things"
)

// PeopleView is a page of this subject. What is kept has its number, so a new one goes at the end.
type PeopleView int

const (
	AllPeople PeopleView = iota
	OnePerson
	peopleViews
)

// PeopleAt is where the reader is among the people. Region is the part of the world chosen, empty
// for all; Person the ID of the one last looked at.
type PeopleAt struct {
	View           PeopleView
	Region, Person string
}

func (at PeopleAt) shown() things.Ref {
	if at.View == OnePerson {
		return things.Ref{Kind: things.Person, ID: at.Person}
	}
	return things.Ref{}
}

func (at PeopleAt) with(from PeopleAt) PeopleAt {
	if at.View = from.View; at.View == OnePerson {
		at.Person = from.Person
	} else {
		at.Region = from.Region
	}
	return at
}

// peopleTopic is the desk as this subject uses it.
type peopleTopic struct{ ofSubject }

func (t peopleTopic) Basis() string { return sourced }

// Heading names the part of the world the list is of.
func (t peopleTopic) Heading() string {
	if region := t.page.People.Region; t.one() == nil && region != "" {
		return t.of.String() + ": " + region
	}
	return t.ofSubject.Heading()
}

func (t peopleTopic) Called() string { return t.Heading() }

func (t peopleTopic) Credits() string {
	if p := t.person(); p != nil {
		return t.wordsFrom("") + t.portraitCredit(p)
	}
	return "Portraits: Wikimedia Commons, each with its own licence. Dates: Wikipedia, CC BY-SA 4.0."
}

func (t peopleTopic) Mend(p *Page) {
	at := &p.People
	if at.View < 0 || at.View >= peopleViews || at.View == OnePerson && t.Desk.People.One(at.Person) == nil {
		at.View = AllPeople
	}
	if len(t.Desk.People.From(at.Region)) == 0 {
		at.Region = ""
	}
}

func (t peopleTopic) Enter() { t.page.People.View = AllPeople }
func (t peopleTopic) Lead()  { t.Enter() }

// Step goes round the people listed; round all of them from one that is not among those.
func (t peopleTopic) Step(n int) {
	if p := t.person(); p != nil {
		t.page.People.Person = stepped(t.peopleListed(), t.Desk.People.Where(all), p, n).ID
	}
}

func (t peopleTopic) Behind() (heading string, words []string) {
	heading, words = t.behind(t.told(), "A portrait imagined after somebody's time is said to be.", wholeSentences)
	for _, p := range t.Desk.People.All() {
		if p.Portrait != nil {
			words = append(words, pictured("Portrait of "+p.Name, &p.Portrait.Picture))
		}
	}
	return heading, words
}

// person is the one whose page shows; nil on the list.
func (d *Desk) person() *history.Person {
	if d.page.People.View != OnePerson {
		return nil
	}
	return d.People.One(d.page.People.Person)
}

// peopleListed are those of the part of the world chosen, in the order they lived.
func (d *Desk) peopleListed() []*history.Person {
	if region := d.page.People.Region; region != "" {
		return d.People.From(region)
	}
	return d.People.Where(all)
}

// HomesTitle heads the parts of the world to choose from; FromEverywhere is the choice of none.
const (
	HomesTitle     = "Where they are from"
	FromEverywhere = "Everywhere"
)

// Homes are the parts of the world to choose from, each with how many people it has; one with
// nobody is no choice. The first is all of them (FR-070).
func (d *Desk) Homes() []atlas.Option {
	at := d.page.People.Region
	out := []atlas.Option{{Name: FromEverywhere, Count: len(d.People.All()), On: at == ""}}
	for _, region := range history.Homes {
		if n := len(d.People.From(region)); n > 0 {
			out = append(out, atlas.Option{Name: region, Count: n, On: region == at, At: len(out)})
		}
	}
	return out
}

// ChooseHome lists the people of the choice in place i of Homes.
func (d *Desk) ChooseHome(i int) {
	name := d.Homes()[i].Name
	if i == 0 {
		name = ""
	}
	d.page.People.View, d.page.People.Region = AllPeople, name
}

// SeePersonAt shows the person in place i of them all.
func (d *Desk) SeePersonAt(i int) {
	d.See(things.Ref{Kind: things.Person, ID: d.People.All()[i].ID})
}

// PersonTile is somebody in the list: At is their place among all. Held says that there is a
// portrait, Later that it was imagined after their time; Told is the first sentence about them for
// the room that a portrait not held leaves.
type PersonTile struct {
	At                    int
	ID, Name, Role, Dates string
	Held, Later           bool
	Told                  string
}

// PeoplePage is the list; Chosen is the place in it of the one last looked at.
type PeoplePage struct {
	Tiles  []PersonTile
	Chosen int
	// Everywhere says that no part of the world is chosen.
	Everywhere bool
}

// datesNotKnown stands for when somebody lived where no source says it.
const datesNotKnown = "dates " + NotKnown

// ThePeople are those listed.
func (d *Desk) ThePeople() PeoplePage {
	of := PeoplePage{Everywhere: d.page.People.Region == ""}
	for _, p := range d.peopleListed() {
		of.Tiles = append(of.Tiles, PersonTile{
			At: d.People.Place(p.ID), ID: p.ID, Name: p.Name, Role: p.Role, Dates: or(p.Life, datesNotKnown), Held: p.Portrait != nil,
			Later: p.Portrait != nil && p.Portrait.Later, Told: p.Words[0].Sentences[0],
		})
	}
	of.Chosen = max(0, slices.IndexFunc(of.Tiles, func(t PersonTile) bool { return t.ID == d.page.People.Person }))
	return of
}
