package application_test

import (
	"errors"
	"testing"

	. "anatomica/internal/application"
	"anatomica/internal/domain/things"
)

// marked are the pages of what is kept apart: every moment and plate marked, with the entries and
// the structures whose photographs are.
func marked(d desk) (whole, within []things.Ref) {
	for _, m := range d.Moments.All() {
		if m.Apart {
			whole = append(whole, things.Ref{Kind: things.Moment, ID: m.ID})
		}
	}
	for _, p := range d.Plates.All() {
		if p.Apart {
			whole = append(whole, things.Ref{Kind: things.Plate, ID: p.ID})
		}
	}
	for _, e := range d.Tissues.All() {
		if m := d.Tissues.Micrographs.One(e.Micrograph); m != nil && m.Apart {
			within = append(within, things.Ref{Kind: e.Kind, ID: e.ID})
		}
	}
	for _, s := range d.Body.All() {
		for _, m := range d.Tissues.Showing(s.ID) {
			if m.Apart {
				within = append(within, things.Ref{Kind: things.Structure, ID: s.ID})
			}
		}
	}
	return whole, within
}

// FR-011: until the reader chooses, the page of each thing marked has its name, its sort and
// nothing more; a page with a photograph marked keeps that apart. No other page hides anything.
func TestWhatIsKeptApart(t *testing.T) {
	t.Parallel()
	d := opened()
	whole, within := marked(d)
	same(t, "the moments and the plates", len(whole), 22+11)
	same(t, "pages with photographs", len(within) > 0, true)
	hides := map[things.Ref]bool{}
	for i, some := range [][]things.Ref{whole, within} {
		for _, r := range some {
			hides[r] = true
			d.See(r)
			of, hidden := d.Hidden()
			same(t, r.ID+" is hidden", hidden && of.Name != "" && of.Sort != "", true)
			same(t, "the whole page is", of.Whole, i == 0)
		}
	}
	for _, e := range d.Things() {
		if at, _ := e.Page.Shown(); !hides[at] {
			d.See(at)
			if _, hidden := d.Hidden(); hidden {
				t.Errorf("%v is hidden", at)
			}
		}
	}
	same(t, "nothing is hidden on the front page", func() bool { d.Contents(); _, h := d.Hidden(); return h }(), false)
}

// FR-011, FR-012: one thing asked for shows until the app is closed; all of them after a restart
// too. Taken back, every one stands apart again.
func TestShowingOneOrAll(t *testing.T) {
	t.Parallel()
	d := opened()
	whole, within := marked(d)
	hidden := func(r things.Ref) bool { d.See(r); _, h := d.Hidden(); return h }
	hidden(whole[0])
	d.ShowOne()
	same(t, "the one asked for", hidden(whole[0]), false)
	same(t, "another", hidden(whole[1]), true)
	same(t, "there is a choice to take back", d.ShowsSome(), true)
	same(t, "nothing is kept", d.own.Choices.State.ShowsAll, false)
	for _, m := range d.Tissues.Micrographs.All() {
		same(t, m.ID+" may be drawn", d.ShowsMicrograph(&m), !m.Apart)
	}
	d.ShowAll()
	after := opened()
	after.own.Choices = d.own.Choices
	after.Desk = Open(after.Sources, after.own.Kept(), after.kept, after.books, after.log)
	d = after
	for _, r := range append(whole, within...) {
		same(t, r.ID+" after a restart", hidden(r), false)
	}
	d.KeepApart()
	same(t, "nothing to take back", d.ShowsSome(), false)
	same(t, "taken back", hidden(whole[0]) && hidden(within[0]), true)
	same(t, "what was read stays read", d.Unread(), false)
}

// FR-012: a choice that cannot be read leaves everything apart; one that cannot be kept holds until
// the app is closed. Both are logged.
func TestAChoiceThatCannotBeKept(t *testing.T) {
	t.Parallel()
	d := opened()
	d.own.Choices.State.ShowsAll, d.own.Choices.Err = true, errors.New("the disk is full")
	d.own.Choices.State = Choice{}
	d.Desk = Open(d.Sources, d.own.Kept(), d.kept, d.books, d.log)
	same(t, "read", d.log.Says("the choice of what is kept apart: the disk is full"), true)
	same(t, "everything stays apart", d.ShowsSome(), false)
	d.ShowAll()
	same(t, "it holds", d.ShowsSome(), true)
	same(t, "kept", d.log.Says("keeping the choice of what is kept apart: the disk is full"), true)
}

// FR-013: the first start says what the app is not for until that is read, once.
func TestTheFirstStart(t *testing.T) {
	t.Parallel()
	d := opened()
	d.own.Choices.State = Choice{}
	d.Desk = Open(d.Sources, d.own.Kept(), d.kept, d.books, d.log)
	same(t, "it is unread", d.Unread(), true)
	d.Understood()
	same(t, "it is read", d.Unread() || !d.own.Choices.State.Told, false)
}
