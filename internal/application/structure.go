package application

import (
	"cmp"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/text"

	"anatomica/internal/domain/body"
	"anatomica/internal/domain/things"
)

// OnAStructure reports whether the page of one structure or of some side by side is showing.
func (d *Desk) OnAStructure() bool {
	return d.page.Subject == Systems && d.page.Systems.View.ofAStructure()
}

// structureTopic is the desk as those pages use it. What is of the whole subject is systemsTopic's.
type structureTopic struct{ systemsTopic }

const besideTitle = "Side by side"

func (t structureTopic) Heading() string {
	s := t.theStructure()
	switch t.page.Systems.View {
	case CutOpen:
		return "The " + strings.ToLower(s.Name) + " cut open"
	case SideBySide, PickStructure:
		return besideTitle
	}
	return s.Name
}

func (t structureTopic) Called() string {
	if t.page.Systems.View != SideBySide {
		return t.Heading()
	}
	var names []string
	for _, s := range t.structuresBeside() {
		names = append(names, s.Name)
	}
	return atlas.InARow(names) + " " + strings.ToLower(besideTitle)
}

// Basis is the word for what is showing (FR-002): a structure the models do not hold has words
// alone.
func (t structureTopic) Basis() string {
	switch t.page.Systems.View {
	case StructureParts, StructureFacts:
		return sourced
	case OneStructure:
		if shown := t.structureShown(t.theStructure()); len(shown) > 0 {
			return shown[t.page.Systems.Picture].basis()
		}
		return sourced
	}
	return modelled
}

func (t structureTopic) Credits() string {
	at, s := t.page.Systems, t.theStructure()
	var shown []ThingShown
	of := []*body.Structure{s}
	switch at.View {
	case StructureParts:
		return listSource
	case StructureFacts:
		return t.wordsAndFacts(of)
	case CutOpen:
		shown, of = []ThingShown{{Figure: t.FigureOf(t.cutOf(s).ID)}}, t.insideOf(s)
	case SideBySide:
		of = t.structuresBeside()
		for _, x := range of {
			shown = append(shown, ThingShown{Figure: t.FigureOf(x.Alone)})
		}
	case PickStructure:
		return "Model: " + t.FigureOf(s.Alone).Credit + "."
	default:
		if all := t.structureShown(s); len(all) > 0 {
			shown = all[at.Picture : at.Picture+1]
		}
	}
	return strings.TrimSpace(t.picturedBy(shown...) + t.wordsAndFacts(of))
}

// wordsAndFacts credits what is told of some structures; empty where nothing is.
func (t structureTopic) wordsAndFacts(of []*body.Structure) string {
	var all []cited.Words
	what := "Words"
	for _, s := range of {
		if t.page.Systems.View == OneStructure {
			all = append(all, everyWord(t.Desk.Body, s)...)
		} else {
			all = append(all, s.Words...)
		}
		if s.FactsFrom != nil {
			all, what = append(all, cited.Words{From: *s.FactsFrom}), "Words and facts"
		}
	}
	if len(all) == 0 {
		return listSource
	}
	return what + ": " + wordsLine(all) + "."
}

// Lead goes to the list of structures the reader chose; from what is about a structure's page back
// to that.
func (t structureTopic) Lead() { t.page.Systems.View = AllStructures }

// Step goes to the structure before or after in that list (FR-039).
func (t structureTopic) Step(n int) {
	at := &t.page.Systems
	at.View, at.Structure, at.Picture = OneStructure, t.structureStepped(at.Structure, n), 0
}

// theStructure is the structure last looked at.
func (d *Desk) theStructure() *body.Structure { return d.Body.One(d.page.Systems.Structure) }

// StructurePage is a page of one structure (FR-041, FR-042). Pictures are all that show it and Now
// the one showing. Muscle says that it has an action, so that its facts lead.
// Says is what is told of the models and of the sources; None stands for its sentences where
// no source was read.
type StructurePage struct {
	Muscle          bool
	Pictures        []ThingShown
	Now             int
	Rows            []atlas.Row
	Says, Sentences []string
	None            string
	Parts           []string // the names of those it has
	Leads           atlas.Ways
	Cut, Compares   bool
	Article         bool // it has one to read
	Differs         *Differing
}

// The names of the rows that are no fact of an article.
const (
	systemRow = "System"
	regionRow = "Region"
	partRow   = "Part of"
)

const nothingRead = "No source was read for it: its names and its place are all there is."

// ofAMuscle is the fact that only a muscle has: a bone too has the origins and insertions of
// others.
const ofAMuscle = "Action"

// TheStructure is the one showing.
func (d *Desk) TheStructure() StructurePage {
	s := d.theStructure()
	page := StructurePage{
		Pictures: d.structureShown(s), Now: d.page.Systems.Picture, Rows: d.structureRows(s), Sentences: allSentences(s.Words),
		Differs: d.differs(d.Body.DifferenceOf(s.ID)), Leads: d.Ways(d.structureLeads(s)), Cut: d.cutOf(s) != nil, Compares: s.Alone != "" && len(d.mayStand(s)) > 0, Article: d.Article() != "",
	}
	for _, f := range s.Facts {
		page.Muscle = page.Muscle || f.Name == ofAMuscle
	}
	if len(page.Sentences) == 0 {
		page.None = nothingRead
	}
	for _, x := range d.structureParts(s) {
		page.Parts = append(page.Parts, x.Name)
	}
	if s.Alone == "" {
		page.Says = append(page.Says, cmp.Or(s.Unshown, text.Capital(NotInModels)+"."))
	}
	if words := sourcesDiffer(s.Differs); words != "" {
		page.Says = append(page.Says, words)
	}
	return page
}

// structureRows are where a structure belongs, then its facts.
func (d *Desk) structureRows(s *body.Structure) []atlas.Row {
	system := strings.Join(d.systemNames(s), ", ")
	rows := []atlas.Row{
		atlas.Plain(systemRow, cmp.Or(system, "in none: "+whyUnplaced(s))),
		atlas.Plain(regionRow, cmp.Or(strings.Join(d.regionNames(s), ", "), regionless)),
	}
	var wholes []string
	for _, id := range s.PartOf {
		wholes = append(wholes, d.NameOf(ofStructure(id)))
	}
	if len(wholes) > 0 {
		rows = append(rows, atlas.Plain(partRow, strings.Join(wholes, ", ")))
	}
	for _, f := range s.Facts {
		rows = append(rows, atlas.Plain(f.Name, f.Says))
	}
	return rows
}

// sourcesDiffer says on what the sources of a structure do not agree, none of which is shown (FR-033).
func sourcesDiffer(on []string) string {
	if len(on) == 0 {
		return ""
	}
	plain := map[string]string{"Comes from": "what it comes from", "Drains to": "what it drains to", "Serves": "what it serves"}
	var words []string
	for _, what := range on {
		words = append(words, cmp.Or(plain[what], "the "+strings.ToLower(what)))
	}
	return "Sources differ on " + atlas.InARow(words) + ": none is given."
}

// structureParts are the parts of a structure: those in the models first, each in the order of the data.
func (d *Desk) structureParts(s *body.Structure) []*body.Structure {
	parts := d.Body.PartsOf(s.ID)
	slices.SortStableFunc(parts, func(a, b *body.Structure) int { return cmp.Compare(oneIf(a.Alone == ""), oneIf(b.Alone == "")) })
	return parts
}

func oneIf(is bool) int {
	if is {
		return 1
	}
	return 0
}

// structureLeads is what a structure leads to but for its parts, which stand apart: the wholes it is part
// of come first.
func (d *Desk) structureLeads(s *body.Structure) (out []things.Ref) {
	for _, id := range s.PartOf {
		out = append(out, ofStructure(id))
	}
	for _, r := range s.Leads {
		part := r.Kind == things.Structure && slices.Contains(d.Body.One(r.ID).PartOf, s.ID)
		if !part && !slices.Contains(out, r) {
			out = append(out, r)
		}
	}
	return out
}

// SeePartOfIt shows the page of a part of the structure showing.
func (d *Desk) SeePartOfIt(i int) { d.See(ofStructure(d.structureParts(d.theStructure())[i].ID)) }

// SeeItsParts lists its parts; SeeItsFacts all that is held of it; SeeWhole goes back to it.
func (d *Desk) SeeItsParts() { d.page.Systems.View = StructureParts }
func (d *Desk) SeeItsFacts() { d.page.Systems.View = StructureFacts }
func (d *Desk) SeeWhole()    { d.page.Systems.View = OneStructure }

// StructureHeld is everything held of a structure, in groups.
func (d *Desk) StructureHeld() []atlas.Group {
	s := d.theStructure()
	rows := d.structureRows(s)
	belongs := len(rows) - len(s.Facts)
	out := []atlas.Group{{Title: "Where it belongs", Rows: rows[:belongs]}}
	if len(s.Facts) > 0 {
		out = append(out, atlas.Group{Title: "What its article gives", Rows: rows[belongs:]})
	}
	return out
}
