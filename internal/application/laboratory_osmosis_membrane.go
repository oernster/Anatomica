package application

import (
	"fmt"
	"math"

	"remarkablepro-common/application/atlas"

	"anatomica/internal/domain/laboratory"
)

// How much one dot of a drawing stands for at most, in moles a cubic metre.
const (
	osmosisDot  = 10
	membraneDot = 5
)

// dotsOf is how many dots stand for so much.
func dotsOf(c laboratory.MolesPerCubic, each float64) int { return int(math.Ceil(float64(c) / each)) }

// signed is a figure with its sign before it, nought without one.
func signed(v float64) string {
	if v > 0 {
		return "+" + atlas.Result(v)
	}
	return atlas.Result(v)
}

// OsmosisDrawing is water beside a solution: so many Dots of the particles, Key what one stands for
// and Pressure that of the lid. Draws says that there is something for water to go to.
type OsmosisDrawing struct {
	Dots          int
	Draws         bool
	Pressure, Key string
}

// osmosis is the pressure that stops water from passing a sheet, against what is dissolved (FR-102).
func osmosis(set laboratory.OsmosisSet) (page ExperimentPage) {
	const across, up, most, beside, points = 4, 4, 2000, 152, 1
	of := set.Solution()
	inKilo := func(s laboratory.Solution) float64 { return float64(s.Pressure()) / perMilli }
	says := atlas.Result(inKilo(of)) + " kPa"
	page.Drawing = OsmosisDrawing{Dots: dotsOf(of.Crowd(), osmosisDot), Draws: of.Crowd() > 0, Pressure: says, Key: fmt.Sprintf("up to %d mol/m³ of particles", osmosisDot)}
	page.Rows = []atlas.Row{
		atlas.Plain("Osmotic pressure", says), atlas.Plain("Particles dissolved", atlas.Result(float64(of.Crowd()))+" mol/m³"), atlas.Plain("With nothing dissolved", "0 kPa"),
	}

	last := float64(laboratory.DissolvedMoles.Most)
	page.Chart = atlas.Chart{
		Title: "Pressure in kPa, against mol/m³", Across: atlas.ScaleOf(0, last, across, ""), Up: atlas.ScaleOf(0, most, up, ""),
		Points: []atlas.ChartPoint{{At: [2]float64{float64(of.Dissolved), inKilo(of)}, Says: says, Own: true}},
	}
	for i, name := range [...]string{"1", "2", "3 particles"} {
		at := of
		at.Particles = laboratory.ParticlesEach.Least + i
		rises := func(c float64) float64 {
			at.Dissolved = laboratory.MolesPerCubic(c)
			return inKilo(at)
		}
		line := ChartLine{Of: OfAnother, Says: name, At: [2]float64{beside, rises(beside)}, Pieces: []LinePiece{{Of: traced(0, last, points, rises)}}}
		if at.Particles == of.Particles {
			line.Of = OfTheChosen
		}
		page.Plot.Lines = append(page.Plot.Lines, line)
	}
	return page
}

// MembraneDrawing is a membrane with one kind of ion on both sides, in so many dots of which Key says
// what one stands for. Shows is what a meter between them does. Charged is the sign of the inside and
// Crowds the way in which the crowding pushes the ion, 1 for inwards; both are 0 where the sides are
// alike.
type MembraneDrawing struct {
	Outside, Inside         string
	OutsideDots, InsideDots int
	Shows, Key              string
	Charged, Crowds         int
}

// signOf is 1, 0 or -1, as v is over nought, nought or under it.
func signOf(v float64) int {
	switch {
	case v > 0:
		return 1
	case v < 0:
		return -1
	}
	return 0
}

// membrane is the potential at which one kind of ion is at balance, against how much of it is outside
// (FR-102).
func membrane(set laboratory.MembraneSet) (page ExperimentPage) {
	const across, most, up, early, late, unit = 4, 150, 6, 12, 176, " mV"
	inMilli := func(m laboratory.Membrane) float64 {
		v, _ := m.Potential() // no setting is refused: the dials start at 1 and pass over no charge
		return float64(v) * perMilli
	}
	of := set.Membrane()
	e, turned := inMilli(of), of
	turned.Charge = -of.Charge
	page.Drawing = MembraneDrawing{
		Outside: "Outside, " + OutsideKnob.plain(set.Outside), Inside: "Inside, " + InsideKnob.plain(set.Inside),
		OutsideDots: dotsOf(of.Outside, membraneDot), InsideDots: dotsOf(of.Inside, membraneDot),
		Shows: signed(e) + unit, Key: fmt.Sprintf("up to %d mol/m³ of X, a made-up ion", membraneDot),
		Charged: signOf(e), Crowds: signOf(float64(of.Outside - of.Inside)),
	}
	page.Rows = []atlas.Row{
		atlas.Plain("Inside against outside", signed(e)+unit), atlas.Plain("With the charge turned round", signed(inMilli(turned))+unit), atlas.Plain("Alike on both sides", "0"+unit),
	}

	least, last := float64(laboratory.OutsideMoles.Least), float64(laboratory.OutsideMoles.Most)
	page.Chart = atlas.Chart{
		Title: "E in mV, against outside, by charge", Across: atlas.ScaleOf(0, last, across, ""), Up: atlas.ScaleOf(-most, most, up, ""),
		Points: []atlas.ChartPoint{{At: [2]float64{float64(of.Outside), e}, Says: signed(e) + unit, Own: true}},
	}
	page.Plot.Nought = true
	beside := float64(late) // each line has its name where the lines stand furthest apart
	if math.Abs(math.Log(early/float64(of.Inside))) > math.Abs(math.Log(late/float64(of.Inside))) {
		beside = early
	}
	for z := laboratory.IonCharge.Most; z >= laboratory.IonCharge.Least; z-- {
		if z == 0 {
			continue
		}
		at := of
		at.Charge = z
		bends := func(c float64) float64 {
			at.Outside = laboratory.MolesPerCubic(c)
			return inMilli(at)
		}
		line := ChartLine{Of: OfAnotherCharge, Says: signed(float64(z)), At: [2]float64{beside, bends(beside)}, Pieces: []LinePiece{{Of: traced(least, last, int(last-least), bends)}}}
		if z == of.Charge {
			line.Of = OfTheChosen
		}
		page.Plot.Lines = append(page.Plot.Lines, line)
	}
	return page
}
