package laboratory

// Dial is a quantity the reader sets, in whole steps of its smallest: the least and the most it may
// be, what it is at the first start, how much one tap changes it and how many of the steps make
// one SI unit.
type Dial struct {
	Least, First, Most, Tap int
	Per                     float64
}

// To is the nearest setting to v that the dial has: past a limit it is the limit (FR-087).
func (d Dial) To(v int) int { return min(max(v, d.Least), d.Most) }

// Has says that v is within the limits.
func (d Dial) Has(v int) bool { return d.To(v) == v }

// SI is a setting in the unit of the formulas.
func (d Dial) SI(v int) float64 { return float64(v) / d.Per }

// The dials. The name of each has the step it counts in.
var (
	TubeHundredths    = Dial{10, 50, 100, 5, 1e5} // of a millimetre
	TubeMillimetres   = Dial{100, 500, 1000, 50, 1e3}
	ViscosityTenths   = Dial{10, 40, 100, 5, 1e4} // of a millipascal second
	PressurePascals   = Dial{100, 1000, 5000, 100, 1}
	ArmCentimetres    = Dial{2, 20, 50, 1, 100}
	ForceNewtons      = Dial{1, 10, 100, 1, 1}
	ArmDegrees        = Dial{0, 90, 180, 5, 1}
	OtherCentimetres  = Dial{2, 5, 50, 1, 100}
	OtherDegrees      = Dial{5, 90, 175, 5, 1}
	FocalMillimetres  = Dial{20, 100, 200, 5, 1e3}
	ObjectMillimetres = Dial{20, 300, 1000, 5, 1e3}
	SpreadTenths      = Dial{1, 20, 50, 1, 1e10} // of a thousand-millionth of a square metre a second
	OneTenths         = Dial{0, 10, 100, 5, 10}  // of a mole a cubic metre
	TwoTenths         = Dial{0, 0, 100, 5, 10}
	SheetMicrometres  = Dial{10, 100, 1000, 10, 1e6}
	WeakeningHundreds = Dial{5, 20, 100, 5, 1}    // of one a centimetre, which is one a metre
	BlockTenths       = Dial{0, 100, 300, 5, 1e3} // of a centimetre
	EchoMicroseconds  = Dial{10, 100, 400, 10, 1e6}
	SoundMetres       = Dial{1400, 1540, 1650, 10, 1}
)

// The settings of the experiments, each in the steps of its dial.
type (
	TubeSet      struct{ Radius, Length, Viscosity, Pressure int }
	LeverSet     struct{ Arm, Force, Angle, Other, OtherAngle int }
	LensSet      struct{ Focal, Object int }
	DiffusionSet struct{ Spreads, One, Two, Thickness int }
	ScannerSet   struct{ Weakening, Block, Echo, Sound int }
)

// The settings of the first start, which Reset gives back (FR-086).
var (
	FirstTube      = TubeSet{TubeHundredths.First, TubeMillimetres.First, ViscosityTenths.First, PressurePascals.First}
	FirstLever     = LeverSet{ArmCentimetres.First, ForceNewtons.First, ArmDegrees.First, OtherCentimetres.First, OtherDegrees.First}
	FirstLens      = LensSet{FocalMillimetres.First, ObjectMillimetres.First}
	FirstDiffusion = DiffusionSet{SpreadTenths.First, OneTenths.First, TwoTenths.First, SheetMicrometres.First}
	FirstScanner   = ScannerSet{WeakeningHundreds.First, BlockTenths.First, EchoMicroseconds.First, SoundMetres.First}
)

// Holds says that every setting is within its limits. A set with nothing in it does not hold.
func (s TubeSet) Holds() bool {
	return TubeHundredths.Has(s.Radius) && TubeMillimetres.Has(s.Length) && ViscosityTenths.Has(s.Viscosity) && PressurePascals.Has(s.Pressure)
}

func (s LeverSet) Holds() bool {
	return ArmCentimetres.Has(s.Arm) && ForceNewtons.Has(s.Force) && ArmDegrees.Has(s.Angle) && OtherCentimetres.Has(s.Other) && OtherDegrees.Has(s.OtherAngle)
}

func (s LensSet) Holds() bool {
	return FocalMillimetres.Has(s.Focal) && ObjectMillimetres.Has(s.Object)
}

func (s DiffusionSet) Holds() bool {
	return SpreadTenths.Has(s.Spreads) && OneTenths.Has(s.One) && TwoTenths.Has(s.Two) && SheetMicrometres.Has(s.Thickness)
}

func (s ScannerSet) Holds() bool {
	return WeakeningHundreds.Has(s.Weakening) && BlockTenths.Has(s.Block) && EchoMicroseconds.Has(s.Echo) && SoundMetres.Has(s.Sound)
}

// Tube is what the settings describe. So are the others below.
func (s TubeSet) Tube() Tube {
	return Tube{
		Radius: Metres(TubeHundredths.SI(s.Radius)), Length: Metres(TubeMillimetres.SI(s.Length)), Viscosity: PascalSeconds(ViscosityTenths.SI(s.Viscosity)),
		Pressure: Pascals(PressurePascals.SI(s.Pressure)), Density: TubeDensity,
	}
}

// Turning is the force that turns the lever; Balance the one that holds it.
func (s LeverSet) Turning() Arm {
	return Arm{Length: Metres(ArmCentimetres.SI(s.Arm)), Force: Newtons(ForceNewtons.SI(s.Force)), Degrees: s.Angle}
}

func (s LeverSet) Balance() (Newtons, bool) {
	return Balancing(s.Turning().Torque(), Metres(OtherCentimetres.SI(s.Other)), s.OtherAngle)
}

func (s LensSet) Lens() Lens { return Lens(s) }

func (s DiffusionSet) Sheet() Sheet {
	return Sheet{
		Spreads: SquareMetresPerSec(SpreadTenths.SI(s.Spreads)), One: MolesPerCubic(OneTenths.SI(s.One)), Two: MolesPerCubic(TwoTenths.SI(s.Two)),
		Thickness: Metres(SheetMicrometres.SI(s.Thickness)),
	}
}

func (s ScannerSet) Beam() Beam {
	return Beam{Attenuation: PerMetre(WeakeningHundreds.SI(s.Weakening)), Thickness: Metres(BlockTenths.SI(s.Block))}
}

func (s ScannerSet) Sounding() Echo {
	return Echo{Speed: MetresPerSecond(SoundMetres.SI(s.Sound)), After: Seconds(EchoMicroseconds.SI(s.Echo))}
}
