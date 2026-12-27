package theme

import (
	"fmt"
	"image/color"
	"slices"
	"testing"
)

// NFR-COLOUR-001: whatever the app draws is black, white, a grey or one of the seven pure hues; no
// two parts of one drawing that lie side by side share one.
func TestOnlyPureHuesAndGreys(t *testing.T) {
	t.Parallel()
	pure := []string{"ff0000", "ff8000", "ffff00", "00ff00", "00ffff", "0000ff", "8000ff"}
	parts := []color.RGBA{White, Black, Grey}
	for _, name := range []string{"red", "orange", "yellow", "green", "cyan", "blue", "purple"} {
		hue, known := Named(name)
		if !known {
			t.Errorf("%s is no hue", name)
		}
		parts = append(parts, hue)
	}
	if _, known := Named("pink"); known {
		t.Error("pink is a hue")
	}
	for what, of := range map[string][]color.RGBA{
		"the page": {White, Black, Grey}, "a line of time": {White, Black, Dated}, "a liquid": {White, Black, Grey, Liquid, Strokes},
		"a lens": {White, Black, Glass, Ray}, "a body model": parts,
	} {
		var seen []string
		for _, c := range of {
			n := fmt.Sprintf("%02x%02x%02x", c.R, c.G, c.B)
			if grey := c.R == c.G && c.G == c.B; !grey && !slices.Contains(pure, n) || slices.Contains(seen, n) {
				t.Errorf("%s: %s is no pure hue of its own", what, n)
			}
			seen = append(seen, n)
		}
	}
}
