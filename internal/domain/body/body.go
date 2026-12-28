// Package body is the structures of the human body with the systems and the regions they
// belong to and the pictures of the body models.
package body

import (
	"slices"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/keyed"

	"anatomica/internal/domain/things"
)

// Division is a part of a system that has words of its own.
type Division struct {
	Name    string
	Words   []cited.Words
	Article string
}

// System is one of the body's. Ours says that it is a group made by this app, which no source
// names (FR-035). View is the picture of its parts in the models, Micrograph the ID of one through
// the microscope where the models hold none; both are empty where there is neither. Lacks is what
// the models do not hold of it (FR-031).
type System struct {
	ID, Name                string
	Ours                    bool
	View, Micrograph, Lacks string
	Words                   []cited.Words
	Article                 string
	Divisions               []Division
	Leads                   []things.Ref
}

// Layer is one of a region's, from the outermost or the first drawn, with its picture (FR-038).
type Layer struct{ Name, View string }

// Region is a part of the body from outside. Tells is the structure whose words tell of it.
type Region struct {
	ID, Name, Tells string
	Layers          []Layer
}

// Fact is a figure or a name from an article's box, as "Insertion".
type Fact struct{ Name, Says string }

// Structure is one of the body's parts by its plain English name.
type Structure struct {
	ID, Name string
	Also     []string // other English names
	// Systems and Regions are those both sources of names put it in; it is part of PartOf.
	Systems, Regions, PartOf []string
	// Unplaced says that its sources put it in no system or do not agree (FR-037).
	Unplaced bool
	// Alone is the picture of it by itself from the front: BackOf is the same from the back.
	// Among is the figure it shows best in. All are empty where the models do not hold it;
	// Unshown says why where they hold a part that is not the thing itself.
	Alone, Among, Unshown string
	Words                 []cited.Words
	Article               string
	Facts                 []Fact
	FactsFrom             *cited.Source
	// Differs names what the sources do not agree on: none of it is given (FR-033).
	Differs []string
	Leads   []things.Ref
}

// backwards ends the name of a picture seen from the back.
const backwards = "_back"

// BackOf is the picture of the same thing from the back.
func BackOf(view string) string { return view + backwards }

// Reproductive is the system whose structures are never the day's (FR-022).
const Reproductive = "reproductive"

// List is the structures in their order with all they belong to.
type List struct {
	*keyed.List[Structure]
	Systems *keyed.List[System]
	Regions *keyed.List[Region]
	Views   *keyed.List[View]

	differences []Difference
	asks        []Ask
}

// New is a list of all of them.
func New(all []Structure, systems []System, regions []Region, views []View, differences []Difference, asks []Ask) *List {
	return &List{
		keyed.New(all, func(s *Structure) string { return s.ID }), keyed.New(systems, func(s *System) string { return s.ID }),
		keyed.New(regions, func(r *Region) string { return r.ID }), keyed.New(views, func(v *View) string { return v.ID }), differences, asks,
	}
}

// In are the structures of a system; At those of a region; NowhereElse those in no system.
func (l *List) In(system string) []*Structure {
	return l.Where(func(s *Structure) bool { return slices.Contains(s.Systems, system) })
}

func (l *List) At(region string) []*Structure {
	return l.Where(func(s *Structure) bool { return slices.Contains(s.Regions, region) })
}

func (l *List) InNoSystem() []*Structure {
	return l.Where(func(s *Structure) bool { return len(s.Systems) == 0 })
}

// PartsOf are the structures that are part of another.
func (l *List) PartsOf(id string) []*Structure {
	return l.Where(func(s *Structure) bool { return slices.Contains(s.PartOf, id) })
}

// leastTold is how many sentences a structure of the day has at least.
const leastTold = 2

// ForADay are those that may be the structure of the day: with a picture of a model, with words
// enough and none of the reproductive system (FR-022).
func (l *List) ForADay() []*Structure {
	return l.Where(func(s *Structure) bool {
		told := 0
		for _, w := range s.Words {
			told += len(w.Sentences)
		}
		return s.Alone != "" && told >= leastTold && !slices.Contains(s.Systems, Reproductive)
	})
}
