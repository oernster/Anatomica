package body

import (
	"slices"

	"remarkablepro-common/domain/cited"
)

// Difference is what a source tells of how a structure differs from one body to another (FR-101): Of
// is its ID, Sort one of Sorts. Share is how many of a hundred the sentence gives, 0 where it gives
// no one share.
type Difference struct {
	Of, Sort string
	Share    float64
	Words    cited.Words
}

// Sorts are what the differences are of, in their order.
var Sorts = []string{"Bones and teeth", "Muscles", "Vessels and nerves", "Organs", "Eye, nose, hair"}

// Differing are those of a sort in the order of the data; all of them where that is empty.
func (l *List) Differing(sort string) (out []Difference) {
	for _, d := range l.differences {
		if sort == "" || d.Sort == sort {
			out = append(out, d)
		}
	}
	return out
}

// DifferenceOf is that of a structure; nil where no source tells of one.
func (l *List) DifferenceOf(id string) *Difference {
	i := slices.IndexFunc(l.differences, func(d Difference) bool { return d.Of == id })
	if i < 0 {
		return nil
	}
	return &l.differences[i]
}
