package application

import "remarkablepro-common/application/atlas"

// Plot is what the chart of an experiment has beside one curve: more lines than one, a loop
// with its words inside it or a point for which there is no figure. What has no words is not there.
// Nought says that a line goes across at 0.
type Plot struct {
	Lines  []ChartLine
	Nought bool
	Loop   string
	Untold atlas.ChartPoint
}

// LineOf says what one of several lines is of.
type LineOf int

// They are.
const (
	OfAWall LineOf = iota
	OfAir
	OfRays
	OfTheCarrier
	OfAnEvenOne // a carrier with a steepness of 1
	OfTheChosen // of the reader's own setting, among others that differ in that alone
	OfAnother
	OfAnotherCharge
)

// ChartLine is one of several, in pieces. Its name stands by the place across that At says. Own is
// where the reader's own settings stand on it, for a line that has such a place.
type ChartLine struct {
	Of     LineOf
	Says   string
	At     [2]float64
	Pieces []LinePiece
	Own    *[2]float64
}

// LinePiece is a part of a line; a broken one is where its formula is poor.
type LinePiece struct {
	Of     [][2]float64
	Broken bool
}

// traced is a line of so many steps from one place across to another.
func traced(from, to float64, steps int, up func(float64) float64) (out [][2]float64) {
	for i := range steps + 1 {
		x := from + (to-from)*float64(i)/float64(steps)
		out = append(out, [2]float64{x, up(x)})
	}
	return out
}
