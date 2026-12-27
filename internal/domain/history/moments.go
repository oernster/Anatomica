// Package history is how people came to know the body: what happened and when, who they were and
// the plates they left.
package history

import (
	"slices"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/keyed"

	"anatomica/internal/domain/things"
)

// Moment is something that happened. Date is as its source prints it; Year is where it stands among
// the others, below 0 before our era, never shown as its date. Place is empty where the sentence
// gives none. Contested says that the sources do not settle it, which its words tell (FR-068);
// Error that what was found is known to be wrong. Apart is one that stands behind the reader's
// choice (FR-011).
type Moment struct {
	ID, Label, Date, Place, Region, Sort string
	Year                                 int
	Words                                []cited.Words
	Article                              string
	People                               []string
	Contested, Error, Apart              bool
	Leads                                []things.Ref
}

// World is the part of the world of what belongs to none of them.
const World = "the world"

// Regions are the parts of the world, one line of time for each (FR-066).
var Regions = []string{"Europe", "Middle East and Central Asia", "East Asia", "South Asia", "Africa", "North America", "Oceania", World}

// Sorts are the sorts of moment, none written for another (FR-065).
var Sorts = []string{"published", "observed", "dissected", "experiment", "law", "founded", "named", "prize given"}

// Line is the moments in their order.
type Line struct{ *keyed.List[Moment] }

// NewLine is a line of moments.
func NewLine(all []Moment) *Line {
	return &Line{keyed.New(all, func(m *Moment) string { return m.ID })}
}

// Of are the moments somebody has a part in; In those of a part of the world.
func (l *Line) Of(person string) []*Moment {
	return l.Where(func(m *Moment) bool { return slices.Contains(m.People, person) })
}

func (l *Line) In(region string) []*Moment {
	return l.Where(func(m *Moment) bool { return m.Region == region })
}
