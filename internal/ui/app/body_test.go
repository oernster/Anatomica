package app

import (
	"image"
	"strings"
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/atlas"

	"anatomica/internal/application"
	"anatomica/internal/ui/paint"
	"anatomica/testkit"
)

func (p drawn) Body(h worded.Head, of application.BodyPage) atlas.Drawn {
	return p.Said(p.Painter.Body(h, of), "body: %s, back %v, %s", of.Layer, of.Back, of.Chosen.Name)
}

func (p drawn) Region(h worded.Head, of application.RegionPage) atlas.Drawn {
	return p.Said(p.Painter.Region(h, of), "body: region %s, touched %v, %s", h.Title, of.Touched, of.Chosen.Name)
}

func (p drawn) Origin(h worded.Head, of application.OriginPage) atlas.Drawn {
	return p.Said(p.Painter.Origin(h, of), "body: origin")
}

func (p drawn) BodyList(h worded.Head, of application.BodyListing, page int) atlas.Drawn {
	return p.Said(p.Painter.BodyList(h, of, page), "body: list %s, page %d, back %s", of.Title, page, of.Back)
}

// region is a kept page of one.
func region(id string) application.Page {
	return application.Page{Subject: application.Body, Body: application.BodyAt{View: application.OneRegion, Region: id}}
}

// FR-001, FR-008, FR-025: the whole body opens on its bones from the front; each layer and side has
// a button, in both layouts.
func TestTheLayersOfTheBody(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Body)
	r.Sees("body: Bones, back false")
	r.Does(paint.ShowSide, 1)
	r.Sees("body: Bones, back true")
	r.Does(paint.ShowLayer, int(application.Organs))
	r.Sees("body: Organs, back true")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("body: Organs, back true")
	r.Does(paint.ShowSide, 0)
	r.Sees("body: Organs, back false")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-026: a tap on the figure chooses the part under it, whose page a button opens; one on a name
// beside the figure opens it at once.
func TestTouchingTheFigure(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Body)
	r.Sees("body: Bones", "Femur")
	in := r.Box(paint.TouchBody, 0)
	r.Screen.Tap(in.Min.Add(image.Pt(in.Dx()/4, in.Dy()/2)))
	said := r.Sees("body: Bones").Kind
	if strings.HasSuffix(said, "Femur") {
		t.Errorf("after a tap on the figure it is %q", said)
	}
	r.Does(paint.OpenChosen, 0)
	r.Sees("structure: ")
}

// FR-028, FR-038: the ways within the body: to the list of a picture and back, to the regions, to
// one of them, to its list, its parts, its origin and from there to the moment.
func TestTheWaysWithinTheBody(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Body)
	r.Sees("body: Bones")
	r.Does(paint.ListBody, 0)
	r.Sees("body: list Bones, page 0, back The picture")
	r.Does(atlas.Turn, 1)
	r.Sees("body: list Bones, page 1")
	r.Does(paint.LeaveList, 0)
	r.Sees("body: Bones")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("body: Bones")
	r.Does(paint.SeeRegions, 0)
	r.Sees("body: region Head and neck")
	r.Does(paint.ListRegions, 0)
	r.Sees("body: list Regions")
	r.Does(paint.OpenListed, 1)
	r.Sees("body: region Thorax, touched false, Rib cage")
	r.Screen.TapIn(r.Box(paint.TouchRegion, 1))
	r.Sees("body: region Thorax, touched true")
	r.Does(paint.ListBody, 0)
	r.Sees("body: list Thorax, page 0, back The pictures")
	r.Does(paint.LeaveList, 0)
	r.Sees("body: region Thorax, touched true")
	r.Does(paint.SeeOrigin, 0)
	r.Sees("body: origin")
	r.Does(paint.SeeHuman, 0)
	r.Sees("hidden", "asks false")
}

// FR-038: the list of the regions leads back to the whole body; a structure in a box of a region
// opens, as does the part touched on it.
func TestTheWaysOutOfARegion(t *testing.T) {
	t.Parallel()
	r := over(t, region("thorax"))
	r.Sees("body: region Thorax")
	r.Does(paint.ListRegions, 0)
	r.Sees("body: list Regions, page 0, back The whole body")
	r.Does(paint.LeaveList, 0)
	r.Sees("body: Bones")
	for _, act := range []atlas.Act{paint.OpenOfRegion, paint.OpenChosen} {
		r := over(t, region("lower-limb"))
		r.Sees("body: region Lower limb, touched false")
		in := r.Box(paint.TouchRegion, 0)
		r.Screen.Tap(in.Min.Add(image.Pt(in.Dx()/4, in.Dy()/2)))
		r.Sees("body: region Lower limb, touched true")
		r.Does(act, 0)
		r.Sees("structure: ")
	}
}

// FR-025: a tap on a name beside the figure opens its structure, those left of it first.
func TestANameBesideTheFigure(t *testing.T) {
	t.Parallel()
	d := application.Open(testkit.Sources(), testkit.NewOwn().Kept(), &commonkit.Kept[worded.State[application.Page]]{}, &commonkit.Notebooks[string]{}, &commonkit.Log{})
	a := &pages{desk: d}
	d.Show(application.Body)
	of := d.TheBody()
	for i, want := range append(of.Left, of.Right...) {
		a.bodyTap(nil, atlas.Spot{Act: paint.OpenBeside, At: i}, image.Point{})
		if got, _ := d.Page().Shown(); got != want.Of {
			t.Errorf("name %d opens %v, not %s", i, got, want.Name)
		}
		d.Show(application.Body)
	}
}
