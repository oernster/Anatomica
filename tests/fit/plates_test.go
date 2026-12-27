package fit

import (
	"image"
	"testing"

	commonkit "remarkablepro-common/testkit"
	ui "remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/screens"

	"anatomica/internal/application"
	"anatomica/internal/domain/things"
	"anatomica/internal/infrastructure/packed"
	"anatomica/internal/ui/paint"
	"anatomica/testkit"
)

// held is a painter over the pictures that are built in: what a page of a plate or a person has
// room for turns on their sizes.
func (r rig) held() *paint.Painter {
	return paint.New(r.p.Geometry(), r.Fonts, screens.About{Title: "Anatomica"}).Showing(ui.Pictures{Read: packed.Picture, Log: &commonkit.Log{}}, paint.Models{Read: testkit.Model, Log: &commonkit.Log{}})
}

// FR-011, FR-075: every page of the list fits its places, by year and by maker, before and after
// the reader has chosen to see what is kept apart.
func TestPlatesFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Plates)
		for _, byMaker := range []bool{false, true} {
			r.ListPlates(byMaker)
			for _, shown := range []bool{false, true} {
				if shown {
					r.ShowAll()
				}
				of := r.ThePlates()
				for _, p := range of.Tiles {
					r.Letters(p.ID, p.Name+p.Maker+p.Year+p.Wrong)
				}
				for page := range len(of.Tiles)/len(r.p.Geometry().Plates.Cards) + 1 {
					r.Boxes("the plates", r.p.Plates(r.Head(), of, page))
				}
				r.EachPage("the plates", func(page int) ui.Drawn { return r.p.Plates(r.Head(), of, page) })
			}
			r.KeepApart()
		}
	})
}

// FR-076, FR-078, FR-079: the page of every plate fits its places with whatever comes of asking for
// its article, over the pictures that are built in as well.
func TestEveryPlateFits(t *testing.T) {
	const parts = 2
	parted(t, parts, func(r rig, part int) {
		real := r.held()
		for i, p := range r.Plates.All() {
			if i%parts != part {
				continue
			}
			r.See(things.Ref{Kind: things.Plate, ID: p.ID})
			of := r.ThePlate()
			r.letters(p.ID, append(of.Told, of.Wrong...), append(names(of.Ways), of.Shows)...)
			for _, row := range of.Facts {
				r.Letters(p.ID, row.Value)
			}
			r.whole(p.ID, func(says string) ui.Drawn { return r.p.Plate(r.Head(), r.ThePlate(), says) })
			d := real.Plate(r.Head(), of, "")
			r.Boxes(p.ID, d)
			r.Fits(p.ID, d)
			r.Fits(p.ID+" closer", real.PlateCloser(r.Head(), of, [2]float64{}))
		}
	})
}

// The pages of the moments and the people fit over the pictures that are built in, too.
func TestThePastFitsWithItsPictures(t *testing.T) {
	const parts = 4
	parted(t, parts, func(r rig, part int) {
		real := r.held()
		for i, m := range r.Moments.All() {
			if i%parts == part {
				r.See(things.Ref{Kind: things.Moment, ID: m.ID})
				r.Fits(m.ID, real.Moment(r.Head(), r.TheMoment(), ""))
			}
		}
		for i, p := range r.People.All() {
			if i%parts == part {
				r.See(things.Ref{Kind: things.Person, ID: p.ID})
				r.Fits(p.ID, real.Person(r.Head(), r.ThePerson(), ""))
			}
		}
	})
}

// FR-077: a part shown closer is about the place tapped, never past the edges of the plate and as
// much of it as has room in its own pixels.
func TestThePartOfAPlate(t *testing.T) {
	t.Parallel()
	own, room := image.Pt(1000, 400), image.Pt(300, 600)
	for about, want := range map[[2]float64]image.Rectangle{
		{.5, .5}: image.Rect(350, 0, 650, 400), {0, 0}: image.Rect(0, 0, 300, 400), {1, 1}: image.Rect(700, 0, 1000, 400),
	} {
		if got := paint.Part(own, room, about); got != want {
			t.Errorf("about %v it is %v, not %v", about, got, want)
		}
	}
}
