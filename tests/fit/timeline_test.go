package fit

import (
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/testkit/atlaskit"
	ui "remarkablepro-common/ui/atlas"

	"anatomica/internal/application"
	"anatomica/internal/domain/history"
	"anatomica/internal/domain/things"
)

// letters holds the words of some passages to the letters the font has, once those it has not are
// taken out as the page does.
func (r rig) letters(what string, told []application.Passage, ways ...string) {
	for _, p := range told {
		r.Letters(what, p.From)
	}
	r.Letters(what, strings.Join(ways, ""))
}

// whole holds a page with nothing kept apart, then one drawn before the reader has chosen.
func (r rig) whole(what string, draw func(says string) ui.Drawn) {
	for i, says := range atlaskit.Coming {
		if i == len(atlaskit.Coming)-1 {
			r.ShowAll()
		}
		d := draw(says)
		r.Boxes(what, d)
		r.Fits(what, d)
	}
	r.KeepApart()
}

// FR-065, FR-066: every page of the list fits its places, whichever line of time is chosen, before
// and after the reader has chosen to see what is kept apart.
func TestTimelineFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Timeline)
		for _, bySort := range []bool{false, true} {
			r.LayOut(bySort)
			for line := -1; line < len(history.Regions); line++ {
				if line >= 0 {
					r.ChooseLine(line)
				}
				of := r.TheTimeline()
				for _, row := range of.Rows {
					r.Letters(row.Label, row.Date+row.Sort+row.Label+row.Place)
				}
				r.Boxes("the timeline", r.p.Timeline(r.Head(), of, 0))
				r.EachPage("the timeline", func(page int) ui.Drawn { return r.p.Timeline(r.Head(), of, page) })
			}
		}
	})
}

// FR-065, FR-067, FR-068: the page of every moment fits its places with whatever comes of asking
// for its article.
func TestEveryMomentFits(t *testing.T) {
	const parts = 4
	parted(t, parts, func(r rig, part int) {
		for i, m := range r.Moments.All() {
			if i%parts != part {
				continue
			}
			r.See(things.Ref{Kind: things.Moment, ID: m.ID})
			of := r.TheMoment()
			r.letters(m.ID, of.Told, names(of.Ways, of.Near)...)
			r.whole(m.ID, func(says string) ui.Drawn { return r.p.Moment(r.Head(), r.TheMoment(), says) })
		}
	})
}

// names are those of some ways.
func names(of ...atlas.Ways) (out []string) {
	for _, w := range of {
		out = append(out, w.Names()...)
	}
	return out
}
