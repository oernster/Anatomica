package application

import (
	"slices"

	"anatomica/internal/domain/laboratory"
)

// rodLength is what is written of the length of every rod.
var rodLength = inUnit(float64(laboratory.RodLength), perMilli, " mm")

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
	RodBench: {
		name: "Rod", asks: "How far does it stretch?",
		credit:   "Formula: DOE-HDBK-1017/1-93.",
		formulas: [][]string{{"σ = F / A", "ε = σ / E"}, {"ΔL = ε L", "A = π (r₂² − r₁²)"}},
		letters:  "σ stress, F pull, A area cut across, ε strain, E stiffness, ΔL what it grows by, L length, r₂ and r₁ outer and inner radius",
		granted:  "One material, alike all ways and pulled along its axis. Up to a limit that each material has, stress and strain grow together; past it the formula fails.",
		ideal:    "An ideal rod, " + rodLength + " long. It does not tell how a bone bends nor when anything breaks.",
		from:     PullKnob, to: InnerKnob,
	},
	HeatBench: {
		name: "Heat", asks: "How much is passed on?",
		credit:   "Formulas: DOE-HDBK-1012/2-92. The constant σ: NIST.",
		formulas: [][]string{{"q = k A (T₁ − T₂) / d", "q = h A (T₁ − T₂)"}, {"q = ε σ A (T₁⁴ − T₂⁴)"}},
		letters:  "q heat each second, k conductivity, A area, d thickness, h convection, ε emissivity, T in kelvin",
		granted:  "A steady state, flat sides, an area of 1 m²; for rays, surroundings on every side.",
		ideal:    "Ideal plates. It does not tell what a body gives off: sweat, clothes and blood flow are left out.",
		from:     WarmKnob, to: EmissivityKnob,
	},
	BindingBench: {
		name: "Binding", asks: "How many places are taken?",
		credit:   "Formula: Entropy 24 (2022) 1214, CC BY 4.0. Also doi 10.1371/journal.pcbi.1003106, CC BY 4.0.",
		formulas: [][]string{{"Y = pⁿ / (P₅₀ⁿ + pⁿ)"}},
		letters:  "Y share of the places taken, p pressure of the gas, P₅₀ pressure at which half are taken, n steepness",
		granted:  "A made-up carrier with one steepness everywhere; made-up units of pressure.",
		ideal:    "An ideal curve. It does not tell how much oxygen anybody’s blood holds.",
		from:     GasKnob, to: SteepnessKnob,
	},
	PumpBench: {
		name: "Pump", asks: "What work does a cycle do?",
		credit:   "After: Critical Care 20 (2016) 270, doi 10.1186/s13054-016-1439-6, CC BY 4.0.",
		formulas: [][]string{{"V = V₂ − V₁", "W = (p₂ − p₁) V"}, {"each minute: V × cycles"}},
		letters:  "V volume moved, V₂ and V₁ fullest and emptiest, W work of a cycle, p₂ and p₁ high and low pressure",
		granted:  "A made-up pump whose loop has four straight sides; made-up units.",
		ideal:    "An ideal pump. A heart’s loop is curved; this tells nothing of how well a heart does.",
		from:     FullestKnob, to: CyclesKnob,
	},
	OsmosisBench: {
		name: "Osmosis", asks: "What pressure stops the water?",
		credit:   "Formula: Membranes 13 (2023) 427, doi 10.3390/membranes13040427, CC BY 4.0. R: NIST.",
		formulas: [][]string{{"Π = i c R T"}},
		letters:  "Π osmotic pressure, i particles from each unit dissolved, c what is dissolved, R gas constant, T temperature in kelvin",
		granted:  "Very little dissolved; a sheet that lets water through and nothing else; each unit falls apart fully. With more dissolved the formula drifts off.",
		ideal:    "An ideal sheet. It tells nothing of fluids given to people nor of a living cell, whose wall leaks and pumps.",
		from:     DissolvedKnob, to: ParticlesKnob,
	},
	MembraneBench: {
		name: "Membrane", asks: "What potential holds the balance?",
		credit:   "Formula: eLife 11 (2022) e68541, doi 10.7554/eLife.68541, CC BY 4.0. Constants R and F: NIST.",
		formulas: [][]string{{"E = (R T / (z F)) ln(cₒ / cᵢ)"}},
		letters:  "E inside against outside, R gas constant, T temperature in kelvin, z charge, F Faraday constant, cₒ and cᵢ outside and inside",
		granted:  "One kind of ion, at balance. With none of it on one side the formula has no answer, so each side starts at " + OutsideKnob.plain(laboratory.OutsideMoles.Least) + ".",
		ideal:    "One made-up ion. It is not the potential of a living cell, which several ions pass at once; it tells nothing of a nerve’s signal nor of fluids given to people.",
		from:     OutsideKnob, to: MembraneKnob,
	},
	HounsfieldChart: {
		name: "One material, many numbers", asks: "Is there one number for bone?",
		credit: "Data: NSRDS-NBS 29, 1969. Formula: doi 10.1371/journal.pone.0208820, CC0.",
	},
}

// Benches are the experiments in their order; the chart beside the scanner is none of them.
var Benches = []LaboratoryView{TubeBench, LeverBench, LensBench, SheetBench, ScannerBench, RodBench, HeatBench, BindingBench, PumpBench, OsmosisBench, MembraneBench}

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
	for _, v := range append(slices.Clone(Benches), HounsfieldChart) {
		page.Cards = append(page.Cards, ExperimentCard{View: v, Name: v.Name(), Asks: experiments[v].asks})
	}
	return page
}

// SeeExperiment shows the page of an experiment or of the chart, with the settings it was left with.
func (d *Desk) SeeExperiment(v LaboratoryView) {
	d.page.Subject, d.page.Laboratory.View = Laboratory, v
}
