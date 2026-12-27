package application

import (
	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/cited"

	"anatomica/internal/domain/tissues"
)

// EntryPage is a tissue, a cell, a part of a cell or a molecule (FR-052): its photograph, nil where
// there is none to show; else Without says so in the place of one (FR-056). Told are its sentences
// in their order and Leads what it leads to.
type EntryPage struct {
	Name    string
	Photo   *MicroPhoto
	Without []atlas.Row
	Told    []string
	Leads   []string
}

// sentences are those of some words, one after another in their order.
func allTold(of []cited.Words) (out []string) {
	for _, w := range of {
		out = append(out, w.Sentences...)
	}
	return out
}

// TheEntry is the one showing.
func (d *Desk) TheEntry() EntryPage { return d.entryPage(d.Tissues.One(d.page.Tissues.Entry)) }

func (d *Desk) entryPage(e *tissues.Entry) EntryPage {
	of := EntryPage{Name: e.Name, Photo: d.microPhoto(e.Micrograph), Told: allTold(e.Words), Leads: d.Ways(e.Leads).Names()}
	if of.Photo == nil {
		says := NoPhotograph
		if e.Micrograph != "" {
			says = photosApart
		}
		of.Without = []atlas.Row{{Label: microscope, Value: says}}
	}
	return of
}

// FollowEntry goes where a page leads by the place among its Leads.
func (d *Desk) FollowEntry(i int) {
	d.Ways(d.Tissues.One(d.page.Tissues.Entry).Leads)[i].See()
}

// SeeCloser shows the photograph of the entry showing closer; BackToEntry the entry again.
func (d *Desk) SeeCloser()   { d.page.Tissues.View = CloserEntry }
func (d *Desk) BackToEntry() { d.page.Tissues.View = OneEntry }
