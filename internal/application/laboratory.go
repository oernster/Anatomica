package application

import (
	"slices"

	"remarkablepro-common/domain/cited"

	"anatomica/internal/domain/laboratory"
	"anatomica/internal/domain/things"
)

// LaboratoryView is a page of this subject. What is kept has its number, so a new one goes at the
// end.
type LaboratoryView int

const (
	AllExperiments LaboratoryView = iota
	TubeBench
	LeverBench
	LensBench
	SheetBench
	ScannerBench
	HounsfieldChart // of one material at many energies (FR-096)
	WaysOfSeeing    // FR-080
	OneWay
	OneTerm // a word of anatomists
	EveryTerm
	RodBench
	HeatBench
	BindingBench
	PumpBench
	OsmosisBench
	MembraneBench
	laboratoryViews
)

// benches are the pages of the experiments by their IDs.
var benches = map[string]LaboratoryView{
	laboratory.TubeID: TubeBench, laboratory.LeverID: LeverBench, laboratory.LensID: LensBench, laboratory.DiffusionID: SheetBench,
	laboratory.ScannerID: ScannerBench, laboratory.RodID: RodBench, laboratory.HeatID: HeatBench, laboratory.BindingID: BindingBench, laboratory.PumpID: PumpBench,
	laboratory.OsmosisID: OsmosisBench, laboratory.MembraneID: MembraneBench, laboratory.HounsfieldID: HounsfieldChart,
}

// LaboratoryAt is where the reader is among the experiments, with the settings of each; also among
// the ways of seeing: Way and Term are the IDs of those last looked at.
type LaboratoryAt struct {
	View      LaboratoryView
	Way, Term string
	Tube      laboratory.TubeSet
	Lever     laboratory.LeverSet
	Lens      laboratory.LensSet
	Diffusion laboratory.DiffusionSet
	Scanner   laboratory.ScannerSet
	Rod       laboratory.RodSet
	Heat      laboratory.HeatSet
	Binding   laboratory.BindingSet
	Pump      laboratory.PumpSet
	Osmosis   laboratory.OsmosisSet
	Membrane  laboratory.MembraneSet
}

func (at LaboratoryAt) shown() things.Ref {
	switch at.View {
	case OneWay:
		return things.Ref{Kind: things.Way, ID: at.Way}
	case OneTerm:
		return things.Ref{Kind: things.Term, ID: at.Term}
	}
	for id, v := range benches {
		if v == at.View {
			return things.Ref{Kind: things.Experiment, ID: id}
		}
	}
	return things.Ref{}
}

// mended is at with the first settings in the place of a set that is past a limit.
func (at LaboratoryAt) mended() LaboratoryAt {
	if !at.Tube.Holds() {
		at.Tube = laboratory.FirstTube
	}
	if !at.Lever.Holds() {
		at.Lever = laboratory.FirstLever
	}
	if !at.Lens.Holds() {
		at.Lens = laboratory.FirstLens
	}
	if !at.Diffusion.Holds() {
		at.Diffusion = laboratory.FirstDiffusion
	}
	if !at.Scanner.Holds() {
		at.Scanner = laboratory.FirstScanner
	}
	if !at.Rod.Holds() {
		at.Rod = laboratory.FirstRod
	}
	if !at.Heat.Holds() {
		at.Heat = laboratory.FirstHeat
	}
	if !at.Binding.Holds() {
		at.Binding = laboratory.FirstBinding
	}
	if !at.Pump.Holds() {
		at.Pump = laboratory.FirstPump
	}
	if !at.Osmosis.Holds() {
		at.Osmosis = laboratory.FirstOsmosis
	}
	if !at.Membrane.Holds() {
		at.Membrane = laboratory.FirstMembrane
	}
	return at
}

// with is at gone to the page from is on with the settings of that experiment alone. A page that
// is found or led to has none of its own, so they stay as they were left (FR-009).
func (at LaboratoryAt) with(from LaboratoryAt) LaboratoryAt {
	switch at.View = from.View; at.View {
	case TubeBench:
		at.Tube = kept(from.Tube, at.Tube)
	case LeverBench:
		at.Lever = kept(from.Lever, at.Lever)
	case LensBench:
		at.Lens = kept(from.Lens, at.Lens)
	case SheetBench:
		at.Diffusion = kept(from.Diffusion, at.Diffusion)
	case ScannerBench:
		at.Scanner = kept(from.Scanner, at.Scanner)
	case RodBench:
		at.Rod = kept(from.Rod, at.Rod)
	case HeatBench:
		at.Heat = kept(from.Heat, at.Heat)
	case BindingBench:
		at.Binding = kept(from.Binding, at.Binding)
	case PumpBench:
		at.Pump = kept(from.Pump, at.Pump)
	case OsmosisBench:
		at.Osmosis = kept(from.Osmosis, at.Osmosis)
	case MembraneBench:
		at.Membrane = kept(from.Membrane, at.Membrane)
	case OneWay:
		at.Way = from.Way
	case OneTerm:
		at.Term = from.Term
	}
	return at
}

// kept is one set of settings; it is the other where that has none.
func kept[T comparable](one, other T) T {
	var none T
	if one == none {
		return other
	}
	return one
}

// laboratoryTopic is the desk as this subject uses it.
type laboratoryTopic struct{ ofSubject }

func (t laboratoryTopic) Basis() string { return worked }

func (t laboratoryTopic) Credits() string {
	return or(experiments[t.page.Laboratory.View].credit, "Drawn for Anatomica. Each experiment names the sources of its formula.")
}

// Called tells one kept experiment from another by the settings that were changed.
func (t laboratoryTopic) Called() string {
	at := t.page.Laboratory
	of := experiments[at.View]
	if !slices.Contains(Benches, at.View) {
		return t.Heading()
	}
	if with := at.changed(of); with != "" {
		return of.name + ": " + with
	}
	return of.name + ", as it starts"
}

// Step goes to the experiment beside the one showing.
func (t laboratoryTopic) Step(n int) {
	if at := &t.page.Laboratory; slices.Contains(Benches, at.View) {
		at.View = at.View.beside(n)
	}
}

func (t laboratoryTopic) Mend(p *Page) {
	p.Laboratory = p.Laboratory.mended()
	at := &p.Laboratory
	there := at.View >= 0 && at.View < laboratoryViews
	switch at.View {
	case OneWay:
		there = t.Desk.Seeing.One(at.Way) != nil
	case OneTerm:
		there = t.Desk.Seeing.Terms.One(at.Term) != nil
	}
	if !there {
		at.View = AllExperiments
	}
}

func (t laboratoryTopic) Enter() { t.page.Laboratory.View = AllExperiments }
func (t laboratoryTopic) Lead()  { t.Enter() }

func (t laboratoryTopic) Behind() (heading string, words []string) {
	of := t.told()
	for _, e := range t.Desk.Laboratory.All() {
		for _, s := range e.Sources {
			of = append(of, cited.Words{From: s})
		}
	}
	for _, b := range t.Desk.Laboratory.Beams {
		of = append(of, cited.Words{From: b.From})
	}
	return t.behind(of, "Every result is worked out on the tablet by the formula on its page. Each is of an ideal tube, lever, lens, sheet, block, rod, plate, carrier, pump or membrane; none is of a body.", "The ways of seeing and the terms are told in whole sentences of the sources named here.")
}
