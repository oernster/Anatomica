package laboratory

import "math"

// The shares of places taken between which the source of the formula finds it good.
const (
	LeastTold = .2
	MostTold  = .8
)

// Carrier is a made-up one: the pressure at which half of its places are taken and how steeply they
// fill about that.
type Carrier struct{ Half, Steepness float64 }

// Taken is pⁿ / (P₅₀ⁿ + pⁿ), the share of the places that are taken at a pressure.
func (c Carrier) Taken(pressure float64) float64 {
	if pressure == 0 {
		return 0
	}
	p := math.Pow(pressure, c.Steepness)
	return p / (math.Pow(c.Half, c.Steepness) + p)
}

// Pressure is the one at which a share of the places is taken.
func (c Carrier) Pressure(share float64) float64 {
	return c.Half * math.Pow(share/(1-share), 1/c.Steepness)
}

// Told says that a share is one for which the formula is good.
func Told(share float64) bool {
	const slack = 1e-12 // what the last digit of a sum may be out by
	return share >= LeastTold-slack && share <= MostTold+slack
}
