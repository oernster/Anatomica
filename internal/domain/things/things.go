// Package things is what the app has pages of and how one of them names another.
package things

// Kind is what sort of thing it is. What is kept has its word, so none is renamed.
type Kind string

// The kinds.
const (
	System     Kind = "system"
	Region     Kind = "region"
	Structure  Kind = "structure"
	Tissue     Kind = "tissue"
	Cell       Kind = "cell"
	Part       Kind = "part" // of a cell
	Molecule   Kind = "molecule"
	Process    Kind = "process"
	Moment     Kind = "moment"
	Person     Kind = "person"
	Plate      Kind = "plate"
	Way        Kind = "way" // of seeing inside
	Term       Kind = "term"
	Experiment Kind = "experiment"
)

// Named are the kinds in the order they are listed, each with the word a reader sees.
var Named = []struct {
	Kind
	Word string
}{
	{System, "System"}, {Region, "Region"}, {Structure, "Structure"}, {Tissue, "Tissue"}, {Cell, "Cell"}, {Part, "Cell part"}, {Molecule, "Molecule"}, {Process, "Process"},
	{Moment, "Moment"}, {Person, "Person"}, {Plate, "Plate"}, {Way, "Way of seeing"}, {Term, "Term"}, {Experiment, "Experiment"},
}

// Word is the kind as a reader sees it; empty for one there is none of.
func (k Kind) Word() string {
	for _, n := range Named {
		if n.Kind == k {
			return n.Word
		}
	}
	return ""
}

// Ref names a thing.
type Ref struct {
	Kind Kind
	ID   string
}

// Of are the IDs of those of one kind among some, in their order.
func Of(kind Kind, some []Ref) (out []string) {
	for _, r := range some {
		if r.Kind == kind {
			out = append(out, r.ID)
		}
	}
	return out
}
