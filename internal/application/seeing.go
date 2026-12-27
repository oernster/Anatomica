package application

import (
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/cited"

	"anatomica/internal/domain/seeing"
	"anatomica/internal/domain/things"
)

// ofSeeing reports whether a page is of the ways of seeing or of a term.
func (v LaboratoryView) ofSeeing() bool { return v >= WaysOfSeeing && v <= EveryTerm }

// OnSeeing reports whether such a page is showing.
func (d *Desk) OnSeeing() bool {
	return d.page.Subject == Laboratory && d.page.Laboratory.View.ofSeeing()
}

// seeingTopic is the desk as those pages use it. What is of the whole subject is laboratoryTopic's.
type seeingTopic struct{ laboratoryTopic }

// Basis is the word for what is showing (FR-002): a way of seeing is explained by a drawing of the
// app's own (FR-081).
func (t seeingTopic) Basis() string {
	if t.page.Laboratory.View == OneWay {
		return schematic
	}
	return sourced
}

func (t seeingTopic) Heading() string {
	switch t.page.Laboratory.View {
	case WaysOfSeeing:
		return "Ways of seeing the body"
	case EveryTerm:
		return "Words of anatomists"
	}
	return t.ofSubject.Heading()
}

func (t seeingTopic) Called() string { return t.Heading() }

func (t seeingTopic) Credits() string {
	if t.page.Laboratory.View == EveryTerm {
		return wordsAre
	}
	if t.page.Laboratory.View != OneWay {
		return t.wordsFrom("Words: NIBIB, US National Institutes of Health; US Food and Drug Administration.")
	}
	var words []cited.Words
	for _, s := range cited.Sources(t.one().words) { // each page of a source has a name of its own after the source's
		s.Name, _, _ = strings.Cut(s.Name, ": ")
		s.Licence = within(s.Licence)
		words = append(words, cited.Words{From: s})
	}
	line := "Words: " + wordsLine(words) + ". Drawing: Anatomica."
	if of := t.TheWay().Plate; of.ID != "" {
		line += " Photograph: " + of.Maker + ", " + within(of.Licence) + "."
	}
	return line
}

// within is a licence as it stands within a line: a name of one keeps its large letters.
func within(licence string) string {
	const free = "Public domain"
	if licence == free {
		return strings.ToLower(free)
	}
	return licence
}

// Step goes to the way or the term beside the one showing.
func (t seeingTopic) Step(n int) {
	switch at := &t.page.Laboratory; at.View {
	case OneWay:
		at.Way = t.Desk.Seeing.Beside(at.Way, n)
	case OneTerm:
		at.Term = t.Desk.Seeing.Terms.Beside(at.Term, n)
	}
}

// SeeCT shows the way that the chart of the Hounsfield numbers is of.
func (d *Desk) SeeCT() { d.See(things.Ref{Kind: things.Way, ID: "ct"}) }

// SeeingPage is the page of the ways of seeing (FR-080).
type SeeingPage struct {
	Lead  string
	Cards []WayCard
	Terms int // how many words of anatomists there are
}

// WayCard is one of them: a whole sentence of its source and how many there are on its page.
type WayCard struct{ ID, Name, Says, Count string }

// shortly is which of a way's sentences says best on its card how the picture comes about: the
// second for these, the first for any other.
var shortly = []string{"ct", "mri", "ultrasound", "microscopy"}

// TheSeeing is that page.
func (d *Desk) TheSeeing() SeeingPage {
	page := SeeingPage{Lead: "How each picture comes about; never what it means for a person.", Terms: len(d.Seeing.Terms.All())}
	for _, w := range d.Seeing.All() {
		n, says := 0, ""
		for i, s := range w.Says {
			n += len(s.Words.Sentences)
			if i == 0 || i == 1 && slices.Contains(shortly, w.ID) {
				says = strings.Join(s.Words.Sentences, " ")
			}
		}
		page.Cards = append(page.Cards, WayCard{ID: w.ID, Name: w.Name, Says: says, Count: fmt.Sprintf("%d sentences", n)})
	}
	return page
}

// Given is what every way's page says of its pictures (FR-081). It is ours.
const Given = "The greys or colours of such a picture are given to it. They are not those of the body."

// WayPage is the page of one way of seeing (FR-081): every sentence of its sources, each under what
// it tells of. Plate is the old picture it leads to; it has no ID where there is none.
type WayPage struct {
	ID, Given string
	Says      []WaySays
	Plate     WayPlate
	Leads     atlas.Ways // but the plate
}

// WaySays is what it says of one thing.
type WaySays struct{ Tells, Words string }

// WayPlate is an old picture with its own name.
type WayPlate struct {
	ID, Name       string
	Maker, Licence string
}

// TheWay is the page of the way last looked at, else of the first.
func (d *Desk) TheWay() WayPage {
	w := d.Seeing.One(d.page.Laboratory.Way)
	if w == nil {
		w = &d.Seeing.All()[0]
	}
	page := WayPage{ID: w.ID, Given: Given}
	for _, s := range w.Says {
		page.Says = append(page.Says, WaySays{Tells: capital(s.Tells), Words: strings.Join(s.Words.Sentences, " ")})
	}
	var leads []things.Ref
	for _, r := range w.Leads {
		p := d.Plates.One(r.ID)
		if r.Kind != things.Plate || p == nil || page.Plate.ID != "" || !d.Shows(p.Apart, keyOf(r)) {
			leads = append(leads, r)
			continue
		}
		page.Plate = WayPlate{ID: p.ID, Name: fmt.Sprintf("%s. %s, %s.", d.NameOf(r), p.Maker, p.Date), Maker: p.Picture.Maker, Licence: p.Picture.Licence}
	}
	page.Leads = d.Ways(leads)
	return page
}

// capital is words with a large letter first.
func capital(words string) string {
	return strings.ToUpper(words[:min(1, len(words))]) + words[min(1, len(words)):]
}

// TermPage is the page of a word of anatomists: what sort of word it is, what its source says of it
// and some others of its sort.
type TermPage struct {
	Sort   string
	Said   []string
	Reads  bool // it has an article
	Others atlas.Ways
}

// besideTerm is how many other words a term's page leads to.
const besideTerm = 8

// TheTerm is the page of the term last looked at, else of the first.
func (d *Desk) TheTerm() TermPage {
	t := d.Seeing.Terms.One(d.page.Laboratory.Term)
	if t == nil {
		t = &d.Seeing.Terms.All()[0]
	}
	page := TermPage{Reads: t.Article != "", Sort: capital(t.Sort)}
	if i := slices.IndexFunc(termSorts, func(s termSort) bool { return s.sort == t.Sort }); i >= 0 {
		page.Sort = termSorts[i].one
	}
	for _, w := range t.Words {
		page.Said = append(page.Said, strings.Join(w.Sentences, " "))
	}
	same := d.Seeing.Terms.Where(func(o *seeing.Term) bool { return o.Sort == t.Sort })
	at := slices.Index(same, t)
	var others []things.Ref
	for i := 1; i < len(same) && len(others) < besideTerm; i++ {
		others = append(others, things.Ref{Kind: things.Term, ID: same[(at+i)%len(same)].ID})
	}
	page.Others = d.Ways(others)
	return page
}
