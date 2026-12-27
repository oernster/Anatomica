// Package tissues is what the body is made of, from the tissue to the molecule, with what is
// seen of it through a microscope.
package tissues

import (
	"slices"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/keyed"

	"anatomica/internal/domain/things"
)

// Kinds are the four sizes, the largest first (FR-051).
var Kinds = []things.Kind{things.Tissue, things.Cell, things.Part, things.Molecule}

// Groups are where cells work, in the order they are listed. The headings are this app's own; each
// cell stands under the one its own words tell of.
var Groups = []string{
	"Blood and defence", "Nerves and brain", "Senses", "Bone, cartilage and fat", "Muscle", "Skin", "Gut, liver and pancreas", "Lungs and vessels", "Kidneys and glands", "Eggs and sperm", "Early cells",
}

// Entry is a tissue, a cell, a part of a cell or a molecule. Group is the place of a cell's in
// Groups; Micrograph the ID of its photograph, empty for none (FR-056).
type Entry struct {
	ID         string
	Kind       things.Kind
	Name       string
	Also       []string
	Group      int
	Micrograph string
	Words      []cited.Words
	Article    string
	Leads      []things.Ref
}

// Micrograph is a photograph through a microscope. Whose says whose tissue it is; else that its
// source does not say (FR-053). Bar is the length of the bar drawn in it and Micrometres how wide
// the whole picture is, which holds for no part of it; both are empty where they are not known
// (FR-054, FR-055). Guessed says that the source does not name the microscope. Apart is one that
// stands behind the reader's choice (FR-011). Structure is the one it is of, empty for none.
type Micrograph struct {
	ID, Shows, Whose, Stain, Microscope string
	Guessed                             bool
	Bar                                 string
	Micrometres                         float64
	Apart                               bool
	Structure                           string
	Picture                             cited.Picture
}

// Step is one of the seven from the body to the molecule (FR-050). Of is what it is, nil for the
// body itself; Joins is the sentence of a source that leads to the next one, nil for the last. It
// is shown by a picture of a model, by a micrograph or by neither.
type Step struct {
	ID, Name         string
	Of               *things.Ref
	Joins            *cited.Words
	View, Micrograph string
}

// List is all of them.
type List struct {
	*keyed.List[Entry]
	Micrographs *keyed.List[Micrograph]
	Steps       []Step
}

// New is a list of them.
func New(all []Entry, micrographs []Micrograph, steps []Step) *List {
	return &List{keyed.New(all, func(e *Entry) string { return e.ID }), keyed.New(micrographs, func(m *Micrograph) string { return m.ID }), steps}
}

// Of are those of a kind. Cells are in their groups, group by group.
func (l *List) Of(kind things.Kind) []*Entry {
	out := l.Where(func(e *Entry) bool { return e.Kind == kind })
	slices.SortStableFunc(out, func(a, b *Entry) int { return a.Group - b.Group })
	return out
}

// Showing are the micrographs of a structure.
func (l *List) Showing(structure string) []*Micrograph {
	return l.Micrographs.Where(func(m *Micrograph) bool { return structure != "" && m.Structure == structure })
}
