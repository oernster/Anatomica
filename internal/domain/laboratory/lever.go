package laboratory

import "math"

// halfTurn is 180 degrees, which is π radians.
const halfTurn = 180

// Arm is a force on a lever: how far from the pivot it acts and at what angle to the arm, in whole
// degrees (FR-091).
type Arm struct {
	Length  Metres
	Force   Newtons
	Degrees int
}

// square is the sine of the angle; exactly 0 along the arm, which that of the nearest number is not.
func (a Arm) square() float64 {
	if a.Degrees%halfTurn == 0 {
		return 0
	}
	return math.Sin(float64(a.Degrees) * math.Pi / halfTurn)
}

// Torque is rF sin θ.
func (a Arm) Torque() NewtonMetres {
	return NewtonMetres(float64(a.Length) * float64(a.Force) * a.square())
}

// Balancing is the force that holds a torque at another length and angle. It reports false along
// the arm, where none does.
func Balancing(against NewtonMetres, length Metres, degrees int) (Newtons, bool) {
	by := float64(Arm{Length: length, Force: 1, Degrees: degrees}.Torque())
	if by == 0 {
		return 0, false
	}
	return Newtons(float64(against) / by), true
}
