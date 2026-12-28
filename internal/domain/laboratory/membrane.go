package laboratory

import "math"

// Faraday is the charge of a mole of single charges in coulombs, as NIST prints it.
const Faraday = 96485.33212

// Membrane has one kind of ion on both sides: how much of it there is on each, its charge with its
// sign and how warm it is.
type Membrane struct {
	Outside, Inside MolesPerCubic
	Charge          int
	Warm            Kelvin
}

// Potential is (R T / (z F)) ln(cₒ / cᵢ), that of the inside against the outside at which the ion is at
// balance; two sides alike have 0 itself. There is none where a side has nothing of the ion nor for one
// without a charge (FR-102).
func (m Membrane) Potential() (Volts, bool) {
	if m.Outside <= 0 || m.Inside <= 0 || m.Charge == 0 {
		return 0, false
	}
	if m.Outside == m.Inside {
		return 0, true
	}
	return Volts(GasConstant * float64(m.Warm) / (float64(m.Charge) * Faraday) * math.Log1p(float64((m.Outside-m.Inside)/m.Inside))), true
}
