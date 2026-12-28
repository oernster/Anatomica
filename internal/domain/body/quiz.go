package body

import "slices"

// Ask is a structure a quiz may ask for with the picture it is asked in (FR-103).
type Ask struct{ Structure, View string }

// The systems whose structures a quiz may ask for alone.
const (
	Skeletal = "skeletal"
	Muscular = "muscular"
)

// Sort is what a quiz asks for.
type Sort int

// The sorts of it. Each structure is of one beside Any.
const (
	Any Sort = iota
	Bones
	Muscles
	Rest
	AskSorts // how many there are
)

// AsksOf are those of a sort.
func (l *List) AsksOf(sort Sort) (out []Ask) {
	for _, a := range l.asks {
		if sort == Any || l.sortOf(a.Structure) == sort {
			out = append(out, a)
		}
	}
	return out
}

// Asks are all of them.
func (l *List) Asks() []Ask { return l.asks }

func (l *List) sortOf(structure string) Sort {
	switch in := l.One(structure).Systems; {
	case slices.Contains(in, Skeletal):
		return Bones
	case slices.Contains(in, Muscular):
		return Muscles
	}
	return Rest
}
