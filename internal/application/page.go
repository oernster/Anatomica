package application

import "anatomica/internal/domain/things"

// Subject is a part of the app with a tile of its own. What is kept has its number, so a new
// one goes at the end.
type Subject int

const (
	// Front is the front page, which is no subject.
	Front Subject = iota
	Body
	Systems
	Tissues
	Processes
	Timeline
	People
	Plates
	Laboratory
	subjects
)

// Subjects are those with a tile on the front page, in the order of the tiles (FR-001).
var Subjects = []Subject{Body, Systems, Tissues, Processes, Timeline, People, Plates, Laboratory}

// Page is what is showing with where each subject was left since the app opened. A bookmark is
// one with its own subject's place alone. What is kept has the names of its fields, so a new
// one is added and none is renamed.
type Page struct {
	Subject    Subject
	Body       BodyAt
	Systems    SystemsAt
	Tissues    TissuesAt
	Processes  ProcessesAt
	Timeline   TimelineAt
	People     PeopleAt
	Plates     PlatesAt
	Laboratory LaboratoryAt
}

// Of is the subject showing; At the page with another in its place.
func (p Page) Of() Subject { return p.Subject }

func (p Page) At(s Subject) Page {
	p.Subject = s
	return p
}

// With is p gone to from's subject at the place from has in it. What that page does not show
// stays as the reader left it (FR-009).
func (p Page) With(from Page) Page {
	switch p.Subject = from.Subject; p.Subject {
	case Body:
		p.Body = p.Body.with(from.Body)
	case Systems:
		p.Systems = p.Systems.with(from.Systems)
	case Tissues:
		p.Tissues = p.Tissues.with(from.Tissues)
	case Processes:
		p.Processes = p.Processes.with(from.Processes)
	case Timeline:
		p.Timeline = p.Timeline.with(from.Timeline)
	case People:
		p.People = p.People.with(from.People)
	case Plates:
		p.Plates = p.Plates.with(from.Plates)
	case Laboratory:
		p.Laboratory = p.Laboratory.with(from.Laboratory)
	}
	return p
}

// Shown is the one thing the page is about; false for a page about no one thing.
func (p Page) Shown() (things.Ref, bool) {
	var of things.Ref
	switch p.Subject {
	case Body:
		of = p.Body.shown()
	case Systems:
		of = p.Systems.shown()
	case Tissues:
		of = p.Tissues.shown()
	case Processes:
		of = p.Processes.shown()
	case Timeline:
		of = p.Timeline.shown()
	case People:
		of = p.People.shown()
	case Plates:
		of = p.Plates.shown()
	case Laboratory:
		of = p.Laboratory.shown()
	}
	return of, of.ID != ""
}
