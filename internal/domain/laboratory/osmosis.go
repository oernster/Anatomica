package laboratory

// GasConstant is R, in joules for each mole and kelvin, as NIST prints it.
const GasConstant = 8.31446261815324

// Solution is something dissolved in water: how much of it, into how many particles each unit falls
// apart and how warm it is.
type Solution struct {
	Particles int
	Dissolved MolesPerCubic
	Warm      Kelvin
}

// Crowd is how much there is of the particles.
func (s Solution) Crowd() MolesPerCubic { return MolesPerCubic(s.Particles) * s.Dissolved }

// Pressure is i c R T, what holds back the water that a sheet lets through to it.
func (s Solution) Pressure() Pascals {
	return Pascals(float64(s.Crowd()) * GasConstant * float64(s.Warm))
}
