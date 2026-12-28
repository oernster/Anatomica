package application

import (
	"strings"

	"remarkablepro-common/application/atlas"

	"anatomica/internal/domain/body"
	"anatomica/internal/domain/things"
)

// SystemsView is a page of this subject. What is kept has its number, so a new one goes at the
// end.
type SystemsView int

const (
	AllSystems SystemsView = iota
	OneSystem
	InNoSystem    // the structures in none (FR-037)
	AllStructures // those of the choice
	Choosing      // what they are chosen by
	OneStructure
	CutOpen
	SideBySide
	PickStructure  // asks which structure stands beside the others
	StructureParts // the parts of one in a list
	StructureFacts // every fact of one with all it belongs to
	HowBodiesDiffer
	systemsViews
)

// MostBeside is how many structures stand beside the one compared (FR-044).
const MostBeside = 2

// StructureChoice is what the list of structures is chosen by (FR-039): a bit for each system and
// for each region, by their places in the data. Unplaced are those with no region, Unpictured those
// the models do not hold.
type StructureChoice struct {
	Systems, Regions     uint32
	Pictured             bool
	Unplaced, Unpictured bool
}

// SystemsAt is where the reader is among the systems. System and Structure are the IDs of those
// last looked at; Beside those beside it, empty for none; Place is the one that another is being
// picked for. Back shows those side by side from the back. Picture is which of a structure's
// pictures shows.
type SystemsAt struct {
	View              SystemsView
	Sort              int // of the differences: 0 for all of them, else the place among body.Sorts after it
	System, Structure string
	Choice            StructureChoice
	Beside            [MostBeside]string
	Place             int
	Back              bool
	Picture           int
}

// ofAStructure reports whether a page is one structure's or shows structures side by side.
func (v SystemsView) ofAStructure() bool { return v >= OneStructure && v <= StructureFacts }

// ofOne reports whether it is about one structure alone.
func (v SystemsView) ofOne() bool { return v.ofAStructure() && v != SideBySide && v != PickStructure }

func (at SystemsAt) shown() things.Ref {
	switch {
	case at.View == OneSystem:
		return things.Ref{Kind: things.System, ID: at.System}
	case at.View.ofOne():
		return things.Ref{Kind: things.Structure, ID: at.Structure}
	}
	return things.Ref{}
}

func (at SystemsAt) with(from SystemsAt) SystemsAt {
	switch at.View = from.View; {
	case at.View == OneSystem:
		at.System = from.System
	case at.View == AllStructures || at.View == Choosing:
		at.Choice = from.Choice
	case at.View == HowBodiesDiffer:
		at.Sort = from.Sort
	case at.View.ofOne():
		at.Structure, at.Picture = from.Structure, from.Picture
	case at.View.ofAStructure():
		at.Structure, at.Beside, at.Place, at.Back = from.Structure, from.Beside, from.Place, from.Back
	}
	return at
}

// systemsTopic is the desk as this subject uses it.
type systemsTopic struct{ ofSubject }

// The titles of the pages about no one thing.
const (
	unplacedTitle   = "In no system"
	structuresTitle = "Structures"
	chooseTitle     = "Choose"
	listSource      = "Names, regions and what is part of what: Uberon, FMA, Human Reference Atlas."
	chooseSource    = "Systems and regions: Uberon, FMA, Human Reference Atlas. Shapes: BodyParts3D, Voxel-Man."
)

func (t systemsTopic) Heading() string {
	switch t.page.Systems.View {
	case InNoSystem:
		return unplacedTitle
	case AllStructures:
		return t.structuresTitled()
	case Choosing:
		return chooseTitle
	case HowBodiesDiffer:
		return differTitle
	}
	return t.ofSubject.Heading()
}

// Called is the name of a bookmark, which for a list says what it is chosen by.
func (t systemsTopic) Called() string {
	name := t.Heading()
	if at := t.page.Systems; at.View == HowBodiesDiffer && at.Sort > 0 {
		return name + ": " + body.Sorts[at.Sort-1]
	}
	if said := t.structuresChosenBy(); said != "" && t.page.Systems.View == AllStructures && name == structuresTitle {
		return name + ": " + said
	}
	return name
}

// Basis is the word for what is showing (FR-002).
func (t systemsTopic) Basis() string {
	if at := t.page.Systems; at.View == OneSystem {
		return t.systemShown(t.Desk.Body.Systems.One(at.System)).basis()
	}
	return sourced
}

func (t systemsTopic) Credits() string {
	switch at := t.page.Systems; at.View {
	case OneSystem:
		s := t.Desk.Body.Systems.One(at.System)
		return t.picturedBy(t.systemShown(s)) + "Words: " + wordsLine(systemWords(s)) + "."
	case InNoSystem, AllStructures:
		return listSource
	case Choosing:
		return chooseSource
	case HowBodiesDiffer:
		return t.differCredits()
	}
	var all []ThingShown
	for i := range t.Desk.Body.Systems.All() {
		all = append(all, t.systemShown(&t.Desk.Body.Systems.All()[i]))
	}
	return "Names: Uberon, FMA, Human Reference Atlas. " + strings.TrimSpace(t.picturedBy(all...))
}

func (t systemsTopic) Mend(p *Page) {
	at, all := &p.Systems, t.Desk.Body
	there := at.View >= 0 && at.View < systemsViews
	if at.View == OneSystem {
		there = all.Systems.One(at.System) != nil
	}
	if at.View.ofAStructure() {
		there = all.One(at.Structure) != nil && at.Place >= 0 && at.Place < MostBeside
	}
	for i, id := range at.Beside {
		if !t.ofOneBody(at.Structure, id) || i > 0 && id == at.Beside[0] {
			at.Beside[i] = ""
		}
	}
	if at.Sort < 0 || at.Sort > len(body.Sorts) {
		at.Sort = 0
	}
	at.Choice.Systems &= 1<<len(all.Systems.All()) - 1
	at.Choice.Regions &= 1<<len(all.Regions.All()) - 1
	if !there {
		at.View, at.Place = AllSystems, 0
	}
	if at.View.ofAStructure() {
		t.mendStructure(at, all.One(at.Structure))
	}
}

// mendStructure keeps a page to what its structure has.
func (t systemsTopic) mendStructure(at *SystemsAt, s *body.Structure) {
	if at.Picture < 0 || at.Picture >= max(1, len(t.structureShown(s))) {
		at.Picture = 0
	}
	switch at.View {
	case CutOpen:
		if t.cutOf(s) == nil {
			at.View = OneStructure
		}
	case SideBySide, PickStructure:
		if s.Alone == "" {
			at.View = OneStructure
		}
	}
}

func (t systemsTopic) Enter() { t.page.Systems.View = AllSystems }
func (t systemsTopic) Lead()  { t.Enter() }

func (t systemsTopic) Behind() (heading string, words []string) {
	of := t.told()
	for i := range t.Desk.Body.Systems.All() {
		of = append(of, systemWords(&t.Desk.Body.Systems.All()[i])...)
	}
	heading, words = t.behind(of, namesSource, teachingSource, manSource, noBodyIsAll, bodyIsNobodys, wholeSentences)
	for _, m := range t.slidesHere() {
		words = append(words, pictured(m.Shows, &m.Picture))
	}
	return heading, words
}

// SystemTile is a system among all of them: its name, how many structures it has and what shows
// it.
type SystemTile struct {
	Name, Count string
	Shown       ThingShown
}

// SystemsPage is all the systems with what is said under them (FR-035).
type SystemsPage struct {
	Tiles []SystemTile
	Note  string
}

const coloursSay = "The colours only tell parts apart."

// TheSystems is that page.
func (d *Desk) TheSystems() SystemsPage {
	var page SystemsPage
	var ours []string
	for i := range d.Body.Systems.All() {
		s := &d.Body.Systems.All()[i]
		page.Tiles = append(page.Tiles, SystemTile{Name: s.Name, Count: atlas.HowMany(len(d.Body.In(s.ID)), "structure"), Shown: d.systemShown(s)})
		if s.Ours {
			ours = append(ours, s.Name+" are a group of our own. ")
		}
	}
	shared := d.Body.Where(func(s *body.Structure) bool { return len(s.Systems) > 1 })
	page.Note = atlas.HowMany(len(shared), "structure") + " stand in two systems or more. " + strings.Join(ours, "") + coloursSay
	return page
}

// SeeSystemAt shows the page of the system in a place among them.
func (d *Desk) SeeSystemAt(i int) {
	d.See(things.Ref{Kind: things.System, ID: d.Body.Systems.All()[i].ID})
}
