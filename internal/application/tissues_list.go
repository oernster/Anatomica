package application

import (
	"slices"

	"anatomica/internal/domain/things"
	"anatomica/internal/domain/tissues"
)

// SmallRow is a thing in a list: its name, a smaller line where there is one and its photograph,
// nil for none.
type SmallRow struct {
	Name, Under string
	Photo       *MicroPhoto
}

// SmallGroup is some of a list under a heading; one with no name has none.
type SmallGroup struct {
	Name string
	Rows []SmallRow
}

// EntriesPage is the list of one size (FR-051). At is the place of the one last looked at among
// all the rows; Pictured says that only those with a photograph are listed. Next is the size that the foot leads to, -1 after the last; a
// list that something is picked from leads nowhere.
type EntriesPage struct {
	Groups   []SmallGroup
	At       int
	Pictured bool
	Next     int
	Picks    bool
}

// noNext is the Next of a list that leads to no other.
const noNext = -1

// wordsOnly stands under the name of an entry with no photograph.
const wordsOnly = "words only"

// entries are those listed. A list to pick from leaves out the one that another is picked for.
func (d *Desk) entries() []*tissues.Entry {
	all, held := d.ofTheSize()
	if d.page.Tissues.Pictured {
		return held
	}
	return all
}

func (d *Desk) ofTheSize() (all, held []*tissues.Entry) {
	at := d.page.Tissues
	for _, e := range d.Tissues.Of(at.Kind) {
		if at.View == PickEntry && e.ID == at.Entry {
			continue
		}
		if all = append(all, e); e.Micrograph != "" {
			held = append(held, e)
		}
	}
	return all, held
}

// TheEntries is the list showing: cells in the groups they work in, each other size as a whole.
func (d *Desk) TheEntries() EntriesPage {
	at := d.page.Tissues
	page := EntriesPage{Next: slices.Index(tissues.Kinds, at.Kind) + 1, Picks: at.View == PickEntry, Pictured: at.Pictured}
	if page.Next == len(tissues.Kinds) || page.Picks {
		page.Next = noNext
	}
	for i, e := range d.entries() {
		name := ""
		if e.Kind == things.Cell {
			name = tissues.Groups[e.Group]
		}
		if last := len(page.Groups) - 1; last < 0 || page.Groups[last].Name != name {
			page.Groups = append(page.Groups, SmallGroup{Name: name})
		}
		if e.ID == at.Entry {
			page.At = i
		}
		into := &page.Groups[len(page.Groups)-1]
		into.Rows = append(into.Rows, d.listRow(e))
	}
	return page
}

// listRow names an entry; whose tissue a photograph is of stands with it (FR-053).
func (d *Desk) listRow(e *tissues.Entry) SmallRow {
	row := SmallRow{Name: e.Name, Under: wordsOnly, Photo: d.microPhoto(e.Micrograph)}
	switch {
	case row.Photo != nil:
		row.Under = row.Photo.Whose
	case e.Micrograph != "":
		row.Under = photosApart
	}
	return row
}

// SeeSize lists one of the four sizes by its place among them; TurnPictured changes whether only
// those with a photograph are listed.
func (d *Desk) SeeSize(i int) {
	d.page.Subject, d.page.Tissues.View, d.page.Tissues.Kind = Tissues, AllOfAKind, tissues.Kinds[i]
}

func (d *Desk) TurnPictured() { d.page.Tissues.Pictured = !d.page.Tissues.Pictured }

// SeeEntry opens the one in a place of the list; from a list to pick from it stands beside the one
// that was looked at.
func (d *Desk) SeeEntry(i int) {
	at, id := &d.page.Tissues, d.entries()[i].ID
	if at.View == PickEntry {
		at.View, at.Beside = EntriesBeside, id
		return
	}
	at.View, at.Entry = OneEntry, id
}
