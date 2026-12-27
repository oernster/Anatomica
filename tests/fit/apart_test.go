package fit

import "testing"

// FR-013: what the first start says fits its page.
func TestTheNoticeFits(t *testing.T) {
	over(t, func(r rig) { r.Fits("the first start", r.p.Notice()) })
}
