package laboratory

import "math"

// Tube is a stiff round one with a liquid pushed through it (FR-088 to FR-090).
type Tube struct {
	Radius, Length Metres
	Viscosity      PascalSeconds
	Pressure       Pascals // of one end above the other
	Density        KilogramsPerCubic
}

// TubeDensity is what is taken for granted of the liquid.
const TubeDensity KilogramsPerCubic = 1000

const (
	poiseuille = 8.0
	fourth     = 4
	// Laminar is the Reynolds number below which the law holds.
	Laminar = 2000
	// AtEase and AtLeast are how long the tube has to be against its width and its Reynolds number:
	// from the first the law holds, below the second it does not.
	AtEase  = 0.6
	AtLeast = 0.3
	// slack is how far a limit may be missed by the rounding of a float.
	slack = 1e-12
)

// Resistance is 8μL / (πr⁴).
func (t Tube) Resistance() Resistance {
	return Resistance(poiseuille * float64(t.Viscosity) * float64(t.Length) / (math.Pi * math.Pow(float64(t.Radius), fourth)))
}

// Flow is πr⁴ΔP / (8μL).
func (t Tube) Flow() CubicMetresPerSecond {
	return CubicMetresPerSecond(float64(t.Pressure) / float64(t.Resistance()))
}

// Reynolds is 2ρQ / (πμr) without a sign.
func (t Tube) Reynolds() float64 {
	return math.Abs(2 * float64(t.Density) * float64(t.Flow()) / (math.Pi * float64(t.Viscosity) * float64(t.Radius)))
}

// Slender is L / (Re · 2r); it has no end where nothing flows.
func (t Tube) Slender() float64 {
	re := t.Reynolds()
	if re == 0 {
		return math.Inf(1)
	}
	return float64(t.Length) / (re * 2 * float64(t.Radius))
}

// Law is whether the formula may be trusted.
type Law int

// What it may be. Where it is Broken no flow is shown.
const (
	Holds Law = iota
	NearTheEdge
	Broken
)

// String is it in words.
func (l Law) String() string {
	return [...]string{"the law holds", "near the edge of the law", "the law does not hold"}[l]
}

// Law is whether it holds for the tube.
func (t Tube) Law() Law {
	switch re, x := t.Reynolds(), t.Slender(); {
	case re >= Laminar, x < AtLeast-slack:
		return Broken
	case x < AtEase-slack:
		return NearTheEdge
	}
	return Holds
}
