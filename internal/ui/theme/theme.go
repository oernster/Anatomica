// Package theme is where the app's colours live: the shared module's pure hues and greys, since a
// muted shade reads as grey on the panel (NFR-COLOUR-001). Each thing coloured is named beside its
// colour. None is told by its colour alone (NFR-COLOUR-004). The hues of a body model's parts are
// words in the data, which Named turns into colours.
package theme

import (
	"image/color"

	shared "remarkablepro-common/ui/theme"
)

// The page's ground and its ink.
var (
	White = shared.White
	Black = shared.Black
	Grey  = shared.Grey
)

// Dated is a moment on the line of time.
var Dated = shared.Red

// Liquid is what runs in a drawing; Strokes are the lines that show how it flows.
var (
	Liquid  = shared.Cyan
	Strokes = shared.Blue
)

// Glass is a lens; Ray a line of light through it.
var (
	Glass = shared.Cyan
	Ray   = shared.Red
)

// hues are the seven by their words.
var hues = map[string]color.RGBA{
	"red": shared.Red, "orange": shared.Orange, "yellow": shared.Yellow, "green": shared.Green, "cyan": shared.Cyan, "blue": shared.Blue, "purple": shared.Purple,
}

// Named is the hue a picture of a body model gives a part, by its word; false for any other word.
func Named(word string) (hue color.RGBA, known bool) {
	hue, known = hues[word]
	return hue, known
}
