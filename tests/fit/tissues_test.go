package fit

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/ui/atlas"

	"anatomica/internal/application"
	"anatomica/internal/ui/paint"
)

// workers are the parts that the work of one layout is cut into.
const workers = 6

// entry draws the entry showing as the app does.
func (r rig) entry(says string) atlas.Drawn {
	var apart *application.HiddenPage
	if hidden, is := r.Hidden(); is {
		apart = &hidden
	}
	return r.p.Entry(r.Head(), r.TheEntry(), apart, r.Article() != "", says)
}

// listed is how many rows a list has.
func listed(groups []application.SmallGroup) (n int) {
	for _, g := range groups {
		n += len(g.Rows)
	}
	return n
}

// turned draws every page of a list and says which rows are on them.
func (r rig) turned(what string, act atlas.Act, draw func(page int) atlas.Drawn) (rows []int) {
	r.Helper()
	for page := 0; ; page++ {
		d := draw(page)
		r.holds(fmt.Sprintf("%s, page %d", what, page+1), d)
		on := false
		for _, s := range d.Spots {
			if s.Act == act {
				rows = append(rows, s.At)
			}
			on = on || s.Act == atlas.Turn && s.At > page
		}
		if !on {
			return rows
		}
	}
}

// once holds the rows on the pages of a list to being all of them, each once, in their order.
func (r rig) once(what string, rows []int, want int) {
	r.Helper()
	if len(rows) != want || !slices.IsSorted(rows) || len(slices.Compact(slices.Clone(rows))) != want {
		r.Errorf("%s: %d rows on its pages, not each of %d once", what, len(rows), want)
	}
}

// FR-050: the scale fits; every step has its place to tap.
func TestTheScaleFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Tissues)
		of := r.TheTissues()
		d := r.p.Tissues(r.Head(), of)
		for i := range of.Steps {
			if !slices.ContainsFunc(d.Spots, func(s atlas.Spot) bool { return s.Act == paint.OpenStep && s.At == i }) {
				r.Errorf("no way to step %d", i)
			}
		}
		if !slices.ContainsFunc(d.Spots, func(s atlas.Spot) bool { return s.Act == paint.SeeOrigin }) {
			r.Error("no way to where the models come from")
		}
		r.holds("the scale", d)
	})
}

// FR-051: every page of every list of entries fits, with the photographs kept apart and shown, all
// of them or only those with a photograph; each entry stands on them once.
func TestTheListsOfEntriesFit(t *testing.T) {
	over(t, func(r rig) {
		for range 2 {
			for range 2 {
				for i, size := range application.Sizes {
					r.SeeSize(i)
					rows := r.turned(size, paint.OpenEntry, func(page int) atlas.Drawn { return r.p.Entries(r.Head(), r.TheEntries(), page) })
					r.once(size, rows, listed(r.TheEntries().Groups))
				}
				r.TurnPictured()
			}
			r.ShowAll()
		}
	})
}

// FR-052, FR-054, FR-056: the page of every entry says all its words, with its photograph kept
// apart and shown, whole and closer; so does the page to pick one beside it.
func TestEveryEntryFits(t *testing.T) {
	parted(t, workers, func(r rig, part int) {
		for i, e := range r.Tissues.All() {
			if i%workers != part {
				continue
			}
			for range 2 {
				r.See(refOf(e.Kind, e.ID))
				of := r.TheEntry()
				r.Letters(e.ID, r.Head().Title+strings.Join(of.Leads, ""))
				r.holds(e.ID, r.entry(paintSays[i%len(paintSays)]))
				if of.Photo != nil {
					for _, f := range of.Photo.Facts {
						r.Letters(e.ID, f.Value)
					}
					r.SeeCloser()
					r.holds(e.ID+", closer", r.p.Closer(r.Head(), *of.Photo))
				}
				r.ShowAll()
			}
			r.PickEntryBeside()
			r.holds(e.ID+", picking", r.p.Entries(r.Head(), r.TheEntries(), 0))
		}
	})
}

// Every entry stands beside the one after it in its list; those with a photograph stand beside each
// other as well.
func TestEntriesSideBySideFit(t *testing.T) {
	parted(t, workers, func(r rig, part int) {
		r.ShowAll()
		for i, e := range r.Tissues.All() {
			if i%workers != part {
				continue
			}
			for range 2 {
				r.See(refOf(e.Kind, e.ID))
				r.PickEntryBeside()
				if many := listed(r.TheEntries().Groups); many > 0 {
					r.SeeEntry(i % many)
					of := r.SideBySide()
					r.holds(of.Of[0].Name+" beside "+of.Of[1].Name, r.p.SideBySide(r.Head(), of))
				}
				r.TurnPictured()
			}
		}
	})
}
