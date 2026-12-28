package application_test

import (
	"strings"
	"testing"

	. "anatomica/internal/application"
	"anatomica/internal/domain/laboratory"
)

// FR-100, NFR-DIGITS-001: what the four later experiments show at settings worked out by hand.
func TestTheLaterResults(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		at           LaboratoryAt
		rows, points string
	}{
		"the first rod":        {LaboratoryAt{View: RodBench}, "Area cut across 314.16 mm²; Stress 0.63662 MPa; Strain 3.1831 × 10⁻⁵; It grows longer by 3.1831 µm", "3.1831* 4.2441"},
		"a rod at rest":        {LaboratoryAt{View: RodBench, Rod: laboratory.RodSet{Pull: 0, Stiffness: 20, Outer: 10, Inner: 0}}, "Area cut across 314.16 mm²; Stress 0 MPa; Strain 0; It grows longer by 0 µm", "0* 0"},
		"a hollow rod":         {LaboratoryAt{View: RodBench, Rod: laboratory.RodSet{Pull: 200, Stiffness: 20, Outer: 10, Inner: 5}}, "Area cut across 235.62 mm²; Stress 0.84883 MPa; Strain 4.2441 × 10⁻⁵; It grows longer by 4.2441 µm", "4.2441* 3.1831"},
		"the first heat":       {LaboratoryAt{View: HeatBench}, "Through a wall 500 W; Carried off by air 200 W; Radiated 113.86 W", ""},
		"two sides alike":      {LaboratoryAt{View: HeatBench, Heat: laboratory.HeatSet{Warm: 100, Cool: 100, Conductivity: 5, Thickness: 20, Convection: 10, Emissivity: 90}}, "Through a wall 0 W; Carried off by air 0 W; Radiated 0 W", ""},
		"the first binding":    {LaboratoryAt{View: BindingBench}, "Places taken 50%; With a steepness of 1 50%; The formula holds 12.6 to 31.7 units", "50%*"},
		"too full for it":      {LaboratoryAt{View: BindingBench, Binding: laboratory.BindingSet{Pressure: 40, Half: 20, Steepness: 30}}, "Places taken above 80%: no figure; With a steepness of 1 66.667%; The formula holds 12.6 to 31.7 units", ""},
		"too empty for either": {LaboratoryAt{View: BindingBench, Binding: laboratory.BindingSet{Pressure: 1, Half: 20, Steepness: 30}}, "Places taken below 20%: no figure; With a steepness of 1 below 20%: no figure; The formula holds 12.6 to 31.7 units", ""},
		"the first pump":       {LaboratoryAt{View: PumpBench}, "Moved in a cycle 60; Work of a cycle 3,300; Moved in a minute 600", ""},
	} {
		of := showing(c.at)
		same(t, name, said(of), c.rows)
		same(t, name+", its points", points(of.Chart), c.points)
	}
}

// FR-100: a whole rod is drawn beside a hollow one and a hollow one beside a whole one; without a pull
// nothing pulls.
func TestTheRodsDrawing(t *testing.T) {
	t.Parallel()
	first := showing(LaboratoryAt{View: RodBench}).Drawing.(RodDrawing)
	same(t, "the first", first, RodDrawing{Length: "100 mm", Pull: "200 N", Grows: "3.1831 µm", Pulled: true, Cuts: [2]RodCut{
		{Says: "whole", Grows: "3.1831 µm", Inner: "r₁ = 0 mm"}, {Says: "hollow", Grows: "4.2441 µm", Inner: "r₁ = 5 mm", Hole: .5},
	}})
	hollow := showing(LaboratoryAt{View: RodBench, Rod: laboratory.RodSet{Pull: 0, Stiffness: 20, Outer: 20, Inner: 15}}).Drawing.(RodDrawing)
	same(t, "a hollow one", hollow.Cuts[0].Says+" beside "+hollow.Cuts[1].Says, "hollow beside whole")
	same(t, "it is pulled", hollow.Pulled, false)
}

// FR-100: heat has a line and a way for each formula; the chart starts at a round figure at or under
// the cool side.
func TestTheHeatsPage(t *testing.T) {
	t.Parallel()
	first := showing(LaboratoryAt{View: HeatBench})
	drawing := first.Drawing.(HeatDrawing)
	same(t, "what it is of", drawing.Warm+" "+drawing.Cool+" "+drawing.Thickness, "40° 20° 20 mm")
	for i, l := range first.Plot.Lines {
		same(t, l.Says+" in its place", l.Of, LineOf(i))
		same(t, l.Says+" says it in its picture", drawing.Ways[i].Watts, first.Rows[i].Value)
		same(t, l.Says+" stands at the warm side", l.Own[0], 40)
	}
	for cool, from := range map[int]float64{0: 0, 19: 0, 45: 40, 100: 80} {
		of := showing(LaboratoryAt{View: HeatBench, Heat: laboratory.HeatSet{Warm: 100, Cool: cool, Conductivity: 5, Thickness: 20, Convection: 10, Emissivity: 90}})
		same(t, "where the chart starts", of.Chart.Across.From, from)
		same(t, "heat passes", of.Drawing.(HeatDrawing).Passes, cool < 100)
	}
}

// FR-100: a hundred places are drawn as what the formula tells; where it is poor nothing is said but
// that. The lines are broken there; a steepness of 1 has one line.
func TestTheBindingsPage(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		set    laboratory.BindingSet
		is     BindingDrawing
		untold string
	}{
		"told":      {laboratory.FirstBinding, BindingDrawing{Pressure: "at a pressure of 20 units", Taken: 50, TakenKey: "50 taken", FreeKey: "50 free"}, ""},
		"too full":  {laboratory.BindingSet{Pressure: 40, Half: 20, Steepness: 30}, BindingDrawing{"at a pressure of 40 units", 80, 20, "at least 80 taken", "not told: the formula is poor here", ""}, "no figure"},
		"too empty": {laboratory.BindingSet{Pressure: 5, Half: 20, Steepness: 30}, BindingDrawing{"at a pressure of 5 units", 0, 20, "", "not told: the formula is poor here", "at least 80 free"}, "no figure"},
	} {
		of := showing(LaboratoryAt{View: BindingBench, Binding: c.set})
		same(t, name, of.Drawing.(BindingDrawing), c.is)
		same(t, name+", its point", of.Plot.Untold.Says, c.untold)
		same(t, name+", what its page says", strings.HasPrefix(of.Near, "Below 20% and above 80%"), true)
		same(t, name+", its lines", len(of.Plot.Lines), 2)
		for _, l := range of.Plot.Lines {
			same(t, l.Says+" is broken at first and whole in the middle", l.Pieces[0].Broken && !l.Pieces[1].Broken, true)
		}
	}
	even := showing(LaboratoryAt{View: BindingBench, Binding: laboratory.BindingSet{Pressure: 60, Half: 60, Steepness: 10}})
	same(t, "one line", len(even.Plot.Lines), 1)
	same(t, "its name", even.Plot.Lines[0].Says, "steepness 1")
	same(t, "it ends before the formula fails again", len(even.Plot.Lines[0].Pieces), 2)
}

// FR-100: the loop has its work in it and goes round from the emptiest.
func TestThePumpsPage(t *testing.T) {
	t.Parallel()
	of := showing(LaboratoryAt{View: PumpBench})
	same(t, "its chamber", of.Drawing.(PumpDrawing), PumpDrawing{Fullest: 1, Emptiest: .4})
	same(t, "its work", of.Plot.Loop, "3,300")
	same(t, "it starts and ends", of.Chart.Curve[0], of.Chart.Curve[len(PumpSteps)])
	same(t, "it first fills", of.Chart.Curve[1], [2]float64{100, 5})
}

// FR-087, FR-100: a setting that another holds back says the limit there is now; each of two that hold
// each other back can reach its end once the other gives way.
func TestSettingsHeldBack(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeExperiment(RodBench)
	under := func(i int) string { return d.TheExperiment().Settings[i].Under }
	same(t, "a hollow as wide as the wall lets it", under(3), "the least: 0")
	d.Change(InnerKnob, 1)
	same(t, "now both ways", under(3), "0 to 9")
	d.SeeExperiment(HeatBench)
	same(t, "the warm side", under(0), "20 to 100")
	same(t, "the cool side", under(1), "0 to 40")
	const all = 100
	for range all {
		d.Change(CoolKnob, -1)
	}
	for range all {
		d.Change(WarmKnob, -1)
	}
	same(t, "both at the nought", d.Page().Laboratory.Heat.Warm+d.Page().Laboratory.Heat.Cool, 0)
}
