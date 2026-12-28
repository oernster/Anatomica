package paint

import (
	"image"
	"image/color"
	"testing"

	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"anatomica/internal/application"
	"anatomica/internal/ui/layout"
	"anatomica/internal/ui/theme"
	"anatomica/testkit"
)

func painting(t *testing.T, models Models) *Painter {
	t.Helper()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	return New(layout.For(surface.Portrait), fonts, screens.About{}).Showing(atlas.Pictures{Read: commonkit.Picture, Log: models.Log}, models)
}

// FR-026, FR-027: a tap means the part under it, else the nearest named one within 30 pixels on
// the page, whatever size the picture is drawn at; far from any it means none.
func TestThePartUnderATap(t *testing.T) {
	t.Parallel()
	p := painting(t, Models{Read: testkit.Model, Log: &commonkit.Log{}})
	all := func(int) bool { return true }
	grey, _, _ := testkit.Model("")
	for _, times := range []int{1, 2} {
		size := grey.Rect.Size().Mul(times)
		in := image.Rectangle{Max: size}.Add(image.Pt(500, 700))
		edge := in.Min.Add(image.Pt(testkit.ModelEdge*times, size.Y/2)) // where the first part starts
		for what, c := range map[string]struct {
			tap   image.Point
			named func(int) bool
			want  int
		}{
			"its left half":              {in.Min.Add(size.Div(4)), all, 1},
			"its right half":             {in.Max.Sub(size.Div(4)), all, 2},
			"the white beside it":        {edge.Sub(image.Pt(Reach-times, 0)), all, 1},
			"the white far from it":      {edge.Sub(image.Pt(Reach+2*times, 0)), all, 0},
			"beside one that has a name": {in.Min.Add(image.Pt(size.X/2-Reach/2, size.Y/2)), func(n int) bool { return n == 2 }, 2},
			"one that has none":          {in.Min.Add(size.Div(4)), func(n int) bool { return n == 2 }, 0},
			"outside the picture":        {in.Max.Add(size), all, 0},
		} {
			if got := p.PartAt("a view", in, c.tap, c.named); got != c.want {
				t.Errorf("%d times as large, %s: part %d, not %d", times, what, got, c.want)
			}
		}
	}
	if got := p.PartAt("a view", image.Rectangle{}, image.Point{}, all); got != 0 {
		t.Errorf("a picture that is not shown has part %d", got)
	}
}

// NFR-COLOUR-001: a part with a hue is filled with it flat; its lines and the other parts stay as
// they are.
func TestAPartInColour(t *testing.T) {
	t.Parallel()
	grey, parts, _ := testkit.Model("")
	line := image.Pt(60, 60)
	grey.SetGray(line.X, line.Y, color.Gray{Y: outlined})
	red, _ := theme.Named("red")
	img, err := coloured(read{grey: grey, parts: parts}, written(map[int]string{1: "red"}), image.Rectangle{})
	if err != nil {
		t.Fatal(err)
	}
	for at, want := range map[image.Point]color.Color{
		{}: theme.White, {X: 40, Y: 40}: red, {X: 200, Y: 40}: grey.GrayAt(200, 40), line: color.Gray{Y: outlined},
	} {
		if got := color.RGBAModel.Convert(want); img.At(at.X, at.Y) != got {
			t.Errorf("%v is %v, not %v", at, img.At(at.X, at.Y), got)
		}
	}
	for _, hues := range []string{"none=red", "1=pink"} {
		if _, err := coloured(read{grey: grey, parts: parts}, hues, image.Rectangle{}); err == nil {
			t.Errorf("%q is taken", hues)
		}
	}
}

// A picture that cannot be read is said to be so in its place and logged; no tap on it means a part.
func TestAPictureThatCannotBeRead(t *testing.T) {
	t.Parallel()
	log := &commonkit.Log{}
	p := painting(t, Models{Read: func(string) (*image.Gray, *image.Gray16, error) { return nil, nil, commonkit.ErrDown }, Log: log})
	s := p.over(p.Blank())
	at := p.Modelled(s.Sheet, Placed{Of: application.Figure{View: "lost"}, Box: image.Rect(0, 0, 900, 900)})
	if !at[0].Empty() || !log.Says("lost") {
		t.Errorf("it stands at %v", at[0])
	}
	if got := p.PartAt("lost", image.Rect(0, 0, 9, 9), image.Point{}, func(int) bool { return true }); got != 0 {
		t.Errorf("it has part %d", got)
	}
}

// Only a few pictures are held as they were read, so that a long look round keeps no more memory.
func TestFewAreHeld(t *testing.T) {
	t.Parallel()
	reads := 0
	b := newBodies(Models{Read: func(id string) (*image.Gray, *image.Gray16, error) { reads++; return testkit.Model(id) }, Log: &commonkit.Log{}})
	ids := []string{"a", "b", "c", "d", "e"}
	for range 2 {
		for _, id := range ids {
			for range 2 {
				if _, err := b.whole(id); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	if len(b.read) != readHeld || reads != 2*len(ids) {
		t.Errorf("%d are held after %d readings", len(b.read), reads)
	}
}

// FR-029: the words for the body's sides stand at the edges of a picture, the body's right on the
// left; one from the side has none.
func TestTheWordsOverAPicture(t *testing.T) {
	t.Parallel()
	p := painting(t, Models{Read: testkit.Model, Log: &commonkit.Log{}})
	const x, room, y, part, up = 200, 900, 300, 100, 40
	inked := func(s *sheet, from int) (dark int) {
		for px := from; px < from+part; px++ {
			for py := y - up; py < y; py++ {
				if s.Img.RGBAAt(px, py) == theme.Black {
					dark++
				}
			}
		}
		return dark
	}
	for _, of := range []application.Figure{{Caption: "The skeleton, seen from the front", Right: "right", Left: "left"}, {Caption: "The brain, seen from its left side"}} {
		s := p.over(p.Blank())
		p.Turned(s.Sheet, of, atlas.Column{X: x, Room: room, TitleY: y})
		for _, from := range []int{x, x + room - part} {
			if got := inked(s, from) > 0; got != (of.Right != "") {
				t.Errorf("%s: words at %d is %v", of.Caption, from, got)
			}
		}
		if len(s.Cut) > 0 {
			t.Errorf("it is cut: %q", s.Cut)
		}
	}
}
