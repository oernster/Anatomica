package packed

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"path"
)

// What the names of the two files of a picture of a body model end in, after its ID.
const (
	greyEnds = ".png"
	mapEnds  = ".map.png"
)

// View is a picture of a body model by its ID: the grey one with the number of the part at each of
// its points, 0 for the paper.
func View(id string) (*image.Gray, *image.Gray16, error) {
	grey, err := decoded(id + greyEnds)
	if err != nil {
		return nil, nil, err
	}
	numbers, err := decoded(id + mapEnds)
	if err != nil {
		return nil, nil, err
	}
	if grey.Bounds() != numbers.Bounds() {
		return nil, nil, fmt.Errorf("%w: %s is %v and its map %v", ErrData, id, grey.Bounds(), numbers.Bounds())
	}
	shades := inGrey(grey)
	if wide, ok := numbers.(*image.Gray16); ok {
		return shades, wide, nil
	}
	narrow, ok := numbers.(*image.Gray)
	if !ok {
		return nil, nil, fmt.Errorf("%w: the map of %s is no list of numbers", ErrData, id)
	}
	out := image.NewGray16(narrow.Rect)
	for i, n := range narrow.Pix {
		out.Pix[2*i+1] = n // the lower of the two bytes of each number
	}
	return shades, out, nil
}

// inGrey is a picture in shades of grey. One with a list of its colours has each looked up once, not
// at every point, which took most of a second for a page of them on the tablet.
func inGrey(img image.Image) *image.Gray {
	out := image.NewGray(img.Bounds())
	listed, ok := img.(*image.Paletted)
	if !ok {
		draw.Draw(out, out.Rect, img, out.Rect.Min, draw.Src)
		return out
	}
	var shades [math.MaxUint8 + 1]uint8
	for i, c := range listed.Palette {
		shades[i] = color.GrayModel.Convert(c).(color.Gray).Y
	}
	for i, n := range listed.Pix {
		out.Pix[i] = shades[n]
	}
	return out
}

func decoded(name string) (image.Image, error) {
	f, err := files.Open(path.Join(under, Views, name))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("%w: %s: %v", ErrData, name, err)
	}
	return img, nil
}
