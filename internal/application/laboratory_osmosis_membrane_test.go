package application_test

import (
	"strings"
	"testing"

	. "anatomica/internal/application"
	"anatomica/internal/domain/laboratory"
)

// FR-102, NFR-DIGITS-001: what the two show at settings worked out by hand.
func TestOsmosisAndMembrane(t *testing.T) {
	t.Parallel()
	membrane := func(outside, inside, charge int) LaboratoryAt {
		return LaboratoryAt{View: MembraneBench, Membrane: laboratory.MembraneSet{Outside: outside, Inside: inside, Charge: charge, Temperature: 25}}
	}
	for name, c := range map[string]struct {
		at           LaboratoryAt
		rows, points string
	}{
		"the first solution": {LaboratoryAt{View: OsmosisBench}, "Osmotic pressure 247.9 kPa; Particles dissolved 100 mol/m³; With nothing dissolved 0 kPa", "247.9 kPa*"},
		"nothing dissolved":  {LaboratoryAt{View: OsmosisBench, Osmosis: laboratory.OsmosisSet{Dissolved: 0, Temperature: 25, Particles: 2}}, "Osmotic pressure 0 kPa; Particles dissolved 0 mol/m³; With nothing dissolved 0 kPa", "0 kPa*"},
		"the first membrane": {LaboratoryAt{View: MembraneBench}, "Inside against outside +59.159 mV; With the charge turned round −59.159 mV; Alike on both sides 0 mV", "+59.159 mV*"},
		"less outside":       {membrane(10, 100, 1), "Inside against outside −59.159 mV; With the charge turned round +59.159 mV; Alike on both sides 0 mV", "−59.159 mV*"},
		"two charges below":  {membrane(100, 10, -2), "Inside against outside −29.58 mV; With the charge turned round +29.58 mV; Alike on both sides 0 mV", "−29.58 mV*"},
		"sides alike":        {membrane(50, 50, -1), "Inside against outside 0 mV; With the charge turned round 0 mV; Alike on both sides 0 mV", "0 mV*"},
	} {
		of := showing(c.at)
		same(t, name, said(of), c.rows)
		same(t, name+", its point", points(of.Chart), c.points)
	}
}

// FR-102: each dot stands for so much at most, so that a little shows as one; without anything
// dissolved nothing draws water in.
func TestTheSolutionsDrawing(t *testing.T) {
	t.Parallel()
	of := func(dissolved, particles int) OsmosisDrawing {
		return showing(LaboratoryAt{View: OsmosisBench, Osmosis: laboratory.OsmosisSet{Dissolved: dissolved, Temperature: 25, Particles: particles}}).Drawing.(OsmosisDrawing)
	}
	const key = "up to 10 mol/m³ of particles"
	same(t, "the first", of(100, 1), OsmosisDrawing{Dots: 10, Draws: true, Pressure: "247.9 kPa", Key: key})
	same(t, "a little", of(5, 1).Dots, 1)
	same(t, "a little of three", of(5, 3).Dots, 2)
	same(t, "none", of(0, 3), OsmosisDrawing{Pressure: "0 kPa", Key: key})
}

// FR-102: the inside is charged as the potential says and the crowding pushes from where there is more;
// with the sides alike neither is there.
func TestTheMembranesDrawing(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		outside, inside, charge int
		is                      MembraneDrawing
	}{
		"more outside":     {100, 10, 1, MembraneDrawing{"Outside, 100", "Inside, 10", 20, 2, "+59.159 mV", "", 1, 1}},
		"more inside":      {1, 200, 1, MembraneDrawing{"Outside, 1", "Inside, 200", 1, 40, "−136.13 mV", "", -1, -1}},
		"charged the less": {100, 10, -1, MembraneDrawing{"Outside, 100", "Inside, 10", 20, 2, "−59.159 mV", "", -1, 1}},
		"alike":            {10, 10, 2, MembraneDrawing{"Outside, 10", "Inside, 10", 2, 2, "0 mV", "", 0, 0}},
	} {
		c.is.Key = "up to 5 mol/m³ of X, a made-up ion"
		same(t, name, showing(LaboratoryAt{View: MembraneBench, Membrane: laboratory.MembraneSet{Outside: c.outside, Inside: c.inside, Charge: c.charge, Temperature: 25}}).Drawing.(MembraneDrawing), c.is)
	}
}

// FR-102: each number of particles and each charge has a line with its name, the reader's own the
// one that is drawn apart.
func TestTheLinesOfTheTwo(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		at          LaboratoryAt
		names, mine string
		nought      bool
	}{
		"osmosis":  {LaboratoryAt{View: OsmosisBench, Osmosis: laboratory.OsmosisSet{Dissolved: 10, Temperature: 0, Particles: 2}}, "1, 2, 3 particles", "2", false},
		"membrane": {LaboratoryAt{View: MembraneBench}, "+2, +1, −1, −2", "+1", true},
	} {
		of := showing(c.at)
		var names, mine []string
		for _, l := range of.Plot.Lines {
			if names = append(names, l.Says); l.Of == OfTheChosen {
				mine = append(mine, l.Says)
			}
		}
		same(t, name, strings.Join(names, ", "), c.names)
		same(t, name+", the reader's own", strings.Join(mine, ", "), c.mine)
		same(t, name+", a line at nought", of.Plot.Nought, c.nought)
	}
}

// FR-102: each line of the membrane has its name where the lines stand furthest apart: at the far end
// while the inside has little and at the near end while it has much.
func TestTheMembranesLinesAreNamedApart(t *testing.T) {
	t.Parallel()
	for inside, at := range map[int]float64{10: 176, 200: 12} {
		for _, l := range showing(LaboratoryAt{View: MembraneBench, Membrane: laboratory.MembraneSet{Outside: 50, Inside: inside, Charge: 1, Temperature: 25}}).Plot.Lines {
			same(t, l.Says, l.At[0], at)
		}
	}
}

// FR-087, FR-102: a charge says its sign and goes past nought both ways; a concentration goes from its
// least to the first whole tap.
func TestTheChargeHasNoNought(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeExperiment(MembraneBench)
	value := func(k Knob) string {
		of := d.TheExperiment().Settings
		return of[k-of[0].Knob].Value
	}
	same(t, "at first", value(ChargeKnob), "+1")
	same(t, "its limits", d.TheExperiment().Settings[2].Under, "−2 to +2")
	d.Change(ChargeKnob, -1)
	same(t, "one less", value(ChargeKnob), "−1")
	d.Change(ChargeKnob, 1)
	same(t, "one more", value(ChargeKnob), "+1")
	d.Change(InsideKnob, -1)
	d.Change(InsideKnob, -1)
	same(t, "never none", value(InsideKnob), "1 mol/m³")
	d.Change(InsideKnob, 1)
	same(t, "back among the whole taps", value(InsideKnob), "5 mol/m³")
}
