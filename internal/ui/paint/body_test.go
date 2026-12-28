package paint

import (
	"fmt"
	"image"
	"log"
	"slices"
	"testing"

	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"anatomica/internal/application"
	"anatomica/internal/ui/layout"
	"anatomica/testkit"
)

// overReal runs a test over every layer from both sides in both layouts with the real pictures.
func overReal(t *testing.T, test func(what string, p *Painter, of application.BodyPage)) {
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	d := application.Open(testkit.Sources(), testkit.NewOwn().Kept(), shots.Nowhere[application.Page]{}, &shots.Notebooks{}, log.Default())
	d.Show(application.Body)
	for _, at := range []surface.Layout{surface.Landscape, surface.Portrait} {
		p := New(layout.For(at), fonts, screens.About{}).Showing(atlas.Pictures{Read: commonkit.Picture, Log: log.Default()}, Models{Read: testkit.View, Log: log.Default()})
		for l := range application.Layers {
			for _, back := range []bool{false, true} {
				d.ShowLayer(l)
				d.ShowSide(back)
				test(fmt.Sprintf("%s, %s, back %v", at, l, back), p, d.TheBody())
			}
		}
	}
}

// FR-025: beside every real figure every name is joined to a point of its own part, on its own half
// of the body where the part is seen there; no line meets another or runs over another's part.
func TestTheLinesOfTheNames(t *testing.T) {
	t.Parallel()
	overReal(t, func(what string, p *Painter, of application.BodyPage) {
		in := p.Modelled(p.over(p.Blank()).Sheet, Placed{Of: of.Figure, Box: p.g.Body.Figure, Piece: p.piece(of, p.g.Body.Figure)})[0]
		if in.Empty() {
			t.Fatalf("%s has no picture", what)
		}
		sides := p.marked(of, p.piece(of, p.g.Body.Figure), in)
		for i, c := range []atlas.Column{p.g.Body.Left, p.g.Body.Right} {
			names, side := [][]application.Beside{of.Left, of.Right}[i], 2*i-1
			if len(sides[i]) != len(names) {
				t.Errorf("%s: %d of %d names stand at side %d", what, len(sides[i]), len(names), side)
			}
			ms := spread(sides[i], c, side, p.g.Body.Top, p.g.Body.Foot, besideGap)
			if n := tangles(ms, c, side); n > 0 {
				t.Errorf("%s: %d lines at side %d meet others: %+v", what, n, side, ms)
			}
			all := append(of.Left, of.Right...)
			for j, m := range ms {
				if j > 0 && m.y-ms[j-1].y < besideGap || m.y < p.g.Body.Top || m.y > p.g.Body.Foot {
					t.Errorf("%s: %s stands at %d", what, m.name, m.y)
				}
				own := func(n int) bool { return slices.Contains(all[m.at].Parts, n) }
				if got := p.PartAt(of.Figure.View, p.WhereWhole(of, in), m.to, own); got == 0 {
					t.Errorf("%s: the line of %s ends outside its part", what, m.name)
				}
			}
		}
	})
}

// FR-029: the liver is on the side marked right in the layer of the organs from both sides.
func TestTheLiverIsOnTheRight(t *testing.T) {
	t.Parallel()
	seen := 0
	overReal(t, func(what string, p *Painter, of application.BodyPage) {
		if of.Layer != application.Organs {
			return
		}
		r, _ := p.wholeOf(of.Figure.View)
		for i, b := range append(of.Left, of.Right...) {
			if b.Of.ID != "liver" {
				continue
			}
			seen++
			whole := image.Rectangle{Max: r.parts.Rect.Size()}
			m := marksOf(r.parts, whole, []mark{{parts: b.Parts, half: whole}})[0]
			left := m.at.X < whole.Dx()/2
			if want := of.Figure.Right == "left"; left == want || left != (i < len(of.Left)) {
				t.Errorf("%s: the liver is at %v of %v", what, m.at, whole)
			}
		}
	})
	const each = 4 // two sides in two layouts
	if seen != each {
		t.Errorf("the liver is named %d times", seen)
	}
}

// tiled is a picture with the parts 1 to 200 in rows of squares, so that any part has its own place.
func tiled(string) (*image.Gray, *image.Gray16, error) {
	const side, across, down = 16, 20, 40
	grey, parts := image.NewGray(image.Rect(0, 0, side*across, side*down)), image.NewGray16(image.Rect(0, 0, side*across, side*down))
	for y := range side * down {
		for x := range side * across {
			grey.Pix[grey.PixOffset(x, y)] = 0xc0
			n := 1 + y/side*across + x/side
			at := parts.PixOffset(x, y)
			parts.Pix[at], parts.Pix[at+1] = uint8(n>>8), uint8(n)
		}
	}
	return grey, parts, nil
}

// FR-025, FR-027: a touch on a figure drawn closer means the part drawn there; one drawn whole has
// its picture where it stands.
func TestATouchOnACloserFigure(t *testing.T) {
	t.Parallel()
	p := painting(t, Models{Read: tiled, Log: &commonkit.Log{}})
	room := p.g.Body.Figure
	of := application.BodyPage{Figure: application.Figure{View: "v"}, Closer: []int{205, 206}}
	piece := p.piece(of, room)
	in := p.Modelled(p.over(p.Blank()).Sheet, Placed{Of: of.Figure, Box: room, Piece: piece})[0]
	whole := p.WhereWhole(of, in)
	all := func(int) bool { return true }
	const scale = 1000
	for _, at := range []image.Point{{X: 100, Y: 100}, {X: 500, Y: 500}, {X: 930, Y: 900}} {
		tap := in.Min.Add(image.Pt(in.Dx()*at.X/scale, in.Dy()*at.Y/scale))
		x, y := piece.Min.X+piece.Dx()*at.X/scale, piece.Min.Y+piece.Dy()*at.Y/scale
		r, _ := p.wholeOf("v")
		if got, want := p.PartAt("v", whole, tap, all), int(numberAt(r.parts, x, y)); got != want {
			t.Errorf("at %v the part is %d, not %d", at, got, want)
		}
	}
	of.Closer = []int{9999}
	if got := p.piece(of, room); !got.Empty() {
		t.Errorf("a part that is not seen has the piece %v", got)
	}
	if got := p.WhereWhole(of, in); got != in {
		t.Errorf("a whole figure stands at %v, not %v", got, in)
	}
}

// A name whose part is not seen is left out; with no picture there is none.
func TestANameWithNothingToShow(t *testing.T) {
	t.Parallel()
	of := application.BodyPage{Figure: application.Figure{View: "v"}, Left: []application.Beside{{Name: "here", Parts: []int{3}}, {Name: "nowhere", Parts: []int{9999}}}}
	in := image.Rect(400, 200, 1000, 1400)
	p := painting(t, Models{Read: tiled, Log: &commonkit.Log{}})
	if got := p.marked(of, image.Rectangle{}, in); len(got[0]) != 1 || got[0][0].name != "here" {
		t.Errorf("it names %v", got)
	}
	lost := painting(t, Models{Read: func(string) (*image.Gray, *image.Gray16, error) { return nil, nil, commonkit.ErrDown }, Log: &commonkit.Log{}})
	if got := lost.marked(of, image.Rectangle{}, in); len(got[0]) != 0 {
		t.Errorf("with no picture it names %v", got)
	}
	if got := (&Painter{}).marked(of, image.Rectangle{}, in); len(got[0]) != 0 {
		t.Errorf("with no pictures at all it names %v", got)
	}
}

// FR-025: the names beside a figure, their lines and their ends as they are drawn, over a picture in
// which every part has its own square; inspected before it was kept.
func TestTheNamesBesideAFigure(t *testing.T) {
	t.Parallel()
	d := application.Open(testkit.Sources(), testkit.NewOwn().Kept(), shots.Nowhere[application.Page]{}, &shots.Notebooks{}, log.Default())
	d.Show(application.Body)
	p := painting(t, Models{Read: tiled, Log: log.Default()})
	commonkit.Golden(t, "names", p.Body(d.Head(), d.TheBody()).Frame)
}

// Lines that would meet are led apart by the order of their names.
func TestLinesAreLedApart(t *testing.T) {
	t.Parallel()
	const low, high = 100, 1000
	c := atlas.Column{X: 300, Room: 200}
	near, far := marked{name: "near", to: image.Pt(400, 500)}, marked{name: "far", to: image.Pt(700, 498)}
	of := spread([]marked{far, near}, c, -1, low, high, besideGap)
	if of[0].name != "near" || tangles(of, c, -1) != 0 {
		t.Errorf("they stand as %v", of)
	}
	below := spread([]marked{{to: image.Pt(400, 1100)}, {to: image.Pt(420, 1200)}, {to: image.Pt(500, 5)}}, c, -1, low, high, besideGap)
	if below[0].y != low || below[2].y != high || below[1].y != high-besideGap {
		t.Errorf("past the ends they stand as %v", below)
	}
}
