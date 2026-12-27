package application

import (
	"strings"

	"remarkablepro-common/application/atlas"
)

// EntriesCompared are two entries of one size side by side. Of Rows, each says less than the one
// before; the first that has room is drawn, so that no sentence is cut.
type EntriesCompared struct {
	Of   []EntryPage
	Rows [][]atlas.Compared
}

// PickEntryBeside asks which one of the same size is to stand beside the entry last looked at.
func (d *Desk) PickEntryBeside() { d.page.Tissues.View = PickEntry }

// SideBySide are the two that stand beside each other.
func (d *Desk) SideBySide() (of EntriesCompared) {
	longest := 0
	for _, e := range d.looked() {
		page := d.entryPage(e)
		of.Of, longest = append(of.Of, page), max(longest, len(page.Told))
	}
	facts := comparedFacts(of.Of)
	for most := longest; most > 0; most-- {
		words := atlas.Compared{Name: "Words"}
		for _, e := range of.Of {
			words.Cells = append(words.Cells, strings.Join(e.Told[:min(most, len(e.Told))], " "))
		}
		of.Rows = append(of.Rows, append(facts[:len(facts):len(facts)], words))
	}
	return of
}

// comparedFacts are what stands beside the photographs of some entries, row by row; an entry with
// none says so in the first of them.
func comparedFacts(of []EntryPage) []atlas.Compared {
	var labels []string
	for _, e := range of {
		if e.Photo != nil {
			labels = nil
			for _, f := range e.Photo.Facts {
				labels = append(labels, f.Label)
			}
			labels = append(labels, "Size")
		}
	}
	if labels == nil {
		row := atlas.Compared{Name: microscope}
		for _, e := range of {
			row.Cells = append(row.Cells, e.Without[0].Value)
		}
		return []atlas.Compared{row}
	}
	rows := make([]atlas.Compared, len(labels))
	for i, label := range labels {
		rows[i].Name = label
		for _, e := range of {
			cell := ""
			switch {
			case e.Photo != nil && i < len(e.Photo.Facts):
				cell = e.Photo.Facts[i].Value
			case e.Photo != nil:
				cell = e.Photo.Size
			case i == 0:
				cell = e.Without[0].Value
			}
			rows[i].Cells = append(rows[i].Cells, cell)
		}
	}
	return rows
}

// SeeOneOfTwo opens one of them by its place.
func (d *Desk) SeeOneOfTwo(i int) {
	d.page.Tissues.View, d.page.Tissues.Entry = OneEntry, d.looked()[i].ID
}
