package laboratory

import "testing"

// FR-086, FR-087: a set of the first start holds; one with nothing in it or past a limit does not.
func TestSettings(t *testing.T) {
	t.Parallel()
	for name, c := range map[string][3]interface{ Holds() bool }{
		"tube":      {FirstTube, TubeSet{}, TubeSet{TubeHundredths.Most + 1, 100, 10, 100}},
		"lever":     {FirstLever, LeverSet{}, LeverSet{20, 10, 200, 5, 90}},
		"lens":      {FirstLens, LensSet{}, LensSet{100, 1001}},
		"diffusion": {FirstDiffusion, DiffusionSet{}, DiffusionSet{20, 10, -1, 100}},
		"scanner":   {FirstScanner, ScannerSet{}, ScannerSet{20, 100, 100, 1651}},
		"rod":       {FirstRod, RodSet{}, RodSet{1001, 20, 10, 0}},
		"heat":      {FirstHeat, HeatSet{}, HeatSet{40, 20, 5, 20, 10, 101}},
		"binding":   {FirstBinding, BindingSet{}, BindingSet{20, 20, 41}},
		"pump":      {FirstPump, PumpSet{}, PumpSet{100, 40, 5, 60, 61}},
	} {
		if !c[0].Holds() || c[1].Holds() || c[2].Holds() {
			t.Errorf("%s: that the first, the empty and the far set hold is %v %v %v", name, c[0].Holds(), c[1].Holds(), c[2].Holds())
		}
	}
	if got := ArmDegrees.To(500); got != ArmDegrees.Most {
		t.Errorf("past the most the dial stands at %d", got)
	}
}

// FR-087: from its first setting each dial reaches both of its limits by whole taps.
func TestEveryDialReachesItsLimits(t *testing.T) {
	t.Parallel()
	for i, d := range []Dial{
		TubeHundredths, TubeMillimetres, ViscosityTenths, PressurePascals, ArmCentimetres, ForceNewtons, ArmDegrees, OtherCentimetres, OtherDegrees, FocalMillimetres,
		ObjectMillimetres, SpreadTenths, OneTenths, TwoTenths, SheetMicrometres, WeakeningHundreds, BlockTenths, EchoMicroseconds, SoundMetres,
		PullNewtons, StiffGigapascals, OuterMillimetres, InnerMillimetres, WarmCelsius, CoolCelsius, ConductingTenths, WallMillimetres, ConvectingWatts, EmittingHundreds, PressureUnits,
		HalfwayUnits, SteepTenths, FullestUnits, EmptiestUnits, LowUnits, HighUnits, CyclesEachMinute,
	} {
		if !d.Has(d.First) || (d.First-d.Least)%d.Tap != 0 || (d.Most-d.First)%d.Tap != 0 {
			t.Errorf("dial %d misses a limit: %v", i, d)
		}
	}
}
