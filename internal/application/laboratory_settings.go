package application

import (
	"strconv"
	"strings"

	"remarkablepro-common/application/atlas"

	"anatomica/internal/domain/laboratory"
)

// Knob is one of the settings that arrows change.
type Knob int

// The knobs, those of an experiment after each other in the order they stand on its page.
const (
	RadiusKnob Knob = iota
	LengthKnob
	ViscosityKnob
	PressureKnob

	ArmKnob
	ForceKnob
	AngleKnob
	OtherKnob
	OtherAngleKnob

	FocalKnob
	ObjectKnob

	SpreadKnob
	SheetKnob
	OneKnob
	TwoKnob

	WeakeningKnob
	BlockKnob
	EchoKnob
	SoundKnob

	PullKnob
	StiffnessKnob
	OuterKnob
	InnerKnob

	WarmKnob
	CoolKnob
	ConductivityKnob
	WallKnob
	ConvectionKnob
	EmissivityKnob

	GasKnob
	HalfwayKnob
	SteepnessKnob

	FullestKnob
	EmptiestKnob
	LowKnob
	HighKnob
	CyclesKnob

	DissolvedKnob
	SolutionKnob
	ParticlesKnob

	OutsideKnob
	InsideKnob
	ChargeKnob
	MembraneKnob
	Knobs // how many there are
)

// knobs are what each is called, the unit it shows, its dial, how many of the dial's steps make one
// of that unit and how many places it is written to; bare for as many as it needs.
var knobs = [Knobs]struct {
	label, unit string
	dial        laboratory.Dial
	per         float64
	places      int
}{
	RadiusKnob:    {"Radius", " mm", laboratory.TubeHundredths, 100, 2},
	LengthKnob:    {"Length", " mm", laboratory.TubeMillimetres, 1, bare},
	ViscosityKnob: {"Viscosity", " mPa·s", laboratory.ViscosityTenths, 10, bare},
	PressureKnob:  {"Pressure", " Pa", laboratory.PressurePascals, 1, bare},

	ArmKnob:        {"Arm", " m", laboratory.ArmCentimetres, 100, 2},
	ForceKnob:      {"Force", " N", laboratory.ForceNewtons, 1, bare},
	AngleKnob:      {"Angle", "°", laboratory.ArmDegrees, 1, bare},
	OtherKnob:      {"Balancing arm", " m", laboratory.OtherCentimetres, 100, 2},
	OtherAngleKnob: {"Balancing angle", "°", laboratory.OtherDegrees, 1, bare},

	FocalKnob:  {"Focal length", " mm", laboratory.FocalMillimetres, 1, bare},
	ObjectKnob: {"Object distance", " mm", laboratory.ObjectMillimetres, 1, bare},

	SpreadKnob: {"Diffusion, m²/s", " × 10⁻⁹", laboratory.SpreadTenths, 10, bare},
	SheetKnob:  {"Thickness", " µm", laboratory.SheetMicrometres, 1, bare},
	OneKnob:    {"Side 1", " mol/m³", laboratory.OneTenths, 10, bare},
	TwoKnob:    {"Side 2", " mol/m³", laboratory.TwoTenths, 10, bare},

	WeakeningKnob: {"Weakening", " /cm", laboratory.WeakeningHundreds, 100, 2},
	BlockKnob:     {"Thickness", " cm", laboratory.BlockTenths, 10, bare},
	EchoKnob:      {"Time of the echo", " µs", laboratory.EchoMicroseconds, 1, bare},
	SoundKnob:     {"Speed of sound", " m/s", laboratory.SoundMetres, 1, bare},

	PullKnob:      {"Pull", " N", laboratory.PullNewtons, 1, bare},
	StiffnessKnob: {"Stiffness", " GPa", laboratory.StiffGigapascals, 1, bare},
	OuterKnob:     {"Outer radius", " mm", laboratory.OuterMillimetres, 1, bare},
	InnerKnob:     {"Inner radius", " mm", laboratory.InnerMillimetres, 1, bare},

	WarmKnob:         {"Warm side", " °C", laboratory.WarmCelsius, 1, bare},
	CoolKnob:         {"Cool side", " °C", laboratory.CoolCelsius, 1, bare},
	ConductivityKnob: {"Conductivity", " W/(m K)", laboratory.ConductingTenths, 10, bare},
	WallKnob:         {"Thickness", " mm", laboratory.WallMillimetres, 1, bare},
	ConvectionKnob:   {"Convection", " W/(m² K)", laboratory.ConvectingWatts, 1, bare},
	EmissivityKnob:   {"Emissivity", "", laboratory.EmittingHundreds, 100, 2},

	GasKnob:       {"Pressure", " units", laboratory.PressureUnits, 1, bare},
	HalfwayKnob:   {"Half-way pressure", " units", laboratory.HalfwayUnits, 1, bare},
	SteepnessKnob: {"Steepness", "", laboratory.SteepTenths, 10, 1},

	FullestKnob:  {"Fullest", " units", laboratory.FullestUnits, 1, bare},
	EmptiestKnob: {"Emptiest", " units", laboratory.EmptiestUnits, 1, bare},
	LowKnob:      {"Low pressure", " units", laboratory.LowUnits, 1, bare},
	HighKnob:     {"High pressure", " units", laboratory.HighUnits, 1, bare},
	CyclesKnob:   {"Cycles each minute", "", laboratory.CyclesEachMinute, 1, bare},

	DissolvedKnob: {"Dissolved", " mol/m³", laboratory.DissolvedMoles, 1, bare},
	SolutionKnob:  {"Temperature", " °C", laboratory.SolutionCelsius, 1, bare},
	ParticlesKnob: {"Particles from each unit", "", laboratory.ParticlesEach, 1, bare},

	OutsideKnob:  {"Outside", " mol/m³", laboratory.OutsideMoles, 1, bare},
	InsideKnob:   {"Inside", " mol/m³", laboratory.InsideMoles, 1, bare},
	ChargeKnob:   {"Charge of the ion", "", laboratory.IonCharge, 1, bare},
	MembraneKnob: {"Temperature", " °C", laboratory.MembraneCelsius, 1, bare},
}

const bare = -1

// knob is where a setting is kept.
func (at *LaboratoryAt) knob(k Knob) *int {
	return [Knobs]*int{
		RadiusKnob: &at.Tube.Radius, LengthKnob: &at.Tube.Length, ViscosityKnob: &at.Tube.Viscosity, PressureKnob: &at.Tube.Pressure,
		ArmKnob: &at.Lever.Arm, ForceKnob: &at.Lever.Force, AngleKnob: &at.Lever.Angle, OtherKnob: &at.Lever.Other, OtherAngleKnob: &at.Lever.OtherAngle,
		FocalKnob: &at.Lens.Focal, ObjectKnob: &at.Lens.Object,
		SpreadKnob: &at.Diffusion.Spreads, SheetKnob: &at.Diffusion.Thickness, OneKnob: &at.Diffusion.One, TwoKnob: &at.Diffusion.Two,
		WeakeningKnob: &at.Scanner.Weakening, BlockKnob: &at.Scanner.Block, EchoKnob: &at.Scanner.Echo, SoundKnob: &at.Scanner.Sound,
		PullKnob: &at.Rod.Pull, StiffnessKnob: &at.Rod.Stiffness, OuterKnob: &at.Rod.Outer, InnerKnob: &at.Rod.Inner,
		WarmKnob: &at.Heat.Warm, CoolKnob: &at.Heat.Cool, ConductivityKnob: &at.Heat.Conductivity, WallKnob: &at.Heat.Thickness, ConvectionKnob: &at.Heat.Convection, EmissivityKnob: &at.Heat.Emissivity,
		GasKnob: &at.Binding.Pressure, HalfwayKnob: &at.Binding.Half, SteepnessKnob: &at.Binding.Steepness,
		FullestKnob: &at.Pump.Fullest, EmptiestKnob: &at.Pump.Emptiest, LowKnob: &at.Pump.Low, HighKnob: &at.Pump.High, CyclesKnob: &at.Pump.Cycles,
		DissolvedKnob: &at.Osmosis.Dissolved, SolutionKnob: &at.Osmosis.Temperature, ParticlesKnob: &at.Osmosis.Particles,
		OutsideKnob: &at.Membrane.Outside, InsideKnob: &at.Membrane.Inside, ChargeKnob: &at.Membrane.Charge, MembraneKnob: &at.Membrane.Temperature,
	}[k]
}

// dial is how far a setting goes. Some go as far as another of the experiment lets them.
func (at *LaboratoryAt) dial(k Knob) laboratory.Dial {
	switch k {
	case OuterKnob:
		return at.Rod.Wide()
	case InnerKnob:
		return at.Rod.Hollow()
	case WarmKnob:
		return at.Heat.Warmer()
	case CoolKnob:
		return at.Heat.Cooler()
	}
	return knobs[k].dial
}

// Change moves a setting by one tap, up or down; one at its limit stays there (FR-087). A charge goes
// past nought, for an ion has one.
func (d *Desk) Change(k Knob, way int) {
	v, dial := d.page.Laboratory.knob(k), d.page.Laboratory.dial(k)
	*v = dial.Next(*v, way)
	if k == ChargeKnob && *v == 0 {
		*v = dial.Next(*v, way)
	}
}

// ResetExperiment gives the experiment showing the settings of the first start (FR-086).
func (d *Desk) ResetExperiment() {
	at := &d.page.Laboratory
	*at = at.with(LaboratoryAt{View: at.View, Way: at.Way, Term: at.Term}.mended())
}

// Setting is a figure of an experiment that arrows change, with its limits under it. One at a
// limit says which (FR-087); the arrow that leads past it does not answer.
type Setting struct {
	atlas.Stepper
	Knob Knob
}

// settings are those of the experiment showing.
func (d *Desk) settings(of experiment) (out []Setting) {
	at := d.page.Laboratory
	for k := of.from; k <= of.to; k++ {
		v, dial := *at.knob(k), at.dial(k)
		s := Setting{Knob: k, Stepper: atlas.Stepper{Label: knobs[k].label, Value: k.with(v), Under: k.plain(dial.Least) + " to " + k.plain(dial.Most), Less: v > dial.Least, More: v < dial.Most}}
		switch {
		case !s.Less:
			s.Under = "the least: " + k.plain(v)
		case !s.More:
			s.Under = "the most: " + k.plain(v)
		}
		out = append(out, s)
	}
	return out
}

// plain is a setting of the knob in its unit, a charge with its sign; with has the unit after it.
func (k Knob) plain(v int) string {
	if k == ChargeKnob {
		return signed(float64(v))
	}
	const bits = 64
	return strconv.FormatFloat(float64(v)/knobs[k].per, 'f', knobs[k].places, bits)
}

func (k Knob) with(v int) string { return k.plain(v) + knobs[k].unit }

// changed are the settings of an experiment that are not those of the first start.
func (at LaboratoryAt) changed(of experiment) string {
	var out []string
	for k := of.from; k <= of.to; k++ {
		if v := *at.knob(k); v != knobs[k].dial.First {
			out = append(out, k.with(v))
		}
	}
	return strings.Join(out, ", ")
}
