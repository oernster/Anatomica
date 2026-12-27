package application

import (
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"

	"anatomica/internal/domain/body"
	"anatomica/internal/domain/things"
)

// ListedStructure is a line of a list of structures.
type ListedStructure struct{ Name, Under string }

// StructuresPage is a list of structures (FR-037, FR-039). First is the place of the one last
// looked at; Said is a line under the list: what it is chosen by or what is in it. None is said
// where it has nothing (FR-040). Chooses says that what is listed may be chosen, OfOne that they are
// the parts of one structure.
type StructuresPage struct {
	Of             []ListedStructure
	First          int
	Said, None     string
	Chooses, OfOne bool
}

const (
	unplacedSays = "Two sources of names have to agree before a structure is put in a system. These stand in none."
	noneAgree    = "its sources put it in no system"
	disagree     = "its sources do not agree"
	regionless   = "no region given"
)

// listedStructures are the structures of the list showing: the parts of the one last looked at, those in no
// system or those of the choice.
func (d *Desk) listedStructures() []*body.Structure {
	switch at := d.page.Systems; at.View {
	case InNoSystem:
		return structuresByName(d.Body.InNoSystem())
	case StructureParts:
		return structuresByName(d.Body.PartsOf(at.Structure))
	}
	return d.structuresFitting(d.page.Systems.Choice)
}

// TheStructures is the list showing.
func (d *Desk) TheStructures() StructuresPage {
	at, some := d.page.Systems, d.listedStructures()
	page := StructuresPage{Chooses: at.View == AllStructures, OfOne: at.View == StructureParts}
	for i, s := range some {
		under := d.regionsInShort(s)
		if at.View == InNoSystem {
			under = whyUnplaced(s)
		}
		page.Of = append(page.Of, ListedStructure{Name: s.Name, Under: under})
		if s.ID == at.Structure {
			page.First = i
		}
	}
	switch {
	case at.View == InNoSystem:
		page.Said = unplacedSays
	case at.View == StructureParts:
		page.Said = "The parts of: " + d.Body.One(at.Structure).Name + "."
	case len(some) == 0:
		page.None = noneFit
	case d.oneSystem() == nil && at.Choice != StructureChoice{}:
		page.Said = "Chosen: " + d.structuresChosenBy() + "."
	}
	return page
}

// whyUnplaced says why a structure stands in no system (FR-037).
func whyUnplaced(s *body.Structure) string {
	if s.Unplaced {
		return noneAgree
	}
	return disagree
}

// regionsInShort are the regions of a structure in one line.
func (d *Desk) regionsInShort(s *body.Structure) string {
	const most = 3
	names := d.regionNames(s)
	switch {
	case len(names) == 0:
		return regionless
	case len(names) > most:
		return atlas.HowMany(len(names), "region")
	}
	return strings.Join(names, ", ")
}

// regionNames are the regions of a structure; systemNames its systems.
func (d *Desk) regionNames(s *body.Structure) (out []string) {
	for _, id := range s.Regions {
		out = append(out, d.Body.Regions.One(id).Name)
	}
	return out
}

func (d *Desk) systemNames(s *body.Structure) (out []string) {
	for _, id := range s.Systems {
		out = append(out, d.Body.Systems.One(id).Name)
	}
	return out
}

// SeeListed shows the page of the structure in a place of the list showing.
func (d *Desk) SeeListed(i int) {
	d.See(things.Ref{Kind: things.Structure, ID: d.listedStructures()[i].ID})
}

// structureStepped is the structure n places after one: in the list of the choice where it stands there,
// else among all of them. It goes round at both ends.
func (d *Desk) structureStepped(id string, n int) string {
	is := func(s *body.Structure) bool { return s.ID == id }
	some := d.structuresFitting(d.page.Systems.Choice)
	at := slices.IndexFunc(some, is)
	if at < 0 {
		some = d.structuresFitting(StructureChoice{})
		at = slices.IndexFunc(some, is)
	}
	return some[((at+n)%len(some)+len(some))%len(some)].ID
}
