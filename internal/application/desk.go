// Package application is what the app shows and how it answers the reader: the page showing,
// where each subject was left and the words and figures of each page, ready to be drawn. The
// bookmarks, the notes and the search are the shared desk's.
package application

import (
	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/dates"

	"anatomica/internal/domain/body"
	"anatomica/internal/domain/history"
	"anatomica/internal/domain/laboratory"
	"anatomica/internal/domain/processes"
	"anatomica/internal/domain/seeing"
	"anatomica/internal/domain/tissues"
)

// Sources are what the pages show.
type Sources struct {
	Body       *body.List
	Tissues    *tissues.List
	Processes  *processes.List
	Moments    *history.Line
	People     *history.People
	Plates     *history.Plates
	Seeing     *seeing.List
	Laboratory *laboratory.Bench
}

// Own is what the app asks of the tablet itself: Today is the day by its clock and Choices
// what the reader chose for good; Pick is any number from 0 below n, for a quiz.
type Own struct {
	Today   func() dates.Date
	Choices Choices
	Pick    func(n int) int
}

// Desk is what is showing. Only the run loop uses it.
type Desk struct {
	Sources
	*atlas.Desk[Subject, Page]
	page  Page
	own   Own
	holds *holdings
	apart *apart
	quiz  *quiz
}

// Open is the desk on the front page with each subject as it first shows (FR-009) and the
// bookmarks. A state that cannot be read is logged and leaves none of them.
func Open(from Sources, own Own, store atlas.Store[Page], books atlas.Notebooks, log logging.Logger) *Desk {
	d := &Desk{Sources: from, own: own, holds: held(from), apart: chosen(own.Choices, log), quiz: &quiz{}}
	d.Desk = atlas.Open(atlas.Seam[Subject, Page]{
		Page: &d.page, Subjects: Subjects, Topic: d.topic, NotFor: notFor,
		On: func(p Page) atlas.Topic[Page] { return d.on(p).topic(p.Subject) },
	}, store, books, log)
	return d
}

// on is a desk of the same data showing p. It has nothing of the shared desk, which shows the
// page of the first.
func (d *Desk) on(p Page) *Desk {
	at := *d
	at.Desk, at.page = nil, p
	return &at
}

// topic is a subject as the shared desk uses it; nil for the front page.
func (d *Desk) topic(s Subject) atlas.Topic[Page] {
	rest := ofSubject{Desk: d, of: s}
	switch s {
	case Body:
		return bodyTopic{rest}
	case Systems:
		if d.OnAStructure() {
			return structureTopic{systemsTopic{rest}}
		}
		return systemsTopic{rest}
	case Tissues:
		return tissuesTopic{rest}
	case Processes:
		return processesTopic{rest}
	case Timeline:
		return timelineTopic{rest}
	case People:
		return peopleTopic{rest}
	case Plates:
		return platesTopic{rest}
	case Laboratory:
		if d.OnSeeing() {
			return seeingTopic{laboratoryTopic{rest}}
		}
		return laboratoryTopic{rest}
	}
	return nil
}

// ofSubject answers for a subject what its own topic does not: a page about one thing has that
// thing's name, article and notebook, any other the subject's name.
type ofSubject struct {
	atlas.Bare
	*Desk
	of Subject
}

func (t ofSubject) Heading() string {
	if one := t.one(); one != nil {
		return one.name
	}
	return t.of.String()
}

func (t ofSubject) Called() string { return t.Heading() }

// Reading is the article about the one thing showing (FR-015).
func (t ofSubject) Reading() string {
	if one := t.one(); one != nil {
		return one.article
	}
	return ""
}

// Matter is the one thing showing where it may be written about (FR-019).
func (t ofSubject) Matter() (atlas.Thing, bool) {
	one := t.one()
	if one == nil || !noted[one.Kind] {
		return atlas.Thing{}, false
	}
	return atlas.Thing{Key: string(one.Kind) + "/" + one.ID, Name: one.name, Sort: one.Kind.Word()}, true
}

// wordsFrom credits the words of the one thing showing; it is others on any other page and for
// a thing with no words.
func (t ofSubject) wordsFrom(others string) string {
	if one := t.one(); one != nil && len(one.words) > 0 {
		return "Words: " + wordsLine(one.words) + "."
	}
	return others
}
