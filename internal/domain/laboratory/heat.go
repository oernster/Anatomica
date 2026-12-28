package laboratory

// CelsiusNought is the nought of the Celsius scale.
const CelsiusNought Kelvin = 273.15

// stefanBoltzmann is that constant, in watts for each square metre and kelvin to the fourth.
const stefanBoltzmann = 5.670374419e-8

// Passing is what decides how much heat goes from a warm side to a cool one through each square
// metre: by a wall, by the air going past or by rays.
type Passing struct {
	Conductivity WattsPerMetreKelvin
	Thickness    Metres
	Convection   WattsPerSquareKelvin
	Emissivity   float64
	Warm, Cool   Kelvin
}

// Conducted is k(T₁ − T₂) / d.
func (p Passing) Conducted() WattsPerSquare {
	return WattsPerSquare(float64(p.Conductivity) * float64(p.Warm-p.Cool) / float64(p.Thickness))
}

// Carried is h(T₁ − T₂).
func (p Passing) Carried() WattsPerSquare {
	return WattsPerSquare(float64(p.Convection) * float64(p.Warm-p.Cool))
}

// Radiated is εσ(T₁⁴ − T₂⁴), taken apart so that two sides nearly alike lose no digits.
func (p Passing) Radiated() WattsPerSquare {
	a, b := float64(p.Warm), float64(p.Cool)
	return WattsPerSquare(p.Emissivity * stefanBoltzmann * (a - b) * (a + b) * (a*a + b*b))
}
