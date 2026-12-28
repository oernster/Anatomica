package fit

import (
	"fmt"
	"image"
	"testing"

	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/atlas"

	"anatomica/internal/application"
	"anatomica/internal/ui/paint"
	"anatomica/testkit"
)

// real is the painter of a rig with the pictures of the models as they are.
func (r rig) real() *paint.Painter {
	return r.p.Showing(atlas.Pictures{Read: commonkit.Picture, Log: &commonkit.Log{}}, paint.Models{Read: testkit.View, Log: &commonkit.Log{}})
}

// holds asks a page for all that binds each: no box is empty, no word is cut and no place to tap
// leaves the page or lies over another.
func (r rig) holds(what string, d atlas.Drawn) {
	r.Helper()
	r.Boxes(what, d)
	r.Fits(what, d)
}

// way asks a page for a place to tap; FR-032 has one to the origin on every picture of a model.
func (r rig) way(what string, d atlas.Drawn, act atlas.Act) {
	r.Helper()
	for _, s := range d.Spots {
		if s.Act == act {
			return
		}
	}
	r.Errorf("%s has no place that does %d", what, act)
}

// FR-025, FR-028, FR-032: every layer from both sides with its real picture fits, as does its list;
// each leads to its list and to the origin of the body, with every name in its place.
func TestTheLayersFit(t *testing.T) {
	parted(t, int(application.Layers), func(r rig, part int) {
		p := r.real()
		r.Show(application.Body)
		r.ShowLayer(application.Layer(part))
		for _, back := range []bool{false, true} {
			r.ShowSide(back)
			what, of := fmt.Sprint(application.Layer(part), ", back ", back), r.TheBody()
			d := p.Body(r.Head(), of)
			names := 0
			for _, s := range d.Spots {
				if s.Act == paint.OpenBeside {
					names++
				}
			}
			if want := len(of.Left) + len(of.Right); names != want {
				r.Errorf("%s: %d of %d names lead on", what, names, want)
			}
			for _, act := range []atlas.Act{paint.SeeOrigin, paint.SeeRegions, paint.ListBody, paint.TouchBody, paint.OpenChosen} {
				r.way(what, d, act)
			}
			r.holds(what, d)
			r.EachPage("the list of "+what, func(page int) atlas.Drawn { return r.p.BodyList(r.Head(), r.ListBody(), page) })
		}
	})
}

// FR-026: whatever part of a layer is touched, its name and at least its first sentence fit.
func TestEveryPartTouchedFits(t *testing.T) {
	const parts = 4
	parted(t, parts, func(r rig, part int) {
		r.Show(application.Body)
		done := map[string]bool{}
		at := 0
		for l := range application.Layers {
			for _, back := range []bool{false, true} {
				r.ShowLayer(l)
				r.ShowSide(back)
				for i, of := range r.Body.Views.One(l.View(back)).Parts {
					// The words are those of its structure, else its own name alone: once for each is enough.
					key := of.Name
					if one, _ := r.PartOf(l.View(back), i+1); one.Structure.ID != "" {
						key = one.Structure.ID
					}
					if of.Name == "" || done[key] {
						continue
					}
					done[key] = true
					if at++; at%parts != part {
						continue
					}
					r.TouchBody(i + 1)
					r.Fits(fmt.Sprint(l, ": ", of.Name), r.p.Body(r.Head(), r.TheBody()))
				}
			}
		}
	})
}

// FR-028, FR-032, FR-038: every region with its real pictures fits, untouched and with each of its
// parts touched, as do its list and that of all regions.
func TestTheRegionsFit(t *testing.T) {
	const regions = 7
	parted(t, regions, func(r rig, part int) {
		p := r.real()
		r.EachPage("the regions", func(page int) atlas.Drawn { return r.p.BodyList(r.Head(), r.ListRegions(), page) })
		ref := r.ListRegions().Of[part]
		r.See(ref)
		d := p.Region(r.Head(), r.TheRegion())
		for _, act := range []atlas.Act{paint.SeeOrigin, paint.ListBody, paint.ListRegions} {
			r.way(ref.ID, d, act)
		}
		r.holds(ref.ID, d)
		r.EachPage("the list of "+ref.ID, func(page int) atlas.Drawn { return r.p.BodyList(r.Head(), r.ListBody(), page) })
		done := map[string]bool{}
		for depth, l := range r.TheRegion().Layers {
			for i := range r.Body.Views.One(l.Figure.View).Parts {
				r.TouchRegion(depth, i+1)
				if of := r.TheRegion(); of.Touched && !done[of.Chosen.Name] {
					done[of.Chosen.Name] = true
					r.Fits(ref.ID+": "+of.Chosen.Name, r.p.Region(r.Head(), of))
				}
			}
		}
	})
}

// FR-032, FR-034: the page on where the bodies come from fits with its real pictures; it leads to
// the moment of the Visible Human.
func TestTheOriginFits(t *testing.T) {
	over(t, func(r rig) {
		r.SeeOrigin()
		d := r.real().Origin(r.Head(), r.TheOrigin())
		r.way("the origin", d, paint.SeeHuman)
		r.holds("the origin", d)
	})
}

// FR-027: on the real thorax the white between two ribs means the nearer of them; the white of a
// corner, far from any part, means none and leaves the page as it is.
func TestTheWhiteBesideARib(t *testing.T) {
	over(t, func(r rig) {
		const view = "chest_1_ribs"
		grey, parts, err := testkit.View(view)
		if err != nil {
			r.Fatal(err)
		}
		p, in := r.real(), image.Rectangle{Max: grey.Rect.Size()}
		number := func(x, y int) int { return int(parts.Gray16At(parts.Rect.Min.X+x, parts.Rect.Min.Y+y).Y) }
		beside, found := image.Point{}, false
		for y := in.Dy() / 3; y < in.Dy()/2 && !found; y++ {
			for x := 1; x < in.Dx()/2 && !found; x++ {
				if number(x, y) == 0 && number(x+1, y) > 0 {
					beside, found = image.Pt(x, y), true
				}
			}
		}
		if got, want := p.PartAt(view, in, beside, r.Named(view)), number(beside.X+1, beside.Y); !found || got != want {
			r.Errorf("the white at %v means part %d, not %d", beside, got, want)
		}
		if got := p.PartAt(view, in, image.Pt(0, in.Dy()-1), r.Named(view)); got != 0 {
			r.Errorf("the corner means part %d", got)
		}
	})
}
