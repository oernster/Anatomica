// Package fit lays the pages of everything built in and holds their words to
// their places.
package fit

import (
	"testing"

	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/screens"

	"anatomica"
	"anatomica/internal/application"
	"anatomica/internal/ui/layout"
	"anatomica/internal/ui/paint"
	"anatomica/testkit"
)

// rig is a painter of one layout over what is built in.
type rig struct {
	atlaskit.Fit
	*application.Desk
	own *testkit.Own
	p   *paint.Painter
}

// over runs a test over what is built in, in each layout, beside the others.
func over(t *testing.T, test func(rig)) { parted(t, 1, func(r rig, _ int) { test(r) }) }

// parted is over with the work of each layout cut into parts done at once.
func parted(t *testing.T, parts int, test func(r rig, part int)) {
	atlaskit.Over(t, parts, func(f atlaskit.Fit, l surface.Layout, part int) {
		own := testkit.NewOwn()
		d := application.Open(testkit.Sources(), own.Kept(), shots.Nowhere[application.Page]{}, &shots.Notebooks{}, &commonkit.Log{})
		test(rig{f, d, own, paint.New(layout.For(l), f.Fonts, screens.About{Title: "Anatomica"}).Showing(atlas.Pictures{Read: commonkit.Picture, Log: &commonkit.Log{}}, paint.Models{Read: testkit.Model, Log: &commonkit.Log{}})}, part)
	})
}

// aTurn is more days than there are structures of the day.
const aTurn = 200

// FR-001, FR-022: the front page of every day holds its words, whose letters the font has.
func TestTheFrontPageFits(t *testing.T) {
	over(t, func(r rig) {
		for i, s := range application.Subjects {
			r.Letters("a tile", s.String()+r.TheFront().Under[i])
		}
		seen := map[string]bool{}
		for n := range aTurn {
			r.own.Day = testkit.Today.AddDays(n)
			of := r.TheFront()
			seen[of.Day.ID] = true
			r.Fits("the front page with "+of.Day.ID, r.p.Front(of))
		}
		if len(seen) == aTurn {
			t.Error("more days are needed to see every structure")
		}
	})
}

// FR-010, FR-013: what About says of the app and its sources ends above Back, with a
// blank strip between them.
func TestAboutEndsAboveBack(t *testing.T) {
	info, err := screens.NewInfo(screens.Files{
		Manifest: anatomica.Manifest, Logo: anatomica.Logo, Subtitle: application.Subtitle, Version: anatomica.Version,
		Licence: anatomica.Licence, Address: anatomica.LicenceAddress, Credits: paint.Credits,
	})
	if err != nil {
		t.Fatal(err)
	}
	info.About.Notice = []string{application.Disclaimer}
	atlaskit.Over(t, 1, func(f atlaskit.Fit, l surface.Layout, _ int) {
		f.About(paint.New(layout.For(l), f.Fonts, info.About).Painter, info.About)
	})
}
