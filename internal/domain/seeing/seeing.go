// Package seeing is how one sees into a body, with the terms anatomists use.
package seeing

import (
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/keyed"

	"anatomica/internal/domain/things"
)

// Says is a sentence of a source with what it tells of, in words of this app.
type Says struct {
	Tells string
	Words cited.Words
}

// Way is one of the ways of seeing inside (FR-080).
type Way struct {
	ID, Name string
	Says     []Says
	Leads    []things.Ref
}

// Term is a word of anatomists with what it means. Sort is what sort of word it is.
type Term struct {
	ID, Name, Sort string
	Words          []cited.Words
	Article        string
}

// List is the ways; Terms the words.
type List struct {
	*keyed.List[Way]
	Terms *keyed.List[Term]
}

// New is a list of ways and terms.
func New(all []Way, terms []Term) *List {
	return &List{keyed.New(all, func(w *Way) string { return w.ID }), keyed.New(terms, func(t *Term) string { return t.ID })}
}
