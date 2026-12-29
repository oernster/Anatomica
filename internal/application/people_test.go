package application_test

import (
	"slices"
	"strings"
	"testing"

	. "anatomica/internal/application"
	"anatomica/internal/domain/things"
)

func person(id string) things.Ref { return things.Ref{Kind: things.Person, ID: id} }

// FR-070, FR-072: 48 people are each in the list once, in the order they lived; one with no
// portrait has their work and a sentence, one imagined later is said to be.
func TestTheListOfThePeople(t *testing.T) {
	t.Parallel()
	const people, imagined = 48, 10
	d := opened()
	d.Show(People)
	of := d.ThePeople()
	same(t, "all of them", of.Everywhere, true)
	same(t, "how many", len(of.Tiles), people)
	later := 0
	for i, p := range of.Tiles {
		same(t, p.ID, p.At, i)
		same(t, "its order", p.ID, d.People.All()[i].ID)
		if p.Name == "" || p.Role == "" || p.Told == "" || p.Dates == "" {
			t.Errorf("%s is listed as %+v", p.ID, p)
		}
		same(t, p.ID+"'s portrait", p.Held, d.People.One(p.ID).Portrait != nil)
		if p.Later {
			later++
		}
	}
	same(t, "those imagined later", later, imagined)
	same(t, "when no source says", of.Tiles[d.People.Place("sushruta")].Dates, "dates not known")
}

// FR-070: every part of the world somebody is from is a choice, with how many; one with nobody is
// none. The list has those of the one chosen.
func TestWhereThePeopleAreFrom(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(People)
	homes := d.Homes()
	same(t, "the first", homes[0].Name, FromEverywhere)
	same(t, "it is on", homes[0].On, true)
	counted, places := 0, len(homes)-1
	for i := 1; i <= places; i++ {
		d.ChooseHome(i)
		same(t, "it is on", d.Homes()[i].On, true)
		same(t, homes[i].Name, len(d.ThePeople().Tiles), homes[i].Count)
		same(t, "its title", d.Head().Title, "People: "+homes[i].Name)
		same(t, "somebody is from there", homes[i].Count > 0, true)
		counted += homes[i].Count
	}
	same(t, "everybody is from one of them", counted, len(d.People.All()))
	const found = 7 // of the eight of the requirement; nobody held is from Latin America
	same(t, "how many places", places, found)
	d.Keep()
	rows, _ := d.Bookmarks()
	same(t, "its name in a bookmark", rows[0].Name, d.Head().Title)
	d.ChooseHome(0)
	same(t, "all of them again", len(d.ThePeople().Tiles), len(d.People.All()))
}

// FR-071: Vesalius leads to the plates of his book, to his moments and to the systems they show; a
// plate kept apart is counted and not shown until the reader has chosen.
func TestThePageOfVesalius(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeePersonAt(d.People.Place("vesalius"))
	same(t, "his page", d.OnAPerson(), true)
	of := d.ThePerson()
	held := d.Plates.Of("vesalius")
	const apart = 2
	same(t, "his plates", len(of.Plates)+of.PlatesApart, len(held))
	same(t, "those kept apart", of.PlatesApart, apart)
	for _, p := range of.Plates {
		same(t, p.ID, d.Plates.All()[p.At].ID, p.ID)
		same(t, "it may be shown", d.Plates.One(p.ID).Apart, false)
	}
	same(t, "his moments", len(of.Moments), len(d.Moments.Of("vesalius")))
	same(t, "what they show", strings.Join(of.Ways.Names(), "; "), "Muscular system; Skeletal system; Cardiovascular system")
	same(t, "the button", of.ReadAbout, "Read about him")
	d.ShowAll()
	same(t, "after the choice", len(d.ThePerson().Plates), len(held))
}

// FR-005, FR-071, FR-072: every person has words with a source and either a licensed portrait or
// the words that there is none; a portrait imagined later says so.
func TestEveryPerson(t *testing.T) {
	t.Parallel()
	d := opened()
	said := map[string]bool{}
	for _, p := range d.People.All() {
		d.See(person(p.ID))
		of := d.ThePerson()
		sourced(t, p.ID, of.Told)
		none := false
		for _, row := range of.Facts {
			none = none || row.Value == NoPortrait
		}
		same(t, p.ID+" has a portrait or says there is none", of.Held, !none)
		same(t, p.ID+"'s portrait is credited", strings.Contains(d.Head().Credit, "Portrait: "), of.Held)
		if of.Held {
			same(t, p.ID+"'s licence", p.Portrait.Picture.Licence != "", true)
			same(t, p.ID+": "+of.Caption, strings.HasPrefix(of.Caption, "Imagined later."), p.Portrait.Later)
		}
		said[of.ReadAbout] = true
	}
	for _, about := range []string{"him", "her", "it"} {
		same(t, about, said["Read about "+about], true)
	}
	d.See(person("sushruta"))
	same(t, "a life no source gives", d.ThePerson().Facts[0].Value, NotKnown)
}

// FR-009, FR-070: the arrows go round the people of the part of the world chosen; from somebody who
// is not among them, round all.
func TestTheArrowsOfAPerson(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(People)
	home := slices.IndexFunc(d.Homes(), func(o homeOption) bool { return o.Name == "Africa" })
	d.ChooseHome(home)
	of := d.ThePeople().Tiles
	d.SeePersonAt(of[0].At)
	d.Move(-1)
	same(t, "the last of them", d.Page().People.Person, of[len(of)-1].ID)
	d.SeePersonAt(d.People.Place("vesalius"))
	d.Move(1)
	same(t, "the next of all", d.Page().People.Person, d.People.All()[d.People.Place("vesalius")+1].ID)
	d.First()
	same(t, "the choice stays", d.Page().People, PeopleAt{Region: "Africa", Person: d.Page().People.Person})
}
