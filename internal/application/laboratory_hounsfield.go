package application

import (
	"fmt"
	"math"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/figures"

	"anatomica/internal/domain/laboratory"
)

// HounsfieldPage is the chart of one mixture at several energies of the beam (FR-096). Its points
// say their energy with their number; Water and Air are the levels that never change.
type HounsfieldPage struct {
	Chart      atlas.Chart
	Water, Air Level
	Mixture    string
	Sections   []Section
}

// Level is a number that is the same at every energy.
type Level struct {
	At   float64
	Says string
}

// Section is some paragraphs under a heading; a formula stands by itself before them.
type Section struct {
	Title, Formula string
	Said           []string
}

// TheHounsfield is that page.
func (d *Desk) TheHounsfield() (page HounsfieldPage) {
	const (
		water, air         = 0, -1000
		from, to, first    = 30, 160, 40
		every, most, steps = 20, 3000, 4
	)
	c := atlas.Chart{Title: "Hounsfield number, against the beam in keV", Across: atlas.Scale{From: from, To: to}, Up: atlas.Scale{From: air, To: most}}
	for e := first; e <= to; e += every {
		c.Across.Marks = append(c.Across.Marks, atlas.Mark{At: float64(e), Label: fmt.Sprint(e)})
	}
	for i := range steps + 1 {
		v := air + (most-air)/steps*i
		c.Up.Marks = append(c.Up.Marks, atlas.Mark{At: float64(v), Label: whole(float64(v))})
	}
	for _, b := range d.Laboratory.Beams {
		p := [2]float64{float64(b.KeV), b.Hounsfield()}
		c.Curve = append(c.Curve, p)
		c.Points = append(c.Points, atlas.ChartPoint{At: p, Says: fmt.Sprintf("%s at %d keV", whole(p[1]), b.KeV), Own: true})
	}
	low, high := d.Laboratory.Beams[0], d.Laboratory.Beams[len(d.Laboratory.Beams)-1]
	return HounsfieldPage{
		Chart: c, Mixture: "a mixture like bone",
		Water: Level{water, "water: always " + whole(water)}, Air: Level{air, "air: always " + whole(air)},
		Sections: []Section{
			{Title: fmt.Sprintf("One mixture, %s energies", spelled(len(d.Laboratory.Beams))), Said: []string{fmt.Sprintf(
				"The same mixture has %s in a beam of %d keV and %s in one of %d keV. So the number belongs to the material and to the beam.", whole(low.Hounsfield()), low.KeV, whole(high.Hounsfield()), high.KeV)}},
			{Title: "How it is worked out", Formula: "HU = 1000 (μ − μ water) / (μ water − μ air)", Said: []string{
				"μ how strongly the material weakens the beam for each cm. The dashed line only joins the " + spelled(len(d.Laboratory.Beams)) + " points.",
				fmt.Sprintf("The mixture is the compact bone of a handbook of 1964. Its density, %g g/cm³, was chosen by us. It is nobody's bone and no tissue is given a number here.", laboratory.BoneDensity),
			}},
		},
	}
}

// whole is a number to the nearest whole one.
func whole(v float64) string { return figures.Decimal{Digits: int64(math.Round(v))}.String() }

// spelled is a small number in letters, a larger one in figures.
func spelled(n int) string {
	letters := []string{"no", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten"}
	if n < len(letters) {
		return letters[n]
	}
	return fmt.Sprint(n)
}
