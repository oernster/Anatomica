package application

import (
	"math"

	"remarkablepro-common/application/atlas"

	"anatomica/internal/domain/laboratory"
)

// RodDrawing is a rod at rest and under its pull, then two of one outer radius cut across: the
// reader's beside a hollow one; beside a whole one where that is hollow itself.
type RodDrawing struct {
	Length, Pull, Grows string
	Pulled              bool
	Cuts                [2]RodCut
}

// RodCut is one of them: Hole is how wide its inside is as a share of the outside.
type RodCut struct {
	Says, Grows, Inner string
	Hole               float64
}

// rod is a rod with what it grows by against its inner radius (FR-100).
func rod(set laboratory.RodSet) (page ExperimentPage) {
	const marks, up, points, inMega, inSquareMilli, half = 4, 4, 180, 1e-6, 1e6, 2
	of := set.Rod()
	grown := func(inner float64) float64 {
		one := of
		one.Inner = laboratory.Metres(inner / perMilli)
		return float64(one.Growth()) * perMicro
	}
	cut := func(inner int) RodCut {
		c := RodCut{Says: "hollow", Grows: atlas.Result(grown(float64(inner))) + " µm", Inner: "r₁ = " + InnerKnob.with(inner), Hole: float64(inner) / float64(set.Outer)}
		if inner == 0 {
			c.Says = "whole"
		}
		return c
	}
	own, other := float64(set.Inner), 0
	if set.Inner == 0 {
		other = set.Outer / half
	}
	grows := atlas.Result(grown(own)) + " µm"
	page.Drawing = RodDrawing{Length: rodLength, Pull: PullKnob.with(set.Pull), Grows: grows, Pulled: set.Pull > 0, Cuts: [2]RodCut{cut(set.Inner), cut(other)}}
	page.Rows = []atlas.Row{
		atlas.Plain("Area cut across", inUnit(float64(of.Area()), inSquareMilli, " mm²")), atlas.Plain("Stress", inUnit(float64(of.Stress()), inMega, " MPa")),
		atlas.Plain("Strain", atlas.Result(of.Strain())), atlas.Plain("It grows longer by", grows),
	}

	last := set.Hollow().Most
	c := atlas.Chart{Title: "Growth in µm, against inner radius in mm", Across: atlas.Scale{To: float64(last)}, Up: atlas.ScaleOf(0, atlas.Reaching(grown(float64(last)), up), up, "")}
	for at, by := 0, (last+marks-1)/marks; at <= last; at += by {
		c.Across.Marks = append(c.Across.Marks, atlas.Mark{At: float64(at), Label: InnerKnob.plain(at)})
	}
	c.Curve = traced(0, float64(last), points, grown)
	for i, r := range []float64{own, float64(other)} {
		c.Points = append(c.Points, atlas.ChartPoint{At: [2]float64{r, grown(r)}, Says: atlas.Result(grown(r)), Own: i == 0})
	}
	page.Chart = c
	return page
}

// heatWays are the three ways heat goes and what each line of the chart is called.
var heatWays = [...]struct{ name, line string }{OfAWall: {"Through a wall", "wall"}, OfAir: {"Carried off by air", "air"}, OfRays: {"Radiated", "rays"}}

// HeatDrawing is the three ways side by side, by their LineOf. Nothing passes between two sides
// alike.
type HeatDrawing struct {
	Warm, Cool, Thickness string
	Passes                bool
	Ways                  [len(heatWays)]HeatWay
}

// HeatWay is one of them with how much it passes on.
type HeatWay struct{ Name, Watts string }

// heat is what goes from a warm side to a cool one, against how warm that is (FR-100).
func heat(set laboratory.HeatSet) (page ExperimentPage) {
	const step, up, points, told = 20, 4, 80, .92 // told is how far along its line each name stands
	watts := func(warm float64) [len(heatWays)]float64 {
		of := set.Passing()
		of.Warm = laboratory.Kelvin(warm) + laboratory.CelsiusNought
		return [...]float64{OfAWall: float64(of.Conducted()), OfAir: float64(of.Carried()), OfRays: float64(of.Radiated())}
	}
	own, cool, most := float64(set.Warm), float64(set.Cool), laboratory.WarmCelsius.Most
	drawing := HeatDrawing{Warm: degrees(set.Warm), Cool: degrees(set.Cool), Thickness: WallKnob.with(set.Thickness), Passes: set.Warm > set.Cool}
	from := min(set.Cool/step*step, most-step)
	hot := watts(float64(most))
	page.Chart = atlas.Chart{
		Title:  "Heat in W, against the warm side in °C",
		Across: atlas.ScaleOf(float64(from), float64(most), (most-from)/step, "°"), Up: atlas.ScaleOf(0, atlas.Reaching(max(hot[OfAWall], hot[OfAir], hot[OfRays]), up), up, ""),
	}
	for i, way := range heatWays {
		up := func(warm float64) float64 { return watts(warm)[i] }
		passes := atlas.Result(up(own)) + " W"
		drawing.Ways[i] = HeatWay{Name: way.name, Watts: passes}
		page.Rows = append(page.Rows, atlas.Row{Label: way.name, Note: "each square metre", Value: passes, Short: passes})
		at := cool + told*(float64(most)-cool)
		page.Plot.Lines = append(page.Plot.Lines, ChartLine{
			Of: LineOf(i), Says: way.line, At: [2]float64{at, up(at)}, Pieces: []LinePiece{{Of: traced(cool, float64(most), points, up)}}, Own: &[2]float64{own, up(own)},
		})
	}
	page.Drawing = drawing
	return page
}

// degrees is a temperature where there is no room for its scale.
func degrees(celsius int) string { return WarmKnob.plain(celsius) + "°" }

// round is a share of a hundred things, as many as are nearest to it.
func round(share float64) int { return int(math.Round(share * inPercent)) }
