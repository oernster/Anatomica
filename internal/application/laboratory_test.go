package application_test

import (
	"math"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"

	. "anatomica/internal/application"
	"anatomica/internal/domain/laboratory"
	"anatomica/internal/domain/things"
)

// showing is the page of an experiment with some settings.
func showing(at LaboratoryAt) ExperimentPage {
	d := opened(Page{Subject: Laboratory, Laboratory: at})
	d.Return(0)
	return d.TheExperiment()
}

// said are the results of a page in a line.
func said(of ExperimentPage) string {
	var out []string
	for _, r := range of.Rows {
		out = append(out, r.Label+" "+r.Value)
	}
	return strings.Join(out, "; ")
}

// points are those of a chart in a line, the reader's own with a star.
func points(of atlas.Chart) string {
	var out []string
	for _, p := range of.Points {
		if p.Own {
			p.Says += "*"
		}
		out = append(out, p.Says)
	}
	return strings.Join(out, " ")
}

// FR-085, FR-097: the experiments stand in their order with the chart beside them, each with a question;
// each opens its page with its settings, results, formula, what is granted and what it does not tell.
func TestTheExperiments(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Laboratory)
	var names []string
	for i, c := range d.TheLaboratory().Cards {
		names = append(names, c.Name)
		same(t, c.Name+" asks something", strings.HasSuffix(c.Asks, "?"), true)
		d.SeeExperiment(c.View)
		same(t, "a page leads back to the list", d.Inner(), true)
		same(t, c.Name+" says its source", strings.Contains(d.Head().Credit, "ormula") || strings.Contains(d.Head().Credit, "doi 10."), true)
		if i == len(Benches) {
			break
		}
		same(t, "the page it opens", c.View, Benches[i])
		of := d.TheExperiment()
		same(t, c.Name+" is whole", len(of.Settings) > 0 && len(of.Rows) > 0 && len(of.Formulas) > 0 && of.Letters != "" && of.Granted != "" && len(of.Chart.Curve)+len(of.Plot.Lines) > 0, true)
		// FR-097.
		same(t, c.Name+" says that it is ideal and what it does not tell", (strings.HasPrefix(of.Ideal, "An ideal ") || strings.HasPrefix(of.Ideal, "Ideal ") || strings.HasPrefix(of.Ideal, "One made-up ")) && (strings.Contains(of.Ideal, "does not tell") || strings.Contains(of.Ideal, "tells no")), true)
	}
	same(t, "their names", strings.Join(names, ", "), "Tube, Lever, Lens, Sheet, Scanner, Rod, Heat, Binding, Pump, Osmosis, Membrane, One material, many numbers")
}

// FR-085: the arrows and the buttons go round them all, by their settings and not to the chart.
func TestTheExperimentsGoRound(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeExperiment(TubeBench)
	same(t, "before the first", d.TheExperiment().Before, MembraneBench)
	for range Benches {
		after := d.TheExperiment().After
		d.Move(1)
		same(t, "the one after", d.Page().Laboratory.View, after)
	}
	same(t, "all the way round", d.Page().Laboratory.View, TubeBench)
	d.SeeExperiment(HounsfieldChart)
	d.Move(1)
	same(t, "the chart has none beside it", d.Page().Laboratory.View, HounsfieldChart)
}

// FR-088 to FR-095, NFR-DIGITS-001: what each shows at the settings the requirements give.
func TestTheResults(t *testing.T) {
	t.Parallel()
	lever := func(angle int) LaboratoryAt {
		of := laboratory.FirstLever
		of.Angle = angle
		return LaboratoryAt{View: LeverBench, Lever: of}
	}
	for name, c := range map[string]struct {
		at           LaboratoryAt
		rows, points string
	}{
		"FR-088, the first tube":        {LaboratoryAt{View: TubeBench}, "Flow 0.012272 mL/s; Resistance 8.1487 × 10¹⁰ Pa·s/m³; Reynolds number 3.9063; With these settings the law holds", "0.012272* 0.19635"},
		"FR-089, near the edge":         {LaboratoryAt{View: TubeBench, Tube: laboratory.TubeSet{Radius: 100, Length: 100, Viscosity: 40, Pressure: 1000}}, "Flow 0.98175 mL/s; Resistance 1.0186 × 10⁹ Pa·s/m³; Reynolds number 156.25; With these settings near the edge of the law", "0.98175* 0.061359"},
		"FR-090, past it":               {LaboratoryAt{View: TubeBench, Tube: laboratory.TubeSet{Radius: 100, Length: 100, Viscosity: 10, Pressure: 1000}}, "Flow none shown; Resistance none shown; Reynolds number 2500; With these settings the law does not hold", "0.24544"},
		"FR-091, the first lever":       {LaboratoryAt{View: LeverBench}, "Torque 2 N·m; Force that balances it 40 N", "2* 1"},
		"FR-091, along the arm":         {lever(0), "Torque 0 N·m; Force that balances it 0 N", "0* 1"},
		"FR-091, back along it":         {lever(180), "Torque 0 N·m; Force that balances it 0 N", "0* 1"},
		"FR-091, by the usual point":    {lever(30), "Torque 1 N·m; Force that balances it 20 N", "1* 2"},
		"FR-092, the first lens":        {LaboratoryAt{View: LensBench}, "The image stands 150 mm; Its size 0.5; It stands upside down", "150*"},
		"FR-093, at the focal length":   {LaboratoryAt{View: LensBench, Lens: laboratory.LensSet{Focal: 100, Object: 100}}, "The image none; Its size none", ""},
		"FR-093, nearer":                {LaboratoryAt{View: LensBench, Lens: laboratory.LensSet{Focal: 100, Object: 60}}, "The image none; Its size none", ""},
		"FR-094, the first sheet":       {LaboratoryAt{View: SheetBench}, "Passes 2 × 10⁻⁵ mol/(m² s); Which way from side 1 to side 2; Steady after about 2.7 s", "2* 1"},
		"FR-094, sides alike":           {LaboratoryAt{View: SheetBench, Diffusion: laboratory.DiffusionSet{Spreads: 20, One: 30, Two: 30, Thickness: 100}}, "Passes 0 mol/(m² s); Which way neither: the sides are alike; Steady after about 2.7 s", "0* 0"},
		"FR-094, the other way, slowly": {LaboratoryAt{View: SheetBench, Diffusion: laboratory.DiffusionSet{Spreads: 1, One: 0, Two: 100, Thickness: 1000}}, "Passes 1 × 10⁻⁶ mol/(m² s); Which way from side 2 to side 1; Steady after about 89 minutes", "1* 2"},
		"FR-095, the first block":       {LaboratoryAt{View: ScannerBench}, "Goes straight through 13.534%; Half is left after 3.4657 cm; Depth of the echo 77 mm", "13.534* 50"},
	} {
		of := showing(c.at)
		same(t, name, said(of), c.rows)
		same(t, name+", its points", points(of.Chart), c.points)
	}
}

// FR-088, FR-090: a tube of twice the radius lets sixteen times as much through; where the law fails
// for it the drawing says so.
func TestTubesEndOn(t *testing.T) {
	t.Parallel()
	of := showing(LaboratoryAt{View: TubeBench}).Drawing.(TubeDrawing)
	same(t, "the reader's", of.Ends[0], TubeEnd{Radius: "0.50 mm", Flow: "0.012272", Under: "mL/s"})
	same(t, "twice as wide", of.Ends[1], TubeEnd{Radius: "1.00 mm", Flow: "0.19635", Under: "mL/s, ×16"})
	of = showing(LaboratoryAt{View: TubeBench, Tube: laboratory.TubeSet{Radius: 100, Length: 100, Viscosity: 40, Pressure: 1000}}).Drawing.(TubeDrawing)
	same(t, "it flows", of.Even, true)
	same(t, "twice as wide as the edge", of.Ends[1], TubeEnd{Radius: "2.00 mm", Flow: "no flow", Under: "the law fails"})
	broken := showing(LaboratoryAt{View: TubeBench, Tube: laboratory.TubeSet{Radius: 100, Length: 100, Viscosity: 10, Pressure: 1000}})
	same(t, "past the edge nothing is drawn flowing", broken.Drawing.(TubeDrawing).Even, false)
	same(t, "the chart ends there", broken.Chart.Edge.Words, "from here the law fails")
}

// FR-094: the chart is in the power of ten it needs and in none where nothing passes.
func TestTheSheetsChart(t *testing.T) {
	t.Parallel()
	same(t, "the first sheet", showing(LaboratoryAt{View: SheetBench}).Chart.Title, "10⁻⁵ mol/(m² s), against µm")
	same(t, "sides alike", showing(LaboratoryAt{View: SheetBench, Diffusion: laboratory.DiffusionSet{Spreads: 20, Thickness: 100}}).Chart.Title, "mol/(m² s), against µm")
}

// FR-093: without a real image the page says why, loudly.
func TestNoImage(t *testing.T) {
	t.Parallel()
	for object, says := range map[int]string{100: "side by side", 60: "no real image", 300: "With the object at the focal length"} {
		of := showing(LaboratoryAt{View: LensBench, Lens: laboratory.LensSet{Focal: 100, Object: object}})
		same(t, says, strings.Contains(of.Near, says), true)
		same(t, "it warns", of.Warns, object <= 100)
		same(t, "the drawing says why", of.Drawing.(LensDrawing).None != "", object <= 100)
	}
}

// FR-086: each knob moves its own setting by a tap, its value on the page with it; Reset gives this
// experiment its first settings and leaves the others as they are.
func TestKnobsAndReset(t *testing.T) {
	t.Parallel()
	d := opened()
	first := d.Page().Laboratory
	for _, v := range Benches {
		d.SeeExperiment(v)
		for i, s := range d.TheExperiment().Settings {
			way := 1
			if !s.More {
				way = -1
			}
			d.Change(s.Knob, way)
			after := d.TheExperiment().Settings[i]
			same(t, s.Label+" is changed", after.Value != s.Value, true)
		}
	}
	d.SeeExperiment(LeverBench)
	d.ResetExperiment()
	at := d.Page().Laboratory
	same(t, "the lever", at.Lever, laboratory.FirstLever)
	same(t, "the others stay", at.Tube != first.Tube && at.Lens != first.Lens && at.Diffusion != first.Diffusion && at.Scanner != first.Scanner, true)
	same(t, "the page", at.View, LeverBench)
}

// FR-087: a setting at its limit stays there, says which limit it is and answers no arrow past it.
func TestTheLimits(t *testing.T) {
	t.Parallel()
	const most = 1000 // taps, more than any dial has
	d := opened()
	for _, v := range Benches {
		d.SeeExperiment(v)
		for i, s := range d.TheExperiment().Settings {
			same(t, s.Label+" may go both ways or stands at a limit that it names", s.Less && s.More && strings.Contains(s.Under, " to ") || strings.HasPrefix(s.Under, "the least: ") || strings.HasPrefix(s.Under, "the most: "), true)
			for way, words := range map[int]string{-1: "the least: ", 1: "the most: "} {
				for range most {
					d.Change(s.Knob, way)
				}
				at := d.TheExperiment().Settings[i]
				same(t, s.Label+" says it", strings.HasPrefix(at.Under, words), true)
				same(t, s.Label+" stops", at.Less == (way > 0) && at.More == (way < 0), true)
			}
		}
	}
}

// edges are the settings of an experiment with every knob at its least, its first and its most.
func edges(v LaboratoryView, each func(ExperimentPage, string)) {
	d := opened()
	d.SeeExperiment(v)
	settings := d.TheExperiment().Settings
	all := 1
	for range settings {
		all *= 3
	}
	const far = 1000
	for n := range all {
		d.ResetExperiment()
		for _, s := range settings {
			for range far * (n % 3 % 2) {
				d.Change(s.Knob, -1)
			}
			for range far * (n % 3 / 2) {
				d.Change(s.Knob, 1)
			}
			n /= 3
		}
		each(d.TheExperiment(), v.Name()+" with "+d.Head().Title)
	}
}

// FR-086, NFR-DIGITS-001: at every mix of least, first and most settings the curve and the points
// lie on the scales, there is a point for a result and no result has more than five digits.
func TestEveryChartHoldsItsCurve(t *testing.T) {
	t.Parallel()
	const slack = 1e-9
	for _, v := range Benches {
		edges(v, func(of ExperimentPage, name string) {
			c := of.Chart
			on := func(p [2]float64) bool {
				for i, s := range []atlas.Scale{c.Across, c.Up} {
					if room := (s.To - s.From) * slack; math.IsNaN(p[i]) || p[i] < s.From-room || p[i] > s.To+room {
						return false
					}
				}
				return true
			}
			line := slices.Clone(c.Curve)
			for _, l := range of.Plot.Lines {
				line = append(line, l.At)
				for _, p := range l.Pieces {
					line = append(line, p.Of...)
				}
				if l.Own != nil {
					line = append(line, *l.Own)
				}
			}
			if of.Plot.Untold.Says != "" {
				line = append(line, of.Plot.Untold.At)
			}
			for _, p := range line {
				if !on(p) {
					t.Fatalf("%s: %v of the curve is off its scales to %v and %v", name, p, c.Across.To, c.Up.To)
				}
			}
			for _, p := range c.Points {
				if !on(p.At) {
					t.Fatalf("%s: the point %s at %v is off its scales to %v and %v", name, p.Says, p.At, c.Across.To, c.Up.To)
				}
			}
			for _, r := range of.Rows {
				digits := 0
				value, _, _ := strings.Cut(strings.Split(r.Value, " ")[0], "%")
				for _, l := range strings.TrimLeft(strings.ReplaceAll(value, ".", ""), "0") {
					if l >= '0' && l <= '9' {
						digits++
					}
				}
				if digits > 5 {
					t.Fatalf("%s: %s is %s", name, r.Label, r.Value)
				}
			}
		})
	}
}

// FR-096: the same mixture at six energies, each number with its energy; the density is said to be
// ours and no tissue has a number.
func TestTheHounsfieldChart(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeHounsfield()
	of := d.TheHounsfield()
	var numbers []string
	for _, p := range of.Chart.Points {
		numbers = append(numbers, p.Says)
	}
	same(t, "the numbers", strings.Join(numbers, ", "), "2,646 at 40 keV, 1,923 at 50 keV, 1,529 at 60 keV, 1,159 at 80 keV, 1,001 at 100 keV, 876 at 150 keV")
	same(t, "water and air", of.Water.Says+", "+of.Air.Says, "water: always 0, air: always −1,000")
	var all []string
	for _, s := range of.Sections {
		all = append(all, s.Title, s.Formula, strings.Join(s.Said, " "))
	}
	for _, words := range []string{"One mixture, six energies", "2,646 in a beam of 40 keV and 876 in one of 150 keV", "Its density, 1.9 g/cm³, was chosen by us", "no tissue is given a number here", "only joins the six points"} {
		same(t, words, strings.Contains(strings.Join(all, " "), words), true)
	}
	d.SeeCT()
	same(t, "the way it is of", d.Head().Title, "CT")
}

// FR-096: the page counts as many energies as there are, however many.
func TestManyEnergies(t *testing.T) {
	t.Parallel()
	d := opened()
	own := *d.Laboratory
	for len(own.Beams) < 12 {
		own.Beams = append(own.Beams, own.Beams[0])
	}
	d.Laboratory = &own
	same(t, "twelve", d.TheHounsfield().Sections[0].Title, "One mixture, 12 energies")
}

// FR-006, FR-009: a kept page names the settings that were changed and gives them back; those of the
// other experiments are not touched.
func TestAKeptExperimentIsNamed(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeExperiment(SheetBench)
	d.Keep()
	d.Change(SheetKnob, 1)
	d.Change(OneKnob, 1)
	d.Keep()
	rows, _ := d.Bookmarks()
	same(t, "as it starts", rows[1].Name, "Sheet, as it starts")
	same(t, "changed", rows[0].Name, "Sheet: 110 µm, 1.5 mol/m³")
	d.ResetExperiment()
	d.SeeExperiment(TubeBench)
	d.Change(RadiusKnob, 1)
	tube := d.Page().Laboratory.Tube
	d.Return(0)
	same(t, "its settings are back", d.Page().Laboratory.Diffusion, laboratory.DiffusionSet{Spreads: 20, One: 15, Two: 0, Thickness: 110})
	same(t, "the tube stays", d.Page().Laboratory.Tube, tube)
	d.Show(Laboratory)
	same(t, "the subject opens on its list", d.Page().Laboratory.View, AllExperiments)
}

// FR-006, FR-009: whatever was kept shows a page that is there with settings within their limits.
func TestWhatIsKeptIsMended(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		at   LaboratoryAt
		view LaboratoryView
	}{
		"a page there is not": {LaboratoryAt{View: 99}, AllExperiments}, "one before the first": {LaboratoryAt{View: -1}, AllExperiments},
		"a way there is not": {LaboratoryAt{View: OneWay, Way: "none"}, AllExperiments}, "a term there is not": {LaboratoryAt{View: OneTerm, Term: "none"}, AllExperiments},
		"a way": {LaboratoryAt{View: OneWay, Way: "mri"}, OneWay}, "a term": {LaboratoryAt{View: OneTerm, Term: "proximal-and-distal"}, OneTerm},
		"a lens past its limits": {LaboratoryAt{View: LensBench, Lens: laboratory.LensSet{Focal: 1, Object: 9999}}, LensBench},
	} {
		d := opened(Page{Subject: Laboratory, Laboratory: c.at})
		d.Return(0)
		at := d.Page().Laboratory
		same(t, name, at.View, c.view)
		same(t, name+": the settings hold", at.Tube.Holds() && at.Lever.Holds() && at.Lens.Holds() && at.Diffusion.Holds() && at.Scanner.Holds() && at.Rod.Holds() && at.Heat.Holds() && at.Binding.Holds() && at.Pump.Holds() && at.Osmosis.Holds() && at.Membrane.Holds(), true)
	}
}

// FR-086: every experiment that can be found is one of the pages, by the name the data have.
func TestEveryExperimentIsFound(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, id := range laboratory.Experiments {
		d.See(things.Ref{Kind: things.Experiment, ID: id})
		same(t, id, d.Head().Title, d.Laboratory.One(id).Title)
		same(t, id+" is worked out", d.Head().Kind, "Worked out")
	}
}
