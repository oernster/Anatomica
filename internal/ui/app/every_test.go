package app

import (
	"image"
	"strings"
	"sync"
	"testing"

	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"
	"remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/screens"

	"anatomica/internal/application"
	"anatomica/internal/ui/layout"
	"anatomica/internal/ui/paint"
	"anatomica/testkit"
)

// readKeys are those of the pictures a painter has read.
type readKeys struct {
	mu   sync.Mutex
	read map[string]bool
}

func (k *readKeys) picture(key string, small bool) (image.Image, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.read[key] = true
	return commonkit.Picture(key, small)
}

// FR-011, FR-014: the page of every thing that can be found, in both layouts, says all its words,
// frames nothing that is not there and reads no picture that is kept apart before the reader has
// chosen. The page of a thing kept apart asks first, in words that fit.
func TestThePageOfEveryThing(t *testing.T) {
	const parts = 6
	atlaskit.Over(t, parts, func(f atlaskit.Fit, l surface.Layout, part int) {
		seen, log := &readKeys{read: map[string]bool{}}, &commonkit.Log{}
		d := application.Open(testkit.Sources(), testkit.NewOwn().Kept(), shots.Nowhere[application.Page]{}, &shots.Notebooks{}, log)
		p := paint.New(layout.For(l), f.Fonts, screens.About{Title: "Anatomica"}).Showing(atlas.Pictures{Read: seen.picture, Log: log}, paint.Models{Read: testkit.Model, Log: log})
		a := &pages{desk: d, painters: loop.Painters[Painter]{Landscape: p, Portrait: p}}
		for i, thing := range d.Things() {
			if i%parts != part {
				continue
			}
			a.Leave()
			d.Look(i)
			_, hidden := d.Hidden()
			for range 2 {
				drawn := a.Page(l, "")
				f.Boxes(thing.Name, drawn)
				f.Fits(thing.Name, drawn)
				if a.view.asks = hidden; !hidden {
					break
				}
			}
		}
		for _, s := range application.Subjects {
			a.Leave()
			d.Show(s)
			drawn := a.Page(l, "")
			f.Boxes(s.String(), drawn)
			f.Fits(s.String(), drawn)
		}
		for key := range seen.read {
			if id, of := strings.CutPrefix(key, "plate-"); of && d.Plates.One(id).Apart {
				f.Errorf("%s is drawn", key)
			}
			if id, of := strings.CutPrefix(key, "micrograph-"); of && d.Tissues.Micrographs.One(id).Apart {
				f.Errorf("%s is drawn", key)
			}
		}
	})
}
