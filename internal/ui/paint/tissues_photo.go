package paint

import (
	"image"
	"sync"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"

	"anatomica/internal/application"
)

// photoSizes are how large the photographs are that were read, by their keys: a bar beside one is worked
// out from the width it has on the screen.
type photoSizes struct {
	mu sync.Mutex
	of map[string]image.Point
}

// noting is from with the size of every whole photograph it reads noted.
func (z *photoSizes) noting(from atlas.Pictures) atlas.Pictures {
	read := from.Read
	from.Read = func(key string, small bool) (image.Image, error) {
		img, err := read(key, small)
		if err == nil && !small {
			z.mu.Lock()
			defer z.mu.Unlock()
			z.of[key] = img.Bounds().Size()
		}
		return img, err
	}
	return from
}

// size is that of a photograph that was drawn; nothing for one that could not be read.
func (z *photoSizes) size(key string) image.Point {
	z.mu.Lock()
	defer z.mu.Unlock()
	return z.of[key]
}

// How the facts beside a photograph and the bar under it are drawn.
const (
	factPx, factStep, factAir = atlas.AxisPx, 42, 12
	factNames                 = 232
	barTall, sizeStep         = 84, 40 // the bar with the air to the facts; the line under it with the size
	barAir                    = 24     // between the bar, its label and the size
)

var factSet = atlas.Set{Px: factPx, Step: factStep, Air: factAir}

// microscoped draws a photograph through the microscope over the bar and all that has to stand
// beside it (FR-053, FR-054) within r, whole or cut to the shape of its place. It answers where the
// photograph and the bar are and where the next line under them would stand. Where the photograph
// cannot be read there is no bar.
func (p *Painter) microscoped(s *sheet, of application.MicroPhoto, r image.Rectangle, cuts bool) (photo, bar image.Rectangle, end int) {
	facts := atlas.Column{X: r.Min.X, Room: r.Dx()}
	box, tall := r, barTall
	if cuts || !s.inALine(of, r.Dx()) {
		tall += sizeStep
	}
	box.Max.Y = r.Max.Y - s.RecordEnd(of.Facts, facts, factNames, factSet) - tall + factStep
	key := ofAMicrograph + of.ID
	s.Photographs(p.photographs, false, cuts, atlas.Shown{Key: key, Held: true, Box: box})
	if size := p.sizes.size(key); size != (image.Point{}) {
		photo = box
		if cuts {
			shape := canvas.Inside(box.Size(), size) // the part of the photograph that fills its place
			of = of.Cut(float64(shape.X) / float64(size.X))
		} else {
			on := canvas.Inside(size, box.Size())
			photo = image.Rectangle{Max: on}.Add(box.Min.Add(box.Size().Sub(on).Div(2)))
		}
		bar = s.scaleBar(of, photo, box)
	}
	facts.TitleY = box.Max.Y + tall
	return photo, bar, s.Record(of.Facts, facts, factNames, factSet)
}

// inALine reports whether the size of a photograph has room behind the bar and its label where the
// picture is so wide.
func (s *sheet) inALine(of application.MicroPhoto, wide int) bool {
	bar := int(of.Share*float64(wide)) + barAir + s.WidthOf(of.Bar, atlas.KeyPx, canvas.SansBold) + barAir
	return of.Share == 0 || bar+s.WidthOf(of.Size, factPx, canvas.Sans) <= wide
}

// scaleBar draws the bar under a photograph as long as what it stands for is there, with how large
// the picture is; it answers the bar, empty where no size is known (FR-055).
func (s *sheet) scaleBar(of application.MicroPhoto, photo, box image.Rectangle) (bar image.Rectangle) {
	const (
		down, thick, tick, drop = 24, 8, 26, 12 // to the bar; its ends; from it to its label's baseline
	)
	y, x := box.Max.Y+down+drop, photo.Min.X
	if of.Share > 0 {
		long := int(of.Share * float64(photo.Dx()))
		bar = image.Rect(photo.Min.X, box.Max.Y+down-thick/2, photo.Min.X+long, box.Max.Y+down+thick/2)
		s.Fill(bar, theme.Black)
		for _, end := range []int{bar.Min.X, bar.Max.X - thick} {
			s.Fill(image.Rect(end, box.Max.Y+down-tick/2, end+thick, box.Max.Y+down+tick/2), theme.Black)
		}
		x = s.Say(of.Bar, image.Pt(bar.Max.X+barAir, y), atlas.KeyPx, canvas.SansBold, theme.Black, canvas.Start) + barAir
	}
	if wide := s.WidthOf(of.Size, factPx, canvas.Sans); x+wide > box.Max.X {
		x = max(box.Min.X, min(photo.Min.X, box.Max.X-wide))
		if of.Share > 0 {
			y += sizeStep
		}
	}
	s.Label(of.Size, image.Pt(x, y), box.Dx(), factPx, canvas.Sans, canvas.Start)
	return bar
}
