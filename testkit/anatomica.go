// Package testkit holds what the app's tests share: what is built in, read once, with the day
// of every test. Only test files may import it; the structural guard refuses it anywhere else.
package testkit

import (
	"image"
	"sync"
	"time"

	"remarkablepro-common/domain/dates"
	commonkit "remarkablepro-common/testkit"

	"anatomica/internal/application"
	"anatomica/internal/infrastructure/packed"
)

var loaded = sync.OnceValue(func() application.Sources {
	all, err := packed.Load()
	if err != nil {
		panic(err) // a build defect, which packed's own test names
	}
	return application.Sources(all)
})

// Sources are what is built in, read once.
func Sources() application.Sources { return loaded() }

// Today is the day of every test.
var Today = dates.Date{Year: 2026, Month: time.December, Day: 27}

// Own is the tablet's clock, which a test may set, with what the reader chose for good. Picks is
// what a quiz picks each time, as far as there are so many.
type Own struct {
	Picks   int
	Day     dates.Date
	Choices *commonkit.Kept[application.Choice]
}

// NewOwn is one on the day of every test, after the first start.
func NewOwn() *Own {
	return &Own{Day: Today, Choices: &commonkit.Kept[application.Choice]{State: application.Choice{Told: true}}}
}

// Kept is it as the desk is given it.
func (o *Own) Kept() application.Own {
	return application.Own{Today: func() dates.Date { return o.Day }, Choices: o.Choices, Pick: func(n int) int { return min(o.Picks, n-1) }}
}

// Picture stands for a photograph: a plain grey one, so that a photograph changed or added
// changes no golden image.
func Picture(string, bool) (image.Image, error) {
	const wide, tall, grey = 400, 300, 0xc0
	img := image.NewGray(image.Rect(0, 0, wide, tall))
	for i := range img.Pix {
		img.Pix[i] = grey
	}
	return img, nil
}

// View is a real picture of a body model, for a test of what is seen on it.
func View(id string) (*image.Gray, *image.Gray16, error) { return packed.View(id) }

// Halves are how many parts Model has; ModelEdge is the white round them.
const (
	Halves    = 2
	ModelEdge = 20
)

// Model stands for a picture of a body model: a grey body on white paper, its left half the part
// 1 and its right half the part 2.
func Model(string) (*image.Gray, *image.Gray16, error) {
	const wide, tall, edge, grey, paper = 300, 400, ModelEdge, 0xc0, 0xff
	img, of := image.NewGray(image.Rect(0, 0, wide, tall)), image.NewGray16(image.Rect(0, 0, wide, tall))
	for y := range tall {
		for x := range wide {
			i := img.PixOffset(x, y)
			if img.Pix[i] = paper; x < edge || x >= wide-edge || y < edge || y >= tall-edge {
				continue
			}
			img.Pix[i] = grey
			of.Pix[of.PixOffset(x, y)+1] = uint8(1 + Halves*x/wide)
		}
	}
	return img, of, nil
}
