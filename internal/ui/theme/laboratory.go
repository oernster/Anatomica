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

// A rod with what pulls at it; a wall and a warm side, then the ways heat goes from it: through a wall,
// off with the air and in rays.
var (
	Rod     = shared.Yellow
	Pulling = shared.Red
	Wall    = shared.Yellow
	Warm    = shared.Orange
	Ways    = [3]color.RGBA{shared.Red, shared.Blue, shared.Purple}
)

// A place of a carrier that is taken; the line of a carrier whose places are taken one like another.
var (
	Taken = shared.Blue
	Even  = shared.Orange
)

// What a pump holds while it is drawn in and while it is squeezed, what goes in and out; the loop of a
// cycle.
var (
	Drawn    = shared.Cyan
	Squeezed = shared.Red
	Flowing  = shared.Blue
	Loop     = shared.Yellow
)

// Water with something dissolved in it and the inside of a membrane; what pushes across and what holds
// that back.
var (
	Tank        = shared.Cyan
	Dissolved   = shared.Orange
	Within      = shared.Yellow
	Crowding    = shared.Blue
	HoldingBack = shared.Red
)

// Another is a line beside the reader's own that differs from it in one setting.
var Another = shared.Blue

// Flesh is the body in a drawing of how a picture comes about. Sent is what is sent into it and
// Back what comes out of it to be measured.
var (
	Flesh = shared.Named("d0d0d0")
	Sent  = shared.Red
	Back  = shared.Blue
)
