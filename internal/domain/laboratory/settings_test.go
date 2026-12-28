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
		"osmosis":   {FirstOsmosis, OsmosisSet{}, OsmosisSet{100, 25, 4}},
		"membrane":  {FirstMembrane, MembraneSet{}, MembraneSet{100, 10, 0, 25}},
	} {
		if !c[0].Holds() || c[1].Holds() || c[2].Holds() {
			t.Errorf("%s: that the first, the empty and the far set hold is %v %v %v", name, c[0].Holds(), c[1].Holds(), c[2].Holds())
		}
	}
	if got := ArmDegrees.To(500); got != ArmDegrees.Most {
		t.Errorf("past the most the dial stands at %d", got)
	}
}

// FR-087: from its first setting each dial reaches both of its limits by taps and comes back to it. Every
// setting on the way is one that whole taps from nought reach.
func TestEveryDialReachesItsLimits(t *testing.T) {
	t.Parallel()
	for i, d := range []Dial{
		TubeHundredths, TubeMillimetres, ViscosityTenths, PressurePascals, ArmCentimetres, ForceNewtons, ArmDegrees, OtherCentimetres, OtherDegrees, FocalMillimetres,
		ObjectMillimetres, SpreadTenths, OneTenths, TwoTenths, SheetMicrometres, WeakeningHundreds, BlockTenths, EchoMicroseconds, SoundMetres,
		PullNewtons, StiffGigapascals, OuterMillimetres, InnerMillimetres, WarmCelsius, CoolCelsius, ConductingTenths, WallMillimetres, ConvectingWatts, EmittingHundreds, PressureUnits,
		HalfwayUnits, SteepTenths, FullestUnits, EmptiestUnits, LowUnits, HighUnits, CyclesEachMinute,
		DissolvedMoles, SolutionCelsius, ParticlesEach, OutsideMoles, InsideMoles, IonCharge, MembraneCelsius,
	} {
		for way, limit := range map[int]int{-1: d.Least, 1: d.Most} {
			v, passed := d.First, false
			for v != limit {
				next := d.Next(v, way)
				if next == v || next%d.Tap != 0 && next != limit {
					t.Fatalf("dial %d stands still or falls between two taps at %d: %v", i, v, d)
				}
				v = next
			}
			if d.Next(v, way) != limit {
				t.Errorf("dial %d goes past %d", i, limit)
			}
			for v != d.Least+d.Most-limit {
				passed = passed || v == d.First
				v = d.Next(v, -way)
			}
			if !passed && v != d.First {
				t.Errorf("dial %d does not come back to %d", i, d.First)
			}
		}
	}
}
