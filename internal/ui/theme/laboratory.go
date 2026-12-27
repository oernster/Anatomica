package theme

import (
	"image/color"

	shared "remarkablepro-common/ui/theme"
)

// Warned is a sentence that says that a law does not hold. It is bold too.
var Warned = shared.Note

// A lever: its arm, the force that turns it and the one that holds it.
var (
	Bar     = shared.Yellow
	Turning = shared.Red
	Holding = shared.Blue
)

// Rays are the three a thing sends through a lens: the one along the axis, the one through the
// middle and the last.
var Rays = [3]color.RGBA{shared.Red, shared.Orange, shared.Purple}

// A sheet with a substance on both sides and which way that goes.
var (
	Film      = shared.Yellow
	Substance = shared.Blue
	Passing   = shared.Red
)

// What a scanner measures: a ray that goes straight on, a sound there and back, what sends it and
// the layer it turns at.
var (
	Straight = shared.Red
	Sound    = shared.Blue
	Sender   = shared.Yellow
	Layer    = shared.Orange
)

// The levels of water and of air on the chart of the Hounsfield numbers.
var (
	Water = shared.Blue
	Air   = shared.Cyan
)

// Flesh is the body in a drawing of how a picture comes about. Sent is what is sent into it and
// Back what comes out of it to be measured.
var (
	Flesh = shared.Named("d0d0d0")
	Sent  = shared.Red
	Back  = shared.Blue
)
