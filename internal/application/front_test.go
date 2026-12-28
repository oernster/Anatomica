package application_test

import (
	"testing"
	"time"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/dates"
	commonkit "remarkablepro-common/testkit"

	. "anatomica/internal/application"
	"anatomica/internal/domain/body"
	"anatomica/testkit"
)

// FR-022: every structure with a picture and words enough comes once before any comes twice,
// whatever the clock says; a date gives the same one on every start. None is of the reproductive
// system.
func TestTheStructureOfTheDay(t *testing.T) {
	t.Parallel()
	const least = 100
	for _, start := range []dates.Date{testkit.Today, {Year: 1969, Month: time.November, Day: 3}, {Year: 1, Month: time.January, Day: 1}, {}} {
		d := opened()
		all := len(d.Body.ForADay())
		same(t, "enough of them for months", all >= least, true)
		seen := map[string]bool{}
		for n := range all {
			d.own.Day = start.AddDays(n)
			of := d.TheFront().Day
			if again := d.TheFront().Day.ID; again != of.ID || seen[of.ID] {
				t.Fatalf("%v: %q and %q; else it comes again", d.own.Day, of.ID, again)
			}
			seen[of.ID] = true
			same(t, of.ID+" is told of", of.Name != "" && len(of.Told) > 0 && of.Figure.View != "", true)
			for _, s := range d.Body.One(of.ID).Systems {
				same(t, of.ID, s == body.Reproductive, false)
			}
		}
		same(t, "how many came", len(seen), all)
	}
}

// FR-022: where no structure has all it takes there is none.
func TestNoStructureOfTheDay(t *testing.T) {
	t.Parallel()
	from := testkit.Sources()
	from.Body = body.New(nil, nil, nil, from.Body.Views.All(), nil, nil)
	d := Open(from, testkit.NewOwn().Kept(), &commonkit.Kept[atlas.State[Page]]{}, &commonkit.Notebooks[string]{}, &commonkit.Log{})
	same(t, "the day", d.TheFront().Day.ID, "")
}

// FR-001, FR-011: the drawings of the tiles are made of what is built in and nothing kept apart.
func TestWhatTheTilesShow(t *testing.T) {
	t.Parallel()
	d := opened()
	of := d.TheFront()
	for _, id := range of.Micrographs {
		m := d.Tissues.Micrographs.One(id)
		same(t, id, m != nil && !m.Apart, true)
	}
	for _, id := range of.Faces {
		p := d.People.One(id)
		same(t, id, p != nil && p.Portrait != nil, true)
	}
	plate := d.Plates.One(of.Plate)
	same(t, of.Plate, plate != nil && !plate.Apart, true)
	same(t, "a mark for each moment", len(of.Years), len(d.Moments.All()))
	for _, f := range []Figure{of.Whole, of.Coloured, of.Works} {
		same(t, f.View, d.Body.Views.One(f.View) != nil, true)
	}
	same(t, "the systems' parts are told apart", len(of.Coloured.Hues) > 1, true)
}
