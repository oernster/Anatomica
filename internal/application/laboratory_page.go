package application

import (
	"fmt"
	"math"
	"slices"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/figures"

	"anatomica/internal/domain/laboratory"
)

// ExperimentPage is what the page of every experiment has (FR-086). Near is a sentence under the
// results, said loudly where Warns; Drawing is one of the drawings below.
type ExperimentPage struct {
	Settings                []Setting
	Drawing                 any
	Rows                    []atlas.Row
	Near                    string
	Warns                   bool
	Formulas                [][]string
	Letters, Granted, Ideal string
	Chart                   atlas.Chart
	Plot                    Plot
	Before, After           LaboratoryView
}

// TheExperiment is the one showing; that of the tube where none is.
func (d *Desk) TheExperiment() (page ExperimentPage) {
	at := d.page.Laboratory
	switch at.View {
	case LeverBench:
		page = lever(at.Lever)
	case LensBench:
		page = lens(at.Lens)
	case SheetBench:
		page = sheet(at.Diffusion)
	case ScannerBench:
		page = scanner(at.Scanner)
	case RodBench:
		page = rod(at.Rod)
	case HeatBench:
		page = heat(at.Heat)
	case BindingBench:
		page = binding(at.Binding)
	case PumpBench:
		page = pump(at.Pump)
	case OsmosisBench:
		page = osmosis(at.Osmosis)
	case MembraneBench:
		page = membrane(at.Membrane)
	default:
		at.View = TubeBench
		page = tube(at.Tube)
	}
	of := experiments[at.View]
	page.Settings, page.Formulas, page.Letters, page.Granted, page.Ideal = d.settings(of), of.formulas, of.letters, of.granted, of.ideal
	page.Before, page.After = at.View.beside(-1), at.View.beside(1)
	return page
}

// beside is the experiment n places after v, going round from the last to the first.
func (v LaboratoryView) beside(n int) LaboratoryView {
	return Benches[(slices.Index(Benches, v)+n+len(Benches))%len(Benches)]
}

// inUnit is a result in a unit of which so many make one of the SI unit.
func inUnit(v, per float64, unit string) string { return atlas.Result(v*per) + unit }

const (
	perMilli   = 1e3
	perMicro   = 1e6
	perCenti   = 100
	inPercent  = 100
	percent    = "%"
	inMillilit = " mL/s"
)

// The two charts' second point: where it stands against the reader's own, so that the two can be
// compared.
const twice = 2

// TubeDrawing is a tube along its length, then two of them end on: the reader's and one of twice
// the radius.
type TubeDrawing struct {
	Pressure, Radius, Length string
	Even                     bool // the law holds, so it flows in even layers
	Ends                     [2]TubeEnd
}

// TubeEnd is a tube seen end on: Flow is what goes through it, in the unit Under says with more.
type TubeEnd struct{ Radius, Flow, Under string }

// tube is a tube with its flow against its radius (FR-088). No flow is shown where the law does not
// hold (FR-090).
func tube(set laboratory.TubeSet) (page ExperimentPage) {
	const steps, half, sixteen = 4, 2, ", ×16"
	of, dial := set.Tube(), laboratory.TubeHundredths
	flow := func(hundredths int) (float64, bool) {
		of := set
		of.Radius = hundredths
		one := of.Tube()
		return float64(one.Flow()) * perMicro, one.Law() != laboratory.Broken
	}
	end := func(hundredths int, times string) TubeEnd {
		q, holds := flow(hundredths)
		e := TubeEnd{Radius: RadiusKnob.with(hundredths), Flow: atlas.Result(q), Under: inMillilit[1:] + times}
		if !holds {
			e.Flow, e.Under = "no flow", "the law fails"
		}
		return e
	}
	q, holds := flow(set.Radius)
	page.Drawing = TubeDrawing{
		Pressure: PressureKnob.with(set.Pressure), Radius: RadiusKnob.with(set.Radius), Length: LengthKnob.with(set.Length), Even: holds,
		Ends: [2]TubeEnd{end(set.Radius, ""), end(twice*set.Radius, sixteen)},
	}
	through, against := atlas.Result(q)+inMillilit, atlas.Result(float64(of.Resistance()))+" Pa·s/m³"
	if !holds {
		through, against = "none shown", "none shown"
	}
	page.Rows = []atlas.Row{
		atlas.Plain("Flow", through), atlas.Plain("Resistance", against),
		{Label: "Reynolds number", Note: fmt.Sprintf("the law holds below %d", laboratory.Laminar), Value: atlas.Result(of.Reynolds()), Short: atlas.Result(of.Reynolds())},
		atlas.Plain("With these settings", of.Law().String()),
	}

	c := atlas.Chart{Title: "Flow in mL/s, against radius in mm", Across: atlas.ScaleOf(0, RadiusKnob.in(dial.Most), steps, "")}
	most := 0.0
	for r := 1; r <= dial.Most; r++ {
		q, holds := flow(r)
		if !holds {
			c.Edge = atlas.Edge{At: RadiusKnob.in(r), Words: "from here the law fails"}
			break
		}
		most = q
		c.Curve = append(c.Curve, [2]float64{RadiusKnob.in(r), q})
	}
	c.Up = atlas.ScaleOf(0, atlas.Reaching(most, steps), steps, "")
	other := twice * set.Radius
	if _, holds := flow(other); !holds || other > dial.Most {
		other = set.Radius / half
	}
	for _, r := range []int{set.Radius, other} {
		if q, holds := flow(r); holds {
			c.Points = append(c.Points, atlas.ChartPoint{At: [2]float64{RadiusKnob.in(r), q}, Says: atlas.Result(q), Own: r == set.Radius})
		}
	}
	page.Chart = c
	return page
}

// in is a setting in the unit the knob shows.
func (k Knob) in(v int) float64 { return float64(v) / knobs[k].per }

// LeverDrawing is a lever with two forces on it: the lengths of their arms in metres, the angles
// to the arm and what is said of each.
type LeverDrawing struct {
	Arm, Other                float64
	Angle, OtherAngle         int
	ArmSays, OtherSays        string
	AngleSays, Force, Holding string
	Holds                     bool // there is something to balance
}

// lever is a lever with its torque against the angle (FR-091).
func lever(set laboratory.LeverSet) (page ExperimentPage) {
	const across, up, usual, other, near = 4, 5, 30, 90, 20
	torque := func(degrees int) float64 {
		at := set
		at.Angle = degrees
		return float64(at.Turning().Torque())
	}
	balance, _ := set.Balance() // no setting of the other angle lies along the arm
	page.Drawing = LeverDrawing{
		Arm: ArmKnob.in(set.Arm), Other: OtherKnob.in(set.Other), Angle: set.Angle, OtherAngle: set.OtherAngle,
		ArmSays: ArmKnob.with(set.Arm), OtherSays: OtherKnob.with(set.Other), AngleSays: AngleKnob.with(set.Angle), Force: ForceKnob.with(set.Force), Holding: atlas.Result(float64(balance)) + " N balances",
		Holds: balance > 0,
	}
	page.Rows = []atlas.Row{atlas.Plain("Torque", atlas.Result(torque(set.Angle))+" N·m"), atlas.Plain("Force that balances it", atlas.Result(float64(balance))+" N")}

	most := laboratory.ArmDegrees.Most
	c := atlas.Chart{Title: "Torque in N·m, against the angle", Across: atlas.ScaleOf(0, float64(most), across, "°"), Up: atlas.ScaleOf(0, atlas.Reaching(torque(other), up), up, "")}
	for a := 0; a <= most; a += 2 {
		c.Curve = append(c.Curve, [2]float64{float64(a), torque(a)})
	}
	second := usual
	if a := set.Angle - usual; a > -near && a < near {
		second = other
	}
	for _, a := range []int{set.Angle, second} {
		c.Points = append(c.Points, atlas.ChartPoint{At: [2]float64{float64(a), torque(a)}, Says: atlas.Result(torque(a)), Own: a == set.Angle})
	}
	page.Chart = c
	return page
}

// LensDrawing is a lens with a thing before it, in millimetres: Image is where the image stands
// and Size how large it is against the thing, below 0 for upside down. Without a real one None
// says why.
type LensDrawing struct {
	Focal, Object, Image, Size float64
	ObjectSays, ImageSays      string
	None                       string
}

// lens is a thin lens with where its image stands against where the thing does (FR-092, FR-093).
func lens(set laboratory.LensSet) (page ExperimentPage) {
	const across, up, usual, points, bend = 4, 3, 6, 100, 3
	of := set.Lens()
	at, size, real := of.At()
	drawing := LensDrawing{Focal: float64(of.Focal), Object: float64(of.Object), Image: at, Size: size, ObjectSays: ObjectKnob.with(set.Object)}
	most := usual * float64(of.Focal)
	if real {
		drawing.ImageSays = inUnit(at, 1, " mm")
		page.Rows = []atlas.Row{
			{Label: "The image stands", Note: "behind the lens", Value: drawing.ImageSays, Short: drawing.ImageSays},
			{Label: "Its size", Note: "against the object's", Value: atlas.Result(-size), Short: atlas.Result(-size)},
			atlas.Plain("It stands", "upside down"),
		}
		page.Near = "With the object at the focal length the rays leave side by side: no image. Nearer than that there is no real image."
		most = max(most, at)
	} else {
		drawing.None = of.Image().String()
		page.Near, page.Warns = map[laboratory.Image]string{
			laboratory.Beside:    "The object stands at the focal length: the rays leave side by side and there is no image.",
			laboratory.Spreading: "The object stands nearer than the focal length: the rays spread and there is no real image.",
		}[of.Image()], true
		page.Rows = []atlas.Row{atlas.Plain("The image", "none"), atlas.Plain("Its size", "none")}
	}
	page.Drawing = drawing

	far := float64(laboratory.ObjectMillimetres.Most)
	c := atlas.Chart{
		Title: "Image against object distance, mm", Across: atlas.ScaleOf(0, far, across, ""), Up: atlas.ScaleOf(0, atlas.Reaching(most, up), up, ""),
		Edge: atlas.Edge{At: drawing.Focal, Words: "dashed: no image"},
	}
	from := c.Up.To * drawing.Focal / (c.Up.To - drawing.Focal) // where the image stands at the top of the chart
	for i := range points + 1 {
		u := from + (far-from)*math.Pow(float64(i)/points, bend)
		c.Curve = append(c.Curve, [2]float64{u, u * drawing.Focal / (u - drawing.Focal)})
	}
	if real {
		c.Points = []atlas.ChartPoint{{At: [2]float64{drawing.Object, at}, Says: atlas.Result(at), Own: true}}
	}
	page.Chart = c
	return page
}

// SheetDrawing is a sheet with how much there is on each side against the fuller one; Way is
// 1 from side one to side two, -1 back and 0 where nothing passes.
type SheetDrawing struct {
	One, Two                 float64
	OneSays, TwoSays, Across string
	Way                      int
}

// sheet is what passes through a sheet, against its thickness (FR-094).
func sheet(set laboratory.DiffusionSet) (page ExperimentPage) {
	const steps, points, usual, half, bend = 4, 100, 4, 2, 2
	of, dial := set.Sheet(), laboratory.SheetMicrometres
	flux := func(micrometres float64) float64 {
		at := of
		at.Thickness = laboratory.Metres(micrometres / perMicro)
		return math.Abs(float64(at.Flux()))
	}
	own := float64(set.Thickness)
	full := math.Max(1, float64(max(set.One, set.Two)))
	drawing := SheetDrawing{
		One: float64(set.One) / full, Two: float64(set.Two) / full, OneSays: OneKnob.with(set.One), TwoSays: TwoKnob.with(set.Two), Across: SheetKnob.with(set.Thickness),
	}
	way := "neither: the sides are alike"
	switch j := of.Flux(); {
	case j > 0:
		drawing.Way, way = 1, "from side 1 to side 2"
	case j < 0:
		drawing.Way, way = -1, "from side 2 to side 1"
	}
	page.Drawing = drawing
	lasts := lasting(of.Steady())
	page.Rows = []atlas.Row{
		atlas.Plain("Passes", atlas.Result(flux(own))+" mol/(m² s)"), atlas.Plain("Which way", way),
		{Label: "Steady after", Note: "to 99%, from an empty sheet", Value: lasts, Short: lasts},
	}

	to := min(atlas.Reaching(usual*own, steps), float64(dial.Most))
	// The chart is in the power of ten that its scale needs.
	most := atlas.Reaching(usual*flux(own), steps)
	power := 0
	if flux(own) > 0 {
		power = int(math.Floor(math.Log10(most) + 1e-9))
	}
	in := math.Pow10(-power)
	title := "mol/(m² s), against µm"
	if power != 0 {
		title = atlas.Ten(power) + " " + title
	}
	c := atlas.Chart{Title: title, Across: atlas.ScaleOf(0, to, steps, ""), Up: atlas.ScaleOf(0, most*in, steps, "")}
	from := own * flux(own) / most
	for i := range points + 1 {
		d := from + (to-from)*math.Pow(float64(i)/points, bend)
		c.Curve = append(c.Curve, [2]float64{d, flux(max(d, 1)) * in})
	}
	other := twice * own
	if other > to {
		other = own / half
	}
	for i, d := range []float64{own, other} {
		c.Points = append(c.Points, atlas.ChartPoint{At: [2]float64{d, flux(d) * in}, Says: atlas.Result(flux(d) * in), Own: i == 0})
	}
	page.Chart = c
	return page
}

// lasting is about how long something takes, in two digits.
func lasting(s laboratory.Seconds) string {
	const minute, digits, most = 60, 2, 120
	v, unit := float64(s), " s"
	if v >= most {
		v, unit = v/minute, " minutes"
	}
	return "about " + figures.Plain(v, digits).String() + unit
}

// ScannerDrawing is a beam going through a block, of whose rays so many of all go straight on, over
// an echo from a layer.
type ScannerDrawing struct {
	Rays, Through            int
	Says, Block, Echo, Depth string
	Solid                    bool // the block is thicker than nothing
}

// scanner is what comes through a block and how deep a layer lies (FR-095).
func scanner(set laboratory.ScannerSet) (page ExperimentPage) {
	const rays, across, up, points = 15, 3, 4, 120
	beam := set.Beam()
	share := func(cm float64) float64 {
		at := beam
		at.Thickness = laboratory.Metres(cm / perCenti)
		return at.Through() * inPercent
	}
	own, half := BlockKnob.in(set.Block), float64(beam.Half())*perCenti
	straight := int(math.Round(rays * beam.Through()))
	depth := inUnit(float64(set.Sounding().Depth()), perMilli, " mm")
	page.Drawing = ScannerDrawing{
		Rays: rays, Through: straight, Says: fmt.Sprintf("X-rays: %d of %d go straight on", straight, rays), Block: BlockKnob.with(set.Block), Solid: set.Block > 0,
		Echo: EchoKnob.with(set.Echo) + " in all", Depth: depth,
	}
	page.Rows = []atlas.Row{
		atlas.Plain("Goes straight through", atlas.Result(share(own))+percent), atlas.Plain("Half is left after", atlas.Result(half)+" cm"), atlas.Plain("Depth of the echo", depth),
	}

	most := BlockKnob.in(laboratory.BlockTenths.Most)
	c := atlas.Chart{Title: "Share in %, against thickness in cm", Across: atlas.ScaleOf(0, most, across, ""), Up: atlas.ScaleOf(0, inPercent, up, "")}
	for i := range points + 1 {
		x := most * float64(i) / points
		c.Curve = append(c.Curve, [2]float64{x, share(x)})
	}
	for i, x := range []float64{own, half} {
		c.Points = append(c.Points, atlas.ChartPoint{At: [2]float64{x, share(x)}, Says: atlas.Result(share(x)), Own: i == 0})
	}
	page.Chart = c
	return page
}
