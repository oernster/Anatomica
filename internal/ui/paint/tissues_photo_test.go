package paint

import (
	"fmt"
	"image"
	"math"
	"testing"

	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"

	"anatomica/internal/application"
	"anatomica/internal/ui/layout"
	"anatomica/testkit"
)

// shaped stands for a photograph, by the length of its key a wide one, a tall one or a square.
func shaped(key string, _ bool) (image.Image, error) {
	shapes := []image.Point{{X: 1600, Y: 900}, {X: 700, Y: 1100}, {X: 1000, Y: 1000}}
	return image.NewGray(image.Rectangle{Max: shapes[len(key)%len(shapes)]}), nil
}

// photographed is a painter with photographs of its own, its desk and the log it writes in.
func photographed(t *testing.T, l surface.Layout, read func(string, bool) (image.Image, error)) (*Painter, *application.Desk, *commonkit.Log) {
	t.Helper()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	log := &commonkit.Log{}
	d := application.Open(testkit.Sources(), testkit.NewOwn().Kept(), shots.Nowhere[application.Page]{}, &shots.Notebooks{}, log)
	return New(layout.For(l), fonts, screens.About{}).Showing(atlas.Pictures{Read: read, Log: log}, Models{Read: testkit.Model, Log: log}), d, log
}

// micrometres reads what a bar stands for.
func micrometres(t *testing.T, words string) float64 {
	t.Helper()
	var n float64
	var unit string
	if _, err := fmt.Sscan(words, &n, &unit); err != nil {
		t.Fatalf("%q is no length: %v", words, err)
	}
	return n * map[string]float64{"nm": 1e-3, "µm": 1, "mm": 1e3}[unit]
}

// barsDrawn is how wide the black is in the middle row of the bar.
func barsDrawn(img *image.RGBA, bar image.Rectangle) int {
	y, x := (bar.Min.Y+bar.Max.Y)/2, bar.Min.X
	for img.RGBAAt(x, y) == theme.Black {
		x++
	}
	return x - bar.Min.X
}

// FR-054: the bar under every photograph with a known width is as long on the screen as what it
// stands for, worked out again from how wide the photograph is there, whole and closer. A photograph
// with none has no bar.
func TestTheBarIsAsLongAsItSays(t *testing.T) {
	t.Parallel()
	for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
		p, d, _ := photographed(t, l, shaped)
		d.ShowAll()
		seen := map[string]bool{}
		for i := range application.Sizes {
			d.SeeSize(i)
			many := 0
			for _, g := range d.TheEntries().Groups {
				many += len(g.Rows)
			}
			for n := range many {
				d.SeeSize(i)
				d.SeeEntry(n)
				of := d.TheEntry().Photo
				if of == nil || seen[of.ID] {
					continue
				}
				seen[of.ID] = true
				m := d.Tissues.Micrographs.One(of.ID)
				for _, closer := range []bool{false, true} {
					s := p.head(d.Head())
					r := shareOf(s.g.Tissues.Photo, s.g.Tissues.Beside, s.g.Tissues.Shares[0])
					photo, bar, _ := p.microscoped(s, *of, r, closer)
					wide := m.Micrometres // of what is shown
					if closer {
						whole := p.sizes.size(ofAMicrograph + of.ID)
						wide *= min(1, float64(photo.Dx())/float64(photo.Dy())*float64(whole.Y)/float64(whole.X))
					}
					if m.Micrometres == 0 {
						if !bar.Empty() {
							t.Errorf("%s, %s: a bar with no width known", l, of.ID)
						}
						continue
					}
					want := micrometres(t, of.Bar) / wide * float64(photo.Dx())
					const least = 2 // px
					if got := barsDrawn(s.Img, bar); got != bar.Dx() || math.Abs(float64(got)-want) > least || got > photo.Dx() {
						t.Errorf("%s, %s, closer %v: %d px for %s of %.1f µm over %d px, not %.1f", l, of.ID, closer, got, of.Bar, wide, photo.Dx(), want)
					}
				}
			}
		}
		if len(seen) < 10 {
			t.Errorf("only %d photographs were held to it", len(seen))
		}
	}
}

// FR-054: a photograph that cannot be read has no bar; what is told of it stands all the same and the
// log says so.
func TestAPhotographThatCannotBeRead(t *testing.T) {
	t.Parallel()
	p, d, log := photographed(t, surface.Portrait, func(string, bool) (image.Image, error) { return nil, commonkit.ErrDown })
	d.SeeTissues()
	d.SeeEntry(1)
	for d.TheEntry().Photo == nil {
		d.Move(1)
	}
	s := p.head(d.Head())
	photo, bar, end := p.microscoped(s, *d.TheEntry().Photo, s.g.Tissues.Photo, false)
	if !photo.Empty() || !bar.Empty() {
		t.Errorf("there is a photograph at %v with a bar at %v", photo, bar)
	}
	if end <= s.g.Tissues.Photo.Min.Y {
		t.Error("nothing is told of it")
	}
	if !log.Says("") {
		t.Error("the log says nothing")
	}
}
