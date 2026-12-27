package history

import (
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/keyed"

	"anatomica/internal/domain/things"
)

// Wrong is something in a plate that is known to be wrong now (FR-078). About is what: the plate,
// the book it stands in or the idea it shows.
type Wrong struct {
	About string
	Words cited.Words
}

// Plate is an old picture of the body. Date is empty where the year is not known; Year is only
// where it stands among the others. Person is the one of People who made it or whose book it is
// from, empty for none. Animal is what it is of where that is no human being (FR-079). Apart is one
// that stands behind the reader's choice (FR-011).
type Plate struct {
	ID, Shows, Title, Work, Maker, Place, Date string
	Year                                       int
	Person, Animal, Writing                    string
	Apart                                      bool
	Words                                      []cited.Words
	Article                                    string
	Wrong                                      []Wrong
	Picture                                    cited.Picture
	Leads                                      []things.Ref
}

// Plates is all of them in the order of their years.
type Plates struct{ *keyed.List[Plate] }

// NewPlates is a list of plates.
func NewPlates(all []Plate) *Plates {
	return &Plates{keyed.New(all, func(p *Plate) string { return p.ID })}
}

// Of are the plates of a person.
func (l *Plates) Of(person string) []*Plate {
	return l.Where(func(p *Plate) bool { return person != "" && p.Person == person })
}
