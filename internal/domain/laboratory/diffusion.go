package laboratory

import "math"

// Sheet is a thin one with a substance on both of its sides (FR-094).
type Sheet struct {
	Spreads   SquareMetresPerSec
	One, Two  MolesPerCubic
	Thickness Metres
}

// Flux is D(c₁ − c₂) / d, from side one to side two; below 0 it goes the other way.
func (s Sheet) Flux() Flux {
	return Flux(float64(s.Spreads) * float64(s.One-s.Two) / float64(s.Thickness))
}

// Steady is how long a sheet that starts empty takes until 99% of the flux comes out of it. All
// but the slowest wave of what is still missing, 2 exp(−π² D t / d²), has long died out by then.
func (s Sheet) Steady() Seconds {
	const missing = .01
	return Seconds(math.Log(2/missing) / (math.Pi * math.Pi) * float64(s.Thickness) * float64(s.Thickness) / float64(s.Spreads))
}
