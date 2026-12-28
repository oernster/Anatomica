package laboratory

import (
	"math"
	"testing"
)

// FR-102: the pressure that stops water against what is dissolved.
func TestOsmosis(t *testing.T) {
	t.Parallel()
	for _, c := range read(t).Osmosis {
		of := Solution{Particles: c.Particles, Dissolved: MolesPerCubic(c.Dissolved), Warm: Kelvin(c.Warm)}
		close(t, c.Case, float64(of.Pressure()), c.Pressure, near)
	}
}

// FR-102: the potential at which an ion is at balance; sides alike have 0 itself, not one below it.
func TestMembrane(t *testing.T) {
	t.Parallel()
	const milli = 1e3
	for _, c := range read(t).Membrane {
		of := Membrane{Outside: MolesPerCubic(c.Outside), Inside: MolesPerCubic(c.Inside), Charge: c.Charge, Warm: Kelvin(c.Warm)}
		got, there := of.Potential()
		if close(t, c.Case, float64(got)*milli, c.MV, near); !there {
			t.Errorf("%s is refused", c.Case)
		}
	}
	for _, z := range []int{-1, 1} {
		if got, _ := (Membrane{Outside: 5, Inside: 5, Charge: z, Warm: CelsiusNought}).Potential(); got != 0 || math.Signbit(float64(got)) {
			t.Errorf("two sides alike with a charge of %d have %v", z, got)
		}
	}
}

// FR-102: nothing on one side has no potential, nor has an ion without a charge.
func TestTheMembraneRefuses(t *testing.T) {
	t.Parallel()
	for name, of := range map[string]Membrane{"nothing outside": {0, 10, 1, 300}, "nothing inside": {10, 0, 1, 300}, "no charge": {10, 5, 0, 300}} {
		if v, there := of.Potential(); there || v != 0 {
			t.Errorf("%s gives %v", name, v)
		}
	}
}

// NFR-ACCURATE-002: the two have the 11 cases that were worked out for them.
func TestTheCasesOfOsmosisAndMembrane(t *testing.T) {
	t.Parallel()
	c := read(t)
	if n := len(c.Osmosis) + len(c.Membrane); n != 11 {
		t.Errorf("%d cases", n)
	}
}

// FR-102: the settings of the first start are in the units of the formulas.
func TestTheSettingsOfOsmosisAndMembrane(t *testing.T) {
	t.Parallel()
	const room = 25 + CelsiusNought
	if got, want := FirstOsmosis.Solution(), (Solution{Particles: FirstOsmosis.Particles, Dissolved: 100, Warm: room}); got != want {
		t.Errorf("osmosis: %v, not %v", got, want)
	}
	if got, want := FirstMembrane.Membrane(), (Membrane{Outside: 100, Inside: 10, Charge: 1, Warm: room}); got != want {
		t.Errorf("a membrane: %v, not %v", got, want)
	}
}
