package laboratory

import (
	"math"
	"testing"
)

// FR-095: after the half thickness half of the beam is left; that of the first settings is 3.4657 cm.
func TestHalfABeam(t *testing.T) {
	t.Parallel()
	b := FirstScanner.Beam()
	if got := float64(b.Half()); math.Abs(got-.034657359) > 1e-9 {
		t.Errorf("half is left after %g m", got)
	}
	b.Thickness = b.Half()
	if got := b.Through(); math.Abs(got-.5) > near {
		t.Errorf("%g is left there", got)
	}
}

// FR-094: the first sheet lets 99% through after 2.684 s, as the sum of its first thousand waves
// says too, which is not what the app adds up.
func TestWhenASheetIsSteady(t *testing.T) {
	t.Parallel()
	s := FirstDiffusion.Sheet()
	after := float64(s.Steady())
	if math.Abs(after-2.68415885) > 1e-6 {
		t.Errorf("it is steady after %g s", after)
	}
	share, sign := 1.0, -1.0
	for n := 1; n <= 1000; n++ {
		share += 2 * sign * math.Exp(-float64(n*n)*math.Pi*math.Pi*float64(s.Spreads)*after/float64(s.Thickness*s.Thickness))
		sign = -sign
	}
	if math.Abs(share-.99) > 1e-6 {
		t.Errorf("%g of it comes out by then", share)
	}
}
