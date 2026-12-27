package fit

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"

	"anatomica/internal/application"
	"anatomica/internal/domain/things"
	"anatomica/internal/ui/paint"
)

// refOf names a thing.
func refOf(kind things.Kind, id string) things.Ref { return things.Ref{Kind: kind, ID: id} }

// paintSays are the words that asking for an article may add to a page.
var paintSays = atlaskit.Coming

// FR-060: the page of the groups fits, as does every page of every list; each process stands on the
// pages of its list once.
func TestTheProcessesFit(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Processes)
		of := r.TheProcesses()
		r.holds("the groups", r.p.Processes(r.Head(), of))
		for listing := range len(of.Groups) + 1 {
			r.ListProcesses(listing)
			name := r.Head().Title
			rows := r.turned(name, paint.OpenProcess, func(page int) atlas.Drawn { return r.p.ProcessList(r.Head(), r.TheProcessList(), page) })
			r.once(name, rows, listed(r.TheProcessList().Groups))
		}
	})
}

// FR-061: the page of every process says all its words, whatever stands under its buttons.
func TestEveryProcessFits(t *testing.T) {
	parted(t, workers, func(r rig, part int) {
		for i, p := range r.Processes.All() {
			if i%workers != part {
				continue
			}
			r.See(refOf(things.Process, p.ID))
			of := r.TheProcess()
			r.Letters(p.ID, r.Head().Title+strings.Join(of.Leads, ""))
			for _, says := range paintSays {
				r.holds(p.ID, r.p.Process(r.Head(), of, r.Article() != "", says))
			}
		}
	})
}

// FR-062: the page of the senses fits with a way to each of the things it leads to, whether the
// photographs are kept apart or shown.
func TestTheSensesFit(t *testing.T) {
	over(t, func(r rig) {
		for range 2 {
			r.SeeSenses()
			of := r.EverySense()
			d := r.p.Senses(r.Head(), r.MoreSenses(), of, r.HowManySenses())
			var ways, want []int
			for _, s := range d.Spots {
				if s.Act == paint.FollowSense {
					ways = append(ways, s.At)
				}
			}
			for _, card := range of {
				for range card.Leads {
					want = append(want, len(want))
				}
			}
			slices.Sort(ways)
			if !slices.Equal(ways, want) {
				r.Errorf("the ways are %v", ways)
			}
			r.holds("the senses", d)
			r.ShowAll()
		}
	})
}
