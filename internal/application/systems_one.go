package application

import (
	"cmp"
	"slices"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/cited"

	"anatomica/internal/domain/body"
	"anatomica/internal/domain/things"
)

// systemWords are the words of a system, then those of its divisions.
func systemWords(s *body.System) []cited.Words {
	of := slices.Clone(s.Words)
	for _, division := range s.Divisions {
		of = append(of, division.Words...)
	}
	return of
}

// allSentences are the sentences of some words, one after another.
func allSentences(of []cited.Words) (out []string) {
	for _, w := range of {
		out = append(out, w.Sentences...)
	}
	return out
}

// SystemPage is the page of one system (FR-036): what shows it, what the models lack of it, its
// sentences, then its structures and the processes joined to it. Structures are first those its
// sources lead to; Title says how many there are.
type SystemPage struct {
	Shown      ThingShown
	Says       []string // of the picture and of the models
	Sentences  []string
	Title      string
	Structures atlas.Ways
	Processes  atlas.Ways
}

const oursSays = "This is a group of our own."

// TheSystem is the one showing.
func (d *Desk) TheSystem() SystemPage {
	s := d.Body.Systems.One(d.page.Systems.System)
	in := d.Body.In(s.ID)
	page := SystemPage{
		Shown: d.systemShown(s), Sentences: allSentences(systemWords(s)),
		Title: "Its " + atlas.HowMany(len(in), "structure"), Structures: d.Ways(d.firstOf(s, in)), Processes: d.Ways(d.processesOf(s, in)),
	}
	if s.Ours {
		page.Says = append(page.Says, oursSays)
	}
	if s.Lacks != "" {
		page.Says = append(page.Says, s.Lacks)
	}
	return page
}

// firstOf are the structures of a system: those its own words lead to, then those with a picture,
// then the rest.
func (d *Desk) firstOf(s *body.System, in []*body.Structure) (out []things.Ref) {
	rank := func(x *body.Structure) int {
		of := things.Ref{Kind: things.Structure, ID: x.ID}
		if at := slices.Index(s.Leads, of); at >= 0 {
			return at
		}
		if x.Alone != "" {
			return len(s.Leads)
		}
		return len(s.Leads) + 1
	}
	sorted := slices.Clone(in)
	slices.SortStableFunc(sorted, func(a, b *body.Structure) int { return cmp.Compare(rank(a), rank(b)) })
	for _, x := range sorted {
		out = append(out, things.Ref{Kind: things.Structure, ID: x.ID})
	}
	return out
}

// processesOf are the processes joined to a system: those its own words lead to, then those that
// lead to at least so many of its structures, the most first.
func (d *Desk) processesOf(s *body.System, in []*body.Structure) (out []things.Ref) {
	const joined = 2
	for _, id := range things.Of(things.Process, s.Leads) {
		out = append(out, things.Ref{Kind: things.Process, ID: id})
	}
	type counted struct {
		of   things.Ref
		many int
	}
	var some []counted
	for _, p := range d.Processes.All() {
		of := counted{of: things.Ref{Kind: things.Process, ID: p.ID}}
		leads := things.Of(things.Structure, p.Leads)
		for _, x := range in {
			if slices.Contains(leads, x.ID) {
				of.many++
			}
		}
		if of.many >= joined && !slices.Contains(out, of.of) {
			some = append(some, of)
		}
	}
	slices.SortStableFunc(some, func(a, b counted) int { return b.many - a.many })
	for _, c := range some {
		out = append(out, c.of)
	}
	return out
}

// SeeAllOfIt lists the structures of the system showing: its system alone is then chosen.
func (d *Desk) SeeAllOfIt() {
	at := &d.page.Systems
	at.View, at.Choice = AllStructures, StructureChoice{Systems: 1 << d.Body.Systems.Place(at.System)}
}
