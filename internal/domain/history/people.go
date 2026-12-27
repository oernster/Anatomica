package history

import (
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/keyed"
)

// Portrait is a picture of somebody. Later says that it was imagined after their time (FR-072).
type Portrait struct {
	Picture cited.Picture
	Later   bool
	About   string
}

// Person is one of those who found out how the body is made. Life is when they lived as their
// source prints it, empty where it is not known; Portrait is nil where none is held.
type Person struct {
	ID, Name, Role, Region, Life string
	Words                        []cited.Words
	Article                      string
	Portrait                     *Portrait
}

// Homes are the parts of the world people are listed by (FR-070).
var Homes = []string{"Europe", "Middle East and Central Asia", "South Asia", "East Asia", "Southeast Asia", "Africa", "North America", "Latin America"}

// People is all of them, by when they lived.
type People struct{ *keyed.List[Person] }

// NewPeople is a list of people.
func NewPeople(all []Person) *People {
	return &People{keyed.New(all, func(p *Person) string { return p.ID })}
}

// From are those of a part of the world.
func (l *People) From(region string) []*Person {
	return l.Where(func(p *Person) bool { return p.Region == region })
}
