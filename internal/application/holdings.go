package application

import (
	"fmt"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"

	"anatomica/internal/domain/history"
	"anatomica/internal/domain/things"
)

// holding is a thing the app has a page of, as the search, the head of its page and whatever
// leads to it have it.
type holding struct {
	things.Ref
	name, under, article string
	also                 []string
	words                []cited.Words
	page                 Page
}

// holdings are all of them in the order of the subjects.
type holdings struct {
	all []*holding
	by  map[things.Ref]*holding
}

func (h *holdings) add(kind things.Kind, of holding, id string, page Page) {
	of.Ref, of.page = things.Ref{Kind: kind, ID: id}, page
	h.all = append(h.all, &of)
	h.by[of.Ref] = &of
}

// held reads them once out of what is built in.
func held(from Sources) *holdings {
	h := &holdings{by: map[things.Ref]*holding{}}
	h.body(from)
	h.small(from)
	h.past(from)
	h.bench(from)
	return h
}

func (h *holdings) body(from Sources) {
	for _, r := range from.Body.Regions.All() {
		h.add(things.Region, holding{name: r.Name, under: things.Region.Word()}, r.ID, Page{Subject: Body, Body: BodyAt{View: OneRegion, Region: r.ID}})
	}
	for _, s := range from.Body.Systems.All() {
		name := s.Name + " system"
		if s.Ours {
			name = s.Name
		}
		h.add(things.System, holding{name: name, under: things.System.Word(), article: s.Article, words: s.Words}, s.ID, Page{Subject: Systems, Systems: SystemsAt{View: OneSystem, System: s.ID}})
	}
	for _, s := range from.Body.All() {
		in := "in no system"
		if len(s.Systems) > 0 {
			var names []string
			for _, id := range s.Systems {
				names = append(names, from.Body.Systems.One(id).Name)
			}
			in = strings.Join(names, ", ")
		}
		h.add(things.Structure, holding{name: s.Name, under: things.Structure.Word() + ": " + in, article: s.Article, also: s.Also, words: everyWord(from.Body, &s)}, s.ID, Page{Subject: Systems, Systems: SystemsAt{View: OneStructure, Structure: s.ID}})
	}
}

// small is what the body is made of and what it does.
func (h *holdings) small(from Sources) {
	for _, e := range from.Tissues.All() {
		h.add(e.Kind, holding{name: e.Name, under: e.Kind.Word(), article: e.Article, also: e.Also, words: e.Words}, e.ID, Page{Subject: Tissues, Tissues: TissuesAt{View: OneEntry, Kind: e.Kind, Entry: e.ID}})
	}
	for _, p := range from.Processes.All() {
		h.add(things.Process, holding{name: p.Name, under: things.Process.Word() + ": " + p.Group.String(), article: p.Article, words: p.Words}, p.ID, Page{Subject: Processes, Processes: ProcessesAt{View: OneProcess, Process: p.ID}})
	}
}

// past is how it came to be known.
func (h *holdings) past(from Sources) {
	for _, m := range from.Moments.All() {
		h.add(things.Moment, holding{name: m.Label, under: fmt.Sprintf("%s: %s, %s", things.Moment.Word(), m.Date, m.Sort), article: m.Article, words: m.Words}, m.ID, Page{Subject: Timeline, Timeline: TimelineAt{View: OneMoment, TimesAt: atlas.TimesAt{Moment: m.ID}}})
	}
	for _, p := range from.People.All() {
		h.add(things.Person, holding{name: p.Name, under: things.Person.Word() + ": " + p.Role, article: p.Article, words: p.Words}, p.ID, Page{Subject: People, People: PeopleAt{View: OnePerson, Person: p.ID}})
	}
	for _, p := range from.Plates.All() {
		h.add(things.Plate, holding{name: plateName(&p), under: things.Plate.Word() + ": " + p.Maker, article: p.Article, words: p.Words}, p.ID, Page{Subject: Plates, Plates: PlatesAt{View: OnePlate, Plate: p.ID}})
	}
}

// bench is the experiments with the ways of seeing and the terms.
func (h *holdings) bench(from Sources) {
	for _, e := range from.Laboratory.All() {
		h.add(things.Experiment, holding{name: e.Title, under: things.Experiment.Word()}, e.ID, Page{Subject: Laboratory, Laboratory: LaboratoryAt{View: benches[e.ID]}})
	}
	for _, w := range from.Seeing.All() {
		var said []cited.Words
		for _, s := range w.Says {
			said = append(said, s.Words)
		}
		h.add(things.Way, holding{name: w.Name, under: things.Way.Word(), words: said}, w.ID, Page{Subject: Laboratory, Laboratory: LaboratoryAt{View: OneWay, Way: w.ID}})
	}
	for _, t := range from.Seeing.Terms.All() {
		h.add(things.Term, holding{name: t.Name, under: things.Term.Word() + ": " + t.Sort, article: t.Article, words: t.Words}, t.ID, Page{Subject: Laboratory, Laboratory: LaboratoryAt{View: OneTerm, Term: t.ID}})
	}
}

// plateName is what a plate is called: its own title, else what it shows as far as that says
// what it is.
func plateName(p *history.Plate) string {
	if p.Title != "" {
		return p.Title
	}
	short, _, _ := strings.Cut(strings.TrimSuffix(p.Shows, "."), ":")
	short, _, _ = strings.Cut(short, ";")
	short, _, _ = strings.Cut(short, ",")
	return short
}

// one is the thing the page showing is about; nil for a page about no one thing.
func (d *Desk) one() *holding {
	of, _ := d.page.Shown()
	return d.holds.by[of]
}

// NameOf is what a thing is called; empty for one the app has no page of.
func (d *Desk) NameOf(of things.Ref) string {
	if h := d.holds.by[of]; h != nil {
		return h.name
	}
	return ""
}

// WordsOf are the words a thing has of its sources; none for one the app has no page of.
func (d *Desk) WordsOf(of things.Ref) []cited.Words {
	if h := d.holds.by[of]; h != nil {
		return h.words
	}
	return nil
}

// See shows the page of a thing. What was chosen or left elsewhere stays; a thing the app has
// no page of leaves the page as it is.
func (d *Desk) See(of things.Ref) {
	if h := d.holds.by[of]; h != nil {
		d.page = d.page.With(h.page)
	}
}

// Ways are what a page leads to by the names of the things. Where two have one name the sort of
// thing stands behind the second.
func (d *Desk) Ways(of []things.Ref) (out atlas.Ways) {
	for _, r := range of {
		if name := d.NameOf(r); name != "" {
			out = out.To(name, name+": "+strings.ToLower(r.Kind.Word()), func() { d.See(r) })
		}
	}
	return out
}

// Entries are the things of the subject, which the search finds.
func (t ofSubject) Entries() (out []atlas.Findable[Page]) {
	for _, h := range t.holds.all {
		if h.page.Subject == t.of {
			out = append(out, atlas.Findable[Page]{Name: h.name, Under: h.under, Also: h.also, Page: h.page})
		}
	}
	return out
}

// told are the words of every thing of a subject; wordsLine credits some of them in a line.
func (t ofSubject) told() (of []cited.Words) {
	for _, h := range t.holds.all {
		if h.page.Subject == t.of {
			of = append(of, h.words...)
		}
	}
	return of
}

func wordsLine(of []cited.Words) string { return credits.Line(of) }
