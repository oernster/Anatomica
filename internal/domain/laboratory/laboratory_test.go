package laboratory

import (
	_ "embed" // the cases
	"encoding/json"
	"math"
	"strconv"
	"testing"

	"remarkablepro-common/domain/figures"
)

// near is how close a sum has to come to its value, as a share of it (NFR-ACCURATE-002). The values
// were worked out in 60 digits, apart from the app.
const near = 1e-10

// number is one of the values, kept as its digits.
type number float64

func (n *number) UnmarshalText(b []byte) error {
	v, err := strconv.ParseFloat(string(b), 64)
	*n = number(v)
	return err
}

// cases are the values, as testdata has them.
type cases struct {
	Tube []struct {
		Case          string
		R, L, Mu, DP  number
		Q, Resistance number
		Reynolds, X   *number
		Law           Law
	}
	Grid  struct{ Holds, Near, Broken int }
	Lever []struct {
		Case      string
		R, F, Tau number
		Angle     int
	}
	Balance []struct {
		Case            string
		Load, Arm       number
		Other, Balances number
	}
	Lens []struct {
		Case   string
		F, U   int
		V, M   *number
		Spread bool
	}
	Sheet []struct {
		Case                string
		D, One, Two, D2, By number
	}
	Beam []struct {
		Case                 string
		Mu, X, Past, Stopped number
	}
	Echo []struct {
		Case     string
		C, T, MM number
	}
	Hounsfield []struct {
		KeV              int
		Water, Air, Bone string
		HU               number
	}
	later
}

//go:embed testdata/cases.json
var raw []byte

func read(t *testing.T) (c cases) {
	t.Helper()
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatal(err)
	}
	return c
}

func close(t *testing.T, what string, got float64, want number, share float64) {
	t.Helper()
	if math.Abs(got-float64(want)) > share*math.Abs(float64(want)) {
		t.Errorf("%s is %.14g, not %.14g", what, got, want)
	}
}

// FR-088, FR-089, FR-090.
func TestTube(t *testing.T) {
	t.Parallel()
	all := read(t).Tube
	if len(all) == 0 {
		t.Fatal("no cases")
	}
	for _, c := range all {
		tube := Tube{Metres(c.R), Metres(c.L), PascalSeconds(c.Mu), Pascals(c.DP), TubeDensity}
		close(t, c.Case, float64(tube.Flow()), c.Q, near)
		close(t, c.Case, float64(tube.Resistance()), c.Resistance, near)
		if c.Reynolds == nil {
			continue
		}
		close(t, c.Case, tube.Reynolds(), *c.Reynolds, near)
		close(t, c.Case, tube.Slender(), *c.X, near)
		if tube.Law() != c.Law {
			t.Errorf("%s: %s, not %s", c.Case, tube.Law(), c.Law)
		}
	}
	still := Tube{Radius: 1e-3, Length: 0.1, Viscosity: 4e-3, Density: TubeDensity}
	if still.Flow() != 0 || still.Law() != Holds {
		t.Errorf("nothing pushes and %v flows: %s", still.Flow(), still.Law())
	}
}

// FR-089, FR-090: over every setting there is the law holds, is near its edge or is broken as often as
// it was found apart from the app.
func TestTheLawOverEverySetting(t *testing.T) {
	t.Parallel()
	got := map[Law]int{}
	steps := func(d Dial) (out []int) {
		for v := d.Least; v <= d.Most; v += d.Tap {
			out = append(out, v)
		}
		return out
	}
	for _, r := range steps(TubeHundredths) {
		for _, l := range steps(TubeMillimetres) {
			for _, mu := range steps(ViscosityTenths) {
				for _, p := range steps(PressurePascals) {
					got[TubeSet{r, l, mu, p}.Tube().Law()]++
				}
			}
		}
	}
	if want := read(t).Grid; got[Holds] != want.Holds || got[NearTheEdge] != want.Near || got[Broken] != want.Broken {
		t.Errorf("%v, not %v", got, want)
	}
}

// FR-088: at the first settings 0.012272 mL a second; twice the radius lets 16 times as much through.
func TestTheFirstTube(t *testing.T) {
	t.Parallel()
	wide := FirstTube
	wide.Radius *= 2
	q := float64(FirstTube.Tube().Flow())
	close(t, "the first flow in mL/s", q*1e6, 0.012271846303085130, near)
	close(t, "twice the radius", float64(wide.Tube().Flow())/q, 16, near)
}

// FR-091.
func TestLever(t *testing.T) {
	t.Parallel()
	c := read(t)
	for _, v := range c.Lever {
		got := Arm{Metres(v.R), Newtons(v.F), v.Angle}.Torque()
		if v.Tau == 0 && got != 0 {
			t.Errorf("%s is %v, not 0 itself", v.Case, got)
		}
		close(t, v.Case, float64(got), v.Tau, near)
	}
	for _, v := range c.Balance {
		got, ok := Balancing(Arm{Metres(v.Arm), Newtons(v.Load), 90}.Torque(), Metres(v.Other), 90)
		if !ok {
			t.Errorf("%s: nothing holds it", v.Case)
		}
		close(t, v.Case, float64(got), v.Balances, near)
	}
	if got, ok := Balancing(1, 1, 180); ok {
		t.Errorf("along the arm %v holds it", got)
	}
	if got, ok := FirstLever.Balance(); !ok || math.Abs(float64(got)-40) > 40*near || math.Abs(float64(FirstLever.Turning().Torque())-2) > 2*near {
		t.Errorf("the first lever is held by %v", got)
	}
}

// FR-092, FR-093.
func TestLens(t *testing.T) {
	t.Parallel()
	for _, c := range read(t).Lens {
		l := LensSet{c.F, c.U}.Lens()
		at, size, ok := l.At()
		if ok != (c.V != nil && !c.Spread) || ok != (l.Image() == Real) || (l.Image() == Spreading) != c.Spread {
			t.Errorf("%s: %s", c.Case, l.Image())
		}
		if ok {
			close(t, c.Case, at, *c.V, near)
			close(t, c.Case, size, *c.M, near)
		}
	}
}

// FR-094: two sides alike let 0 itself through.
func TestDiffusion(t *testing.T) {
	t.Parallel()
	for _, c := range read(t).Sheet {
		got := Sheet{SquareMetresPerSec(c.D), MolesPerCubic(c.One), MolesPerCubic(c.Two), Metres(c.D2)}.Flux()
		if c.One == c.Two && got != 0 {
			t.Errorf("%s lets %v through", c.Case, got)
		}
		close(t, c.Case, float64(got), c.By, near)
	}
	close(t, "the first sheet", float64(FirstDiffusion.Sheet().Flux()), 2e-5, near)
}

// FR-095.
func TestScanner(t *testing.T) {
	t.Parallel()
	c := read(t)
	for _, v := range c.Beam {
		const inAMetre = 100 // centimetres
		b := Beam{PerMetre(v.Mu * inAMetre), Metres(v.X / inAMetre)}
		close(t, v.Case, b.Through(), v.Past, near)
		close(t, v.Case, b.Stopped(), v.Stopped, near)
	}
	for _, v := range c.Echo {
		close(t, v.Case, float64(Echo{MetresPerSecond(v.C), Seconds(v.T * 1e-6)}.Depth()), v.MM*1e-3, near)
	}
	close(t, "the first block", FirstScanner.Beam().Through(), 0.13533528323661269, near)
	close(t, "the first echo", float64(FirstScanner.Sounding().Depth()), 0.077, near)
}

// decimal is a figure as its source prints it.
func decimal(t *testing.T, s string) figures.Decimal {
	t.Helper()
	d, err := figures.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// FR-085: what a page says of an experiment is found by its ID.
func TestTheBench(t *testing.T) {
	t.Parallel()
	b := NewBench([]Explained{{ID: TubeID, Title: "Flow"}}, []Attenuation{{KeV: 40}})
	if e := b.One(TubeID); e == nil || e.Title != "Flow" || len(b.Beams) != 1 {
		t.Errorf("the tube is %v", e)
	}
}

// FR-096: the same mixture has another number at every energy; the source's own figures have six
// digits.
func TestHounsfield(t *testing.T) {
	t.Parallel()
	const printed = 1e-5
	for _, c := range read(t).Hounsfield {
		close(t, strconv.Itoa(c.KeV)+" keV", Attenuation{KeV: c.KeV, Water: decimal(t, c.Water), Air: decimal(t, c.Air), Bone: decimal(t, c.Bone)}.Hounsfield(), c.HU, printed)
	}
}

// NFR-PLAIN: what a law or an image is said to be is never empty.
func TestWordsOfTheLaboratory(t *testing.T) {
	t.Parallel()
	for _, s := range []string{Holds.String(), NearTheEdge.String(), Broken.String(), Real.String(), Beside.String(), Spreading.String()} {
		if s == "" {
			t.Error("a state has no words")
		}
	}
	if len(Experiments) != 12 {
		t.Errorf("%d experiments", len(Experiments))
	}
}
