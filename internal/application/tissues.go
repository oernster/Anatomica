package application

import (
	"slices"
	"strings"

	"anatomica/internal/domain/things"
	"anatomica/internal/domain/tissues"
)

// TissuesView is a page of this subject. What is kept has its number, so a new one goes at the end.
type TissuesView int

const (
	TheScale TissuesView = iota // from the body to the molecule (FR-050)
	AllOfAKind
	OneEntry
	CloserEntry // a part of its photograph, larger
	EntriesBeside
	PickEntry // asks which one stands beside the one last looked at
	tissuesViews
)

// ofAnEntry reports whether a page needs one that was looked at.
func (v TissuesView) ofAnEntry() bool { return v >= OneEntry && v < tissuesViews }

// TissuesAt is where the reader is in what the body is made of. Kind is the size listed and
// Pictured whether only those with a photograph are; Entry is the ID of the one last looked at,
// which is of the Kind; Beside that of the one beside it.
type TissuesAt struct {
	View     TissuesView
	Kind     things.Kind
	Pictured bool
	Entry    string
	Beside   string
}

// shown is an entry by its ID and its kind, which every page of one has.
func (at TissuesAt) shown() things.Ref {
	if at.View == OneEntry || at.View == CloserEntry {
		return things.Ref{Kind: at.Kind, ID: at.Entry}
	}
	return things.Ref{}
}

func (at TissuesAt) with(from TissuesAt) TissuesAt {
	switch at.View = from.View; at.View {
	case AllOfAKind:
		at.Kind, at.Pictured = from.Kind, from.Pictured
	case OneEntry, CloserEntry, PickEntry:
		at.Kind, at.Entry = from.Kind, from.Entry
	case EntriesBeside:
		at.Kind, at.Entry, at.Beside = from.Kind, from.Entry, from.Beside
	}
	return at
}

// Sizes are what the lists of the four sizes are called, in the order of the sizes.
var Sizes = []string{"Tissues", "Cells", "Cell parts", "Molecules"}

// scaleTitle heads the way from the body to the molecule; besideTitle two entries side by side.
const (
	scaleTitle = "Body to molecule"
)

// tissuesTopic is the desk as this subject uses it.
type tissuesTopic struct{ ofSubject }

// Heading is the size listed on a list of one, else the name of what is showing.
func (t tissuesTopic) Heading() string {
	switch at := t.page.Tissues; at.View {
	case TheScale:
		return scaleTitle
	case AllOfAKind:
		return Sizes[slices.Index(tissues.Kinds, at.Kind)]
	case EntriesBeside:
		return besideTitle
	case PickEntry:
		return t.nameOfEntry(at.Entry) + ": compare with"
	}
	return t.ofSubject.Heading()
}

func (t tissuesTopic) Called() string {
	switch at := t.page.Tissues; at.View {
	case CloserEntry:
		return t.Heading() + ", closer"
	case EntriesBeside:
		return t.nameOfEntry(at.Entry) + " and " + t.nameOfEntry(at.Beside)
	}
	return t.Heading()
}

func (d *Desk) nameOfEntry(id string) string { return d.Tissues.One(id).Name }

// Basis is the word for what is showing (FR-002): a photograph that is kept apart does not show.
func (t tissuesTopic) Basis() string {
	for _, e := range t.looked() {
		if t.microPhoto(e.Micrograph) != nil {
			return microscope
		}
	}
	return sourced
}

// looked are the entries a page is about: one, two side by side or none.
func (d *Desk) looked() (of []*tissues.Entry) {
	switch at := d.page.Tissues; at.View {
	case EntriesBeside:
		of = append(of, d.Tissues.One(at.Entry), d.Tissues.One(at.Beside))
	case OneEntry, CloserEntry:
		of = append(of, d.Tissues.One(at.Entry))
	}
	return of
}

// Credits name the makers of the photographs that a page shows; a list of small ones says where
// they are named.
func (t tissuesTopic) Credits() string {
	switch t.page.Tissues.View {
	case AllOfAKind, PickEntry:
		return "Each photograph is credited on its own page. " + wordsAre
	case TheScale:
		var of []*MicroPhoto
		for _, s := range t.Desk.Tissues.Steps {
			of = append(of, t.microPhoto(s.Micrograph))
		}
		return "Models: " + teachingCredit + ". " + microPhotosBy(of) + wordsAre
	}
	var of []*MicroPhoto
	for _, e := range t.looked() {
		of = append(of, t.microPhoto(e.Micrograph))
	}
	if t.page.Tissues.View == CloserEntry {
		return strings.TrimSpace(microPhotosBy(of))
	}
	return microPhotosBy(of) + t.wordsFrom(wordsAre)
}

func (t tissuesTopic) Mend(p *Page) {
	at, all := &p.Tissues, t.Desk.Tissues
	if !slices.Contains(tissues.Kinds, at.Kind) {
		at.Kind = tissues.Kinds[0]
	}
	if at.View < 0 || at.View >= tissuesViews {
		at.View = TheScale
	}
	if !at.View.ofAnEntry() {
		return
	}
	one := all.One(at.Entry)
	if one == nil {
		at.View = TheScale
		return
	}
	at.Kind = one.Kind
	beside := all.One(at.Beside)
	if at.View == CloserEntry && one.Micrograph == "" || at.View == EntriesBeside && (beside == nil || beside == one || beside.Kind != one.Kind) {
		at.View = OneEntry
	}
}

func (t tissuesTopic) Enter() { t.page.Tissues.View = TheScale }

// Lead goes from an entry and what hangs on it to the list of its size, from a list to the scale.
func (t tissuesTopic) Lead() {
	if at := &t.page.Tissues; at.View.ofAnEntry() {
		at.View = AllOfAKind
		return
	}
	t.Enter()
}

// Step goes to the entry before or after in its list, round from the last to the first.
func (t tissuesTopic) Step(n int) {
	at := &t.page.Tissues
	if at.View != OneEntry {
		return
	}
	of := t.entries()
	if !slices.Contains(of, t.Desk.Tissues.One(at.Entry)) { // one with no photograph, reached from elsewhere
		of = t.Desk.Tissues.Of(at.Kind)
	}
	at.Entry = of[(slices.Index(of, t.Desk.Tissues.One(at.Entry))+n+len(of))%len(of)].ID
}

func (t tissuesTopic) Behind() (heading string, words []string) {
	of := t.told()
	for _, s := range t.Desk.Tissues.Steps {
		if s.Joins != nil {
			of = append(of, *s.Joins)
		}
	}
	heading, words = t.behind(of, cellsSource, wholeSentences, "The colours of a photograph are those of its stain.")
	for _, m := range t.Desk.Tissues.Micrographs.All() {
		words = append(words, pictured(m.Shows, &m.Picture))
	}
	return heading, words
}
