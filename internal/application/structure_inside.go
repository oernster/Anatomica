package application

import (
	"slices"

	"remarkablepro-common/application/atlas"

	"anatomica/internal/domain/body"
	"anatomica/internal/domain/things"
)

// cutOf is the picture of a structure cut open: one whose every hollow is a part of it; nil where
// the models hold none.
func (d *Desk) cutOf(s *body.Structure) *body.View {
	for i := range d.Body.Views.All() {
		v := &d.Body.Views.All()[i]
		hollows, own := 0, 0
		for _, p := range v.Parts {
			if p.Hollow {
				hollows++
				own += oneIf(slices.Contains(p.Of, s.ID) && p.Of[0] != s.ID)
			}
		}
		if v.Cut && hollows > 0 && own == hollows {
			return v
		}
	}
	return nil
}

// insideOf are the structures of what a cut shows that have words: those of the hollows first, then
// the others that the wall of a hollow is named by.
func (d *Desk) insideOf(s *body.Structure) (out []*body.Structure) {
	v := d.cutOf(s)
	for _, hollow := range []bool{true, false} {
		for i := range v.Parts {
			p := &v.Parts[i]
			if p.Hollow != hollow || len(p.Of) == 0 || !slices.Contains(p.Of[1:], s.ID) {
				continue
			}
			if x := d.Body.One(p.Of[0]); len(x.Words) > 0 && !slices.Contains(out, x) {
				out = append(out, x)
			}
		}
	}
	return out
}

// ToldInside is what is told of a part of what is cut open.
type ToldInside struct {
	Name      string
	Sentences []string
}

// InsidePage is a structure cut open (FR-043): its picture with every part that may be named and
// what is told of each that is not told of another. Process is the first process it leads to; empty
// for none.
type InsidePage struct {
	Shown   ThingShown
	Told    []ToldInside
	Process string
}

// TheInside is the one showing.
func (d *Desk) TheInside() InsidePage {
	s := d.theStructure()
	page := InsidePage{Shown: d.modelShown(d.FigureOf(d.cutOf(s).ID), s, notAtAll)}
	inside, told := d.insideOf(s), map[string]int{}
	for _, x := range inside {
		for _, words := range allSentences(x.Words) {
			told[words]++
		}
	}
	for _, x := range inside {
		all := allSentences(x.Words)
		own := slices.DeleteFunc(slices.Clone(all), func(words string) bool { return told[words] > 1 })
		if len(own) == 0 {
			own = all
		}
		page.Told = append(page.Told, ToldInside{Name: x.Name, Sentences: own})
	}
	if ways := d.structureProcess(s); len(ways) > 0 {
		page.Process = ways[0].Name
	}
	return page
}

func (d *Desk) structureProcess(s *body.Structure) atlas.Ways {
	var of []things.Ref
	for _, id := range things.Of(things.Process, s.Leads) {
		of = append(of, things.Ref{Kind: things.Process, ID: id})
	}
	return d.Ways(of)
}

// SeeInside opens the structure showing; SeeItsProcess goes to how it works.
func (d *Desk) SeeInside()     { d.page.Systems.View = CutOpen }
func (d *Desk) SeeItsProcess() { d.structureProcess(d.theStructure())[0].See() }
