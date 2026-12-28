package laboratory

import "math"

// RodLength is how long every rod is.
const RodLength Metres = .1

// Rod is one of one material that is pulled along its axis; one with an inner radius is hollow.
type Rod struct {
	Pull         Newtons
	Outer, Inner Metres
	Length       Metres
	Stiffness    Pascals
}

// Area is π(r₂² − r₁²), what the rod is cut across.
func (r Rod) Area() SquareMetres {
	return SquareMetres(math.Pi * float64(r.Outer-r.Inner) * float64(r.Outer+r.Inner))
}

// Stress is F / A.
func (r Rod) Stress() Pascals { return Pascals(float64(r.Pull) / float64(r.Area())) }

// Strain is σ / E, how much longer the rod grows as a share of its length.
func (r Rod) Strain() float64 { return float64(r.Stress()) / float64(r.Stiffness) }

// Growth is ε L.
func (r Rod) Growth() Metres { return Metres(r.Strain() * float64(r.Length)) }
