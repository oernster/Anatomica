package application

import "anatomica/internal/domain/laboratory"

// experiment is what is said of one whatever its settings: what its buttons call it, the question
// it answers, its sources in short, its formulas, those that may share a line together, what each
// letter in them is, what is taken for granted and what it does not tell (FR-086, FR-097); from and
// to are the first and the last of its knobs.
type experiment struct {
	name, asks, credit      string
	formulas                [][]string
	letters, granted, ideal string
	from, to                Knob
}

var experiments = [laboratoryViews]experiment{
	TubeBench: {
		name: "Tube", asks: "How much flows through it?",
		credit:   "Formula: Sensors 10 (2010) 10560, CC BY 3.0; DOE-HDBK-1012/3-92.",
		formulas: [][]string{{"Q = π r⁴ Δp / (8 μ L)", "R = Δp / Q"}, {"Re = 2 ρ Q / (π μ r)"}},
		letters:  "Q flow, r radius, Δp pressure difference, μ viscosity, L length, R resistance, Re Reynolds number, ρ density",
		granted:  "Steady flow in even layers in a stiff, round tube; one viscosity. The density is " + whole(float64(laboratory.TubeDensity)) + " kg/m³.",
		ideal:    "An ideal tube. It does not tell the flow in a blood vessel, which is not stiff, nor anybody's pressure.",
		from:     RadiusKnob, to: PressureKnob,
	},
	LeverBench: {
		name: "Lever", asks: "What force balances it?",
		credit:   "Formula: B. Crowell, Light and Matter, CC BY-SA; doi 10.1186/1475-925X-13-134, CC BY 4.0.",
		formulas: [][]string{{"τ = r F sin θ"}, {"F₂ = τ / (r₂ sin θ₂)"}},
		letters:  "τ torque, r arm, F force, θ angle between arm and force; F₂, r₂, θ₂ those of the balancing force",
		granted:  "One stiff arm on one pivot without rubbing; all forces in one plane; nothing moves.",
		ideal:    "An ideal lever. It does not tell the force in a real joint, where many muscles share the load, nor what a joint can bear.",
		from:     ArmKnob, to: OtherAngleKnob,
	},
	LensBench: {
		name: "Lens", asks: "Where does the image stand?",
		credit:   "Formula: J. P. C. Southall, 1918; B. Crowell, Light and Matter, CC BY-SA.",
		formulas: [][]string{{"1/f = 1/u + 1/v", "m = −v / u"}},
		letters:  "f focal length, u distance of the object, v distance of the image, m size of the image; a minus says upside down",
		granted:  "A lens without thickness with air on both sides; one colour; rays close to the axis.",
		ideal:    "An ideal lens. It does not tell how an eye sees, for an eye is no thin lens in air, nor anything about glasses.",
		from:     FocalKnob, to: ObjectKnob,
	},
	SheetBench: {
		name: "Sheet", asks: "How much passes through?",
		credit:   "Formula: doi 10.1002/elsc.202400041 and 10.1038/s41467-018-04242-4, CC BY 4.0.",
		formulas: [][]string{{"J = D (c₁ − c₂) / d"}},
		letters:  "J what passes through each square metre in a second, D diffusion coefficient, c₁ and c₂ concentration on the two sides, d thickness",
		granted:  "A steady state; the sides stay as they are; the substance moves by itself, with no flow and no pumps.",
		ideal:    "An ideal sheet. It does not tell how a cell or a lung takes up a substance.",
		from:     SpreadKnob, to: TwoKnob,
	},
	ScannerBench: {
		name: "Scanner", asks: "How much of a beam gets through?",
		credit:   "Formulas: NSRDS-NBS 29, 1969; doi 10.1186/s13244-021-01071-w, CC BY 4.0.",
		formulas: [][]string{{"I / I₀ = e^(−μ x)", "x = c t / 2"}},
		letters:  "I / I₀ share that goes straight through, μ weakening for each cm, x thickness or depth, c speed of sound, t time there and back",
		granted:  "A narrow beam of one energy; one speed of sound all the way.",
		ideal:    "An ideal block and an ideal layer, both made up. It tells no dose nor what a grey tone means in a person.",
		from:     WeakeningKnob, to: SoundKnob,
	},
	HounsfieldChart: {
		name: "One material, many numbers", asks: "Is there one number for bone?",
		credit: "Data: NSRDS-NBS 29, 1969. Formula: doi 10.1371/journal.pone.0208820, CC0.",
	},
}

// Benches are the experiments in their order; the chart beside the scanner is none of them.
var Benches = []LaboratoryView{TubeBench, LeverBench, LensBench, SheetBench, ScannerBench}

// Name is what the buttons to an experiment call it.
func (v LaboratoryView) Name() string { return experiments[v].name }

// ExperimentCard is an experiment on the page the subject opens on (FR-085).
type ExperimentCard struct {
	View       LaboratoryView
	Name, Asks string
}

// LaboratoryPage is that page.
type LaboratoryPage struct{ Cards []ExperimentCard }

// TheLaboratory is that page: the experiments with the chart beside them.
func (d *Desk) TheLaboratory() (page LaboratoryPage) {
	for v := TubeBench; v <= HounsfieldChart; v++ {
		page.Cards = append(page.Cards, ExperimentCard{View: v, Name: v.Name(), Asks: experiments[v].asks})
	}
	return page
}

// SeeExperiment shows the page of an experiment or of the chart, with the settings it was left with.
func (d *Desk) SeeExperiment(v LaboratoryView) {
	d.page.Subject, d.page.Laboratory.View = Laboratory, v
}
