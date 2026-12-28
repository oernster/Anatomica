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

// Next is the setting a tap from v up or down goes to: the nearest that whole taps from nought reach. A
// limit between two of them is one tap from the nearer (FR-087).
func (d Dial) Next(v, way int) int {
	past := (v%d.Tap + d.Tap) % d.Tap
	switch {
	case way > 0:
		return d.To(v - past + d.Tap)
	case past > 0:
		return d.To(v - past)
	}
	return d.To(v - d.Tap)
}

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
	PullNewtons       = Dial{0, 200, 1000, 50, 1}
	StiffGigapascals  = Dial{5, 20, 200, 5, 1e-9}
	OuterMillimetres  = Dial{5, 10, 20, 1, 1e3}
	InnerMillimetres  = Dial{0, 0, 15, 1, 1e3}
	WarmCelsius       = Dial{0, 40, 100, 1, 1} // from the nought of that scale
	CoolCelsius       = Dial{0, 20, 100, 1, 1}
	ConductingTenths  = Dial{1, 5, 20, 1, 10}
	WallMillimetres   = Dial{5, 20, 100, 5, 1e3}
	ConvectingWatts   = Dial{1, 10, 50, 1, 1}
	EmittingHundreds  = Dial{5, 90, 100, 5, 100}
	PressureUnits     = Dial{0, 20, 100, 1, 1} // made up, as are those below
	HalfwayUnits      = Dial{5, 20, 60, 1, 1}
	SteepTenths       = Dial{10, 30, 40, 1, 10}
	FullestUnits      = Dial{50, 100, 100, 5, 1}
	EmptiestUnits     = Dial{0, 40, 45, 5, 1}
	LowUnits          = Dial{0, 5, 20, 1, 1}
	HighUnits         = Dial{30, 60, 100, 5, 1}
	CyclesEachMinute  = Dial{1, 10, 60, 1, 1}
	DissolvedMoles    = Dial{0, 100, 200, 5, 1} // a cubic metre, as are those of the membrane
	SolutionCelsius   = Dial{0, 25, 50, 1, 1}
	ParticlesEach     = Dial{1, 1, 3, 1, 1}
	OutsideMoles      = Dial{1, 100, 200, 5, 1} // with none on one side there is no potential
	InsideMoles       = Dial{1, 10, 200, 5, 1}
	IonCharge         = Dial{-2, 1, 2, 1, 1} // never nought
	MembraneCelsius   = Dial{0, 25, 50, 1, 1}
)

// The settings of the experiments, each in the steps of its dial.
type (
	TubeSet      struct{ Radius, Length, Viscosity, Pressure int }
	LeverSet     struct{ Arm, Force, Angle, Other, OtherAngle int }
	LensSet      struct{ Focal, Object int }
	DiffusionSet struct{ Spreads, One, Two, Thickness int }
	ScannerSet   struct{ Weakening, Block, Echo, Sound int }
	RodSet       struct{ Pull, Stiffness, Outer, Inner int }
	HeatSet      struct{ Warm, Cool, Conductivity, Thickness, Convection, Emissivity int }
	BindingSet   struct{ Pressure, Half, Steepness int }
	PumpSet      Pump // its steps are its units
	OsmosisSet   struct{ Dissolved, Temperature, Particles int }
	MembraneSet  struct{ Outside, Inside, Charge, Temperature int }
)

// The settings of the first start, which Reset gives back (FR-086).
var (
	FirstTube      = TubeSet{TubeHundredths.First, TubeMillimetres.First, ViscosityTenths.First, PressurePascals.First}
	FirstLever     = LeverSet{ArmCentimetres.First, ForceNewtons.First, ArmDegrees.First, OtherCentimetres.First, OtherDegrees.First}
	FirstLens      = LensSet{FocalMillimetres.First, ObjectMillimetres.First}
	FirstDiffusion = DiffusionSet{SpreadTenths.First, OneTenths.First, TwoTenths.First, SheetMicrometres.First}
	FirstScanner   = ScannerSet{WeakeningHundreds.First, BlockTenths.First, EchoMicroseconds.First, SoundMetres.First}
	FirstRod       = RodSet{PullNewtons.First, StiffGigapascals.First, OuterMillimetres.First, InnerMillimetres.First}
	FirstHeat      = HeatSet{WarmCelsius.First, CoolCelsius.First, ConductingTenths.First, WallMillimetres.First, ConvectingWatts.First, EmittingHundreds.First}
	FirstBinding   = BindingSet{PressureUnits.First, HalfwayUnits.First, SteepTenths.First}
	FirstPump      = PumpSet{FullestUnits.First, EmptiestUnits.First, LowUnits.First, HighUnits.First, CyclesEachMinute.First}
	FirstOsmosis   = OsmosisSet{DissolvedMoles.First, SolutionCelsius.First, ParticlesEach.First}
	FirstMembrane  = MembraneSet{OutsideMoles.First, InsideMoles.First, IonCharge.First, MembraneCelsius.First}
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

// Wide is the dial of the outer radius beside the inner one there is, Hollow that of the inner beside
// the outer: a rod has a wall of one step or more.
func (s RodSet) Wide() Dial {
	d := OuterMillimetres
	d.Least = max(d.Least, s.Inner+1)
	return d
}

func (s RodSet) Hollow() Dial {
	d := InnerMillimetres
	d.Most = min(d.Most, s.Outer-1)
	return d
}

func (s RodSet) Holds() bool {
	return PullNewtons.Has(s.Pull) && StiffGigapascals.Has(s.Stiffness) && OuterMillimetres.Has(s.Outer) && s.Hollow().Has(s.Inner)
}

// Warmer is the dial of the warm side beside the cool one there is, Cooler that of the cool side:
// the warm one is never the cooler.
func (s HeatSet) Warmer() Dial {
	d := WarmCelsius
	d.Least = max(d.Least, s.Cool)
	return d
}

func (s HeatSet) Cooler() Dial {
	d := CoolCelsius
	d.Most = min(d.Most, s.Warm)
	return d
}

func (s HeatSet) Holds() bool {
	return WarmCelsius.Has(s.Warm) && s.Cooler().Has(s.Cool) && ConductingTenths.Has(s.Conductivity) && WallMillimetres.Has(s.Thickness) && ConvectingWatts.Has(s.Convection) &&
		EmittingHundreds.Has(s.Emissivity)
}

func (s BindingSet) Holds() bool {
	return PressureUnits.Has(s.Pressure) && HalfwayUnits.Has(s.Half) && SteepTenths.Has(s.Steepness)
}

func (s PumpSet) Holds() bool {
	return FullestUnits.Has(s.Fullest) && EmptiestUnits.Has(s.Emptiest) && LowUnits.Has(s.Low) && HighUnits.Has(s.High) && CyclesEachMinute.Has(s.Cycles)
}

func (s OsmosisSet) Holds() bool {
	return DissolvedMoles.Has(s.Dissolved) && SolutionCelsius.Has(s.Temperature) && ParticlesEach.Has(s.Particles)
}

func (s MembraneSet) Holds() bool {
	return OutsideMoles.Has(s.Outside) && InsideMoles.Has(s.Inside) && IonCharge.Has(s.Charge) && s.Charge != 0 && MembraneCelsius.Has(s.Temperature)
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

func (s RodSet) Rod() Rod {
	return Rod{
		Pull: Newtons(PullNewtons.SI(s.Pull)), Outer: Metres(OuterMillimetres.SI(s.Outer)), Inner: Metres(InnerMillimetres.SI(s.Inner)), Length: RodLength,
		Stiffness: Pascals(StiffGigapascals.SI(s.Stiffness)),
	}
}

func (s HeatSet) Passing() Passing {
	return Passing{
		Conductivity: WattsPerMetreKelvin(ConductingTenths.SI(s.Conductivity)), Thickness: Metres(WallMillimetres.SI(s.Thickness)), Convection: WattsPerSquareKelvin(ConvectingWatts.SI(s.Convection)),
		Emissivity: EmittingHundreds.SI(s.Emissivity), Warm: Kelvin(WarmCelsius.SI(s.Warm)) + CelsiusNought, Cool: Kelvin(CoolCelsius.SI(s.Cool)) + CelsiusNought,
	}
}

func (s BindingSet) Carrier() Carrier {
	return Carrier{Half: HalfwayUnits.SI(s.Half), Steepness: SteepTenths.SI(s.Steepness)}
}

func (s PumpSet) Pump() Pump { return Pump(s) }

func (s OsmosisSet) Solution() Solution {
	return Solution{Particles: s.Particles, Dissolved: MolesPerCubic(DissolvedMoles.SI(s.Dissolved)), Warm: Kelvin(SolutionCelsius.SI(s.Temperature)) + CelsiusNought}
}

func (s MembraneSet) Membrane() Membrane {
	return Membrane{
		Outside: MolesPerCubic(OutsideMoles.SI(s.Outside)), Inside: MolesPerCubic(InsideMoles.SI(s.Inside)), Charge: s.Charge, Warm: Kelvin(MembraneCelsius.SI(s.Temperature)) + CelsiusNought,
	}
}
