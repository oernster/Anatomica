package application_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/domain/cited"

	. "anatomica/internal/application"
	"anatomica/internal/domain/seeing"
	"anatomica/internal/domain/things"
)

// FR-080, FR-014: the six ways each have a card with a whole sentence of their sources and a page
// with every one of them, unchanged and once.
func TestEverySentenceOfTheWays(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeWays()
	same(t, "its title", d.Head().Title, "Ways of seeing the body")
	same(t, "nothing of its own to go to", d.Inner(), true)
	cards := d.TheSeeing().Cards
	same(t, "how many", len(cards), 6)
	for _, c := range cards {
		w := d.Seeing.One(c.ID)
		d.See(things.Ref{Kind: things.Way, ID: c.ID})
		of := d.TheWay()
		same(t, "the page a card opens", of.ID, c.ID)
		n, card := 0, false
		for i, s := range w.Says {
			whole := strings.Join(s.Words.Sentences, " ")
			same(t, c.ID+" says it", of.Says[i].Words, whole)
			same(t, c.ID+" says of what it is, with a large letter", strings.EqualFold(of.Says[i].Tells, s.Tells) && of.Says[i].Tells != s.Tells, true)
			n += len(s.Words.Sentences)
			card = card || c.Says == whole
		}
		same(t, c.ID+"'s card has one of them", card, true)
		same(t, c.ID+"'s count", c.Count, fmt.Sprintf("%d sentences", n))
		same(t, c.ID+" says nothing else", len(of.Says), len(w.Says))
	}
}

// FR-081: a way is explained by a schematic of our own and says that its greys and its colours are
// given; ultrasound says what it shows badly. The credit names who wrote, who drew and who took the
// photograph.
func TestTheWays(t *testing.T) {
	t.Parallel()
	d := opened()
	credits := map[string]string{
		"x-ray":      "Words: NIBIB, US Food and Drug Administration, public domain. Drawing: Anatomica. Photograph: Wilhelm Röntgen, public domain.",
		"microscopy": "Words: NIBIB, NCI Dictionary of Cancer Terms, public domain. Drawing: Anatomica.",
	}
	for _, c := range d.TheSeeing().Cards {
		d.See(things.Ref{Kind: things.Way, ID: c.ID})
		same(t, c.ID, d.Head().Kind, "Schematic")
		same(t, c.ID+" says that its colours are given", strings.Contains(d.TheWay().Given, "are given to it"), true)
		if want, ok := credits[c.ID]; ok {
			same(t, c.ID+"'s credit", d.Head().Credit, want)
		}
	}
	d.See(things.Ref{Kind: things.Way, ID: "ultrasound"})
	same(t, "what it shows badly", slices.ContainsFunc(d.TheWay().Says, func(s WaySays) bool {
		return s.Tells == "What it shows badly" && strings.Contains(s.Words, "not good for imaging bones")
	}), true)
	same(t, "a way with no plate", d.TheWay().Plate, WayPlate{})
}

// FR-081: the old photograph a way leads to stands with its own name and is not led to twice.
func TestThePhotographOfAWay(t *testing.T) {
	t.Parallel()
	d := opened()
	d.See(things.Ref{Kind: things.Way, ID: "x-ray"})
	of := d.TheWay()
	same(t, "its name", of.Plate.Name, "X-ray picture of the left hand of his wife. Wilhelm Conrad Roentgen, 22 December 1895.")
	same(t, "it is a button and no line", strings.Contains(strings.Join(of.Leads.Names(), ", "), "left hand"), false)
	same(t, "the other pages", strings.Join(of.Leads.Names(), ", "), "CT, What a scanner measures, Röntgen finds X-rays")
}

// FR-011: a plate that is kept apart does not stand on the page of a way; it is led to. So is a
// second. Its licence keeps its large letters.
func TestAPlateKeptApartIsNotOnAWay(t *testing.T) {
	t.Parallel()
	d := opened()
	var apart, shown, second things.Ref
	for _, p := range d.Plates.All() {
		switch of := (things.Ref{Kind: things.Plate, ID: p.ID}); {
		case p.Apart:
			apart = of
		case !strings.HasPrefix(p.Picture.Licence, "Public"):
			shown, second = of, shown
		}
	}
	words := []seeing.Says{{Tells: "what it is", Words: cited.Words{Sentences: []string{"It is."}, From: cited.Source{Name: "A: b", Licence: "CC0"}}}}
	d.Seeing = seeing.New([]seeing.Way{{ID: "one", Name: "One", Says: words, Leads: []things.Ref{apart, shown, second}}}, d.Seeing.Terms.All())
	d.Desk = Open(d.Sources, d.own.Kept(), d.kept, d.books, d.log)
	d.See(things.Ref{Kind: things.Way, ID: "one"})
	of := d.TheWay()
	same(t, "what stands on it", of.Plate.ID, shown.ID)
	same(t, "what it leads to", len(of.Leads.Names()), 2)
	same(t, "the credit", d.Head().Credit, "Words: A, CC0. Drawing: Anatomica. Photograph: "+of.Plate.Maker+", "+of.Plate.Licence+".")
}

// FR-080: the arrows go round the ways and round the terms; from the list there is nowhere to go.
func TestGoingRoundTheWays(t *testing.T) {
	t.Parallel()
	d := opened()
	d.See(things.Ref{Kind: things.Way, ID: "x-ray"})
	d.Move(1)
	same(t, "the way after", d.TheWay().ID, "ct")
	d.Move(-2)
	same(t, "round the end", d.TheWay().ID, "microscopy")
	first := d.Seeing.Terms.All()[0]
	d.See(things.Ref{Kind: things.Term, ID: first.ID})
	d.Move(1)
	same(t, "the term after", d.Head().Title, d.Seeing.Terms.All()[1].Name)
	d.SeeWays()
	before := d.Page()
	d.Move(1)
	same(t, "the list", d.Page(), before)
}

// FR-080: a page that names no way or term, as no page of the app does, is of the first.
func TestNoWayNamed(t *testing.T) {
	t.Parallel()
	d := opened()
	same(t, "the way", d.TheWay().ID, d.Seeing.All()[0].ID)
	same(t, "the term", len(d.TheTerm().Said) > 0, true)
}

// FR-014: every term says all that its sources do and what sort of word it is; it leads to others of
// its sort and not to itself. One with an article has it.
func TestEveryTerm(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, term := range d.Seeing.Terms.All() {
		d.See(things.Ref{Kind: things.Term, ID: term.ID})
		of := d.TheTerm()
		same(t, term.ID, d.Head().Title, term.Name)
		same(t, term.ID+": its sort", strings.HasPrefix(of.Sort, "A word "), true)
		same(t, term.ID+": what it says", len(of.Said), len(term.Words))
		for i, w := range term.Words {
			same(t, term.ID, of.Said[i], strings.Join(w.Sentences, " "))
		}
		same(t, term.ID+": others", len(of.Others) > 0 && !slices.Contains(of.Others.Names(), term.Name), true)
		same(t, term.ID+": its article", of.Reads, d.Article() != "")
	}
}

// FR-014: a sort of word the app does not know is said as it is.
func TestATermOfAnotherSort(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Seeing = seeing.New(d.Seeing.All(), []seeing.Term{{ID: "x", Name: "X", Sort: "sign"}})
	d.See(things.Ref{Kind: things.Term, ID: "x"})
	of := d.TheTerm()
	same(t, "its sort", of.Sort, "Sign")
	same(t, "alone it leads nowhere", len(of.Others), 0)
}

// The words of anatomists stand in a list, each once under its sort; one opens from its place there
// and the list then opens at it.
func TestTheListOfWords(t *testing.T) {
	t.Parallel()
	d := opened(Page{Subject: Laboratory})
	d.SeeTerms()
	same(t, "its title", d.Head().Title, "Words of anatomists")
	same(t, "its credit", strings.Contains(d.Head().Credit, "Wikipedia"), true)
	of, i := d.TheTerms(), 0
	same(t, "its sorts", len(of.Groups), 4)
	for _, g := range of.Groups {
		for _, row := range g.Rows {
			d.OpenTerm(i)
			same(t, "the word", d.Head().Title, row.Name)
			d.SeeTerms()
			same(t, "where the list opens", d.TheTerms().At, i)
			i++
		}
	}
	same(t, "all of them", i, len(d.Seeing.Terms.All()))
	d.SeeWays()
	same(t, "how many there are", d.TheSeeing().Terms, i)
}
