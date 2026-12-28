package application

import (
	"fmt"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/figures"

	"anatomica/internal/domain/laboratory"
)

// BindingDrawing is a hundred places of a carrier: so many Taken first, then those of which nothing
// is Told, then the free ones. Keys are what each of them is, empty for those there are none of.
type BindingDrawing struct {
	Pressure                     string
	Taken, Untold                int
	TakenKey, UntoldKey, FreeKey string
}

// Places are how many the drawing has.
const Places = inPercent

// outOfRange is what is said for a share for which the formula is poor.
func outOfRange(share float64) string {
	if share > laboratory.MostTold {
		return fmt.Sprintf("above %d%%: no figure", round(laboratory.MostTold))
	}
	return fmt.Sprintf("below %d%%: no figure", round(laboratory.LeastTold))
}

// binding is how many places of a carrier are taken against the pressure (FR-100). No figure is
// given where the source finds the formula poor.
func binding(set laboratory.BindingSet) (page ExperimentPage) {
	const steps, points, even = 5, 40, 1
	least, most := round(laboratory.LeastTold), round(laboratory.MostTold)
	of, alone := set.Carrier(), laboratory.Carrier{Half: set.Carrier().Half, Steepness: even}
	p, last := float64(set.Pressure), float64(laboratory.PressureUnits.Most)
	share := of.Taken(p)
	told := func(share float64) string {
		if !laboratory.Told(share) {
			return outOfRange(share)
		}
		return atlas.Result(share*inPercent) + percent
	}

	drawing := BindingDrawing{Pressure: "at a pressure of " + GasKnob.with(set.Pressure)}
	const poor = "not told: the formula is poor here"
	switch {
	case laboratory.Told(share):
		drawing.Taken = round(share)
		drawing.TakenKey, drawing.FreeKey = fmt.Sprintf("%d taken", drawing.Taken), fmt.Sprintf("%d free", Places-drawing.Taken)
	case share > laboratory.MostTold:
		drawing.Taken, drawing.Untold = most, Places-most
		drawing.TakenKey, drawing.UntoldKey = fmt.Sprintf("at least %d taken", most), poor
	default:
		drawing.Untold = least
		drawing.UntoldKey, drawing.FreeKey = poor, fmt.Sprintf("at least %d free", Places-least)
	}
	page.Drawing = drawing
	low, high := of.Pressure(laboratory.LeastTold), of.Pressure(laboratory.MostTold)
	holds := fmt.Sprintf("%.1f to %.1f units", low, high)
	page.Rows = []atlas.Row{
		atlas.Plain("Places taken", told(share)), atlas.Plain("With a steepness of 1", told(alone.Taken(p))),
		{Label: "The formula holds", Note: fmt.Sprintf("%d to %d%%", least, most), Value: holds, Short: holds},
	}
	page.Near = fmt.Sprintf("Below %d%% and above %d%% its source finds the formula poor: the lines are broken there and no figure is given.", least, most)

	page.Chart = atlas.Chart{Title: "Places taken in %, against pressure", Across: atlas.ScaleOf(0, last, steps, ""), Up: atlas.Scale{To: inPercent}}
	for _, at := range []int{0, least, inPercent / 2, most, inPercent} {
		page.Chart.Up.Marks = append(page.Chart.Up.Marks, atlas.Mark{At: float64(at), Label: fmt.Sprint(at)})
	}
	line := func(name LineOf, c laboratory.Carrier, at float64) ChartLine {
		up := func(p float64) float64 { return c.Taken(p) * inPercent }
		out := ChartLine{Of: name, Says: "steepness " + atlas.Result(c.Steepness), At: [2]float64{at, up(at)}}
		from := 0.0
		for i, to := range []float64{c.Pressure(laboratory.LeastTold), c.Pressure(laboratory.MostTold), last} {
			if to = min(to, last); to > from {
				out.Pieces = append(out.Pieces, LinePiece{Of: traced(from, to, points, up), Broken: i != 1})
				from = to
			}
		}
		return out
	}
	const besideEven, beside = 62, 76 // the pressures by which the names stand
	page.Plot.Lines = []ChartLine{line(OfTheCarrier, of, beside)}
	if of != alone {
		page.Plot.Lines = append([]ChartLine{line(OfAnEvenOne, alone, besideEven)}, page.Plot.Lines...)
	}
	here := atlas.ChartPoint{At: [2]float64{p, share * inPercent}, Says: told(share), Own: true}
	if laboratory.Told(share) {
		page.Chart.Points = []atlas.ChartPoint{here}
	} else {
		here.Says = "no figure"
		page.Plot.Untold = here
	}
	return page
}

// PumpSteps are what a pump does in a cycle, in their order; the loop has their numbers.
var PumpSteps = [...]string{"fills", "squeezes, shut", "empties", "lets go, shut"}

// PumpDrawing is its chamber at its fullest and at its emptiest, as shares of the most it may hold.
type PumpDrawing struct{ Fullest, Emptiest float64 }

// pump is a pump with its loop of pressure against volume (FR-100). The loop starts where the pump is
// emptiest and fills.
func pump(set laboratory.PumpSet) (page ExperimentPage) {
	const across, up, mark, volume, digits = 6, 4, 20, "units of volume", 5
	of, most := set.Pump(), float64(laboratory.FullestUnits.Most)
	page.Drawing = PumpDrawing{Fullest: float64(of.Fullest) / most, Emptiest: float64(of.Emptiest) / most}
	counted := func(n int) string { return figures.Plain(float64(n), digits).String() }
	for _, r := range [...]struct {
		label, note string
		is          int
	}{{"Moved in a cycle", volume, of.Moved()}, {"Work of a cycle", "the area of the loop", of.Work()}, {"Moved in a minute", volume, of.EachMinute()}} {
		page.Rows = append(page.Rows, atlas.Row{Label: r.label, Note: r.note, Value: counted(r.is), Short: counted(r.is)})
	}
	left, right, low, high := float64(of.Emptiest), float64(of.Fullest), float64(of.Low), float64(of.High)
	page.Chart = atlas.Chart{
		Title:  "Pressure, against volume: one cycle",
		Across: atlas.ScaleOf(0, mark*across, across, ""), Up: atlas.ScaleOf(0, float64(laboratory.HighUnits.Most), up, ""), Curve: [][2]float64{{left, low}, {right, low}, {right, high}, {left, high}, {left, low}},
	}
	page.Plot.Loop = counted(of.Work())
	return page
}
