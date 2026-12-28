package application_test

import (
	"testing"

	"remarkablepro-common/application/atlas"

	. "anatomica/internal/application"
	"anatomica/internal/domain/laboratory"
	"anatomica/internal/domain/things"
)

// views is every page of a subject by its number, other being the view of the page.
func view(p Page) int {
	return int(p.Body.View) + int(p.Systems.View) + int(p.Tissues.View) + int(p.Processes.View) + int(p.Timeline.View) + int(p.People.View) + int(p.Plates.View) + int(p.Laboratory.View)
}

// FR-006: a bookmark of what is no longer there and one of a page there never was show the page
// their subject opens on.
func TestABookmarkOfNothing(t *testing.T) {
	t.Parallel()
	const far = 99
	for _, p := range []Page{
		{Subject: Body, Body: BodyAt{View: far}}, {Subject: Body, Body: BodyAt{View: OneRegion, Region: "none"}}, {Subject: Body, Body: BodyAt{Layer: -1}},
		{Subject: Systems, Systems: SystemsAt{View: far}}, {Subject: Systems, Systems: SystemsAt{View: OneSystem, System: "none"}}, {Subject: Systems, Systems: SystemsAt{View: OneStructure, Structure: "none"}},
		{Subject: Systems, Systems: SystemsAt{View: PickStructure, Structure: "femur", Place: far}},
		{Subject: Tissues, Tissues: TissuesAt{View: -1}}, {Subject: Tissues, Tissues: TissuesAt{View: OneEntry, Kind: things.Cell, Entry: "none"}},
		{Subject: Processes, Processes: ProcessesAt{View: far}}, {Subject: Processes, Processes: ProcessesAt{View: OneProcess, Process: "none"}},
		{Subject: Timeline, Timeline: TimelineAt{View: far}}, {Subject: Timeline, Timeline: TimelineAt{View: OneMoment, TimesAt: atlas.TimesAt{Moment: "none"}}},
		{Subject: People, People: PeopleAt{View: far}}, {Subject: People, People: PeopleAt{View: OnePerson, Person: "none"}},
		{Subject: Plates, Plates: PlatesAt{View: far}}, {Subject: Plates, Plates: PlatesAt{View: OnePlate, Plate: "none"}},
		{Subject: Laboratory, Laboratory: LaboratoryAt{View: far}}, {Subject: Laboratory, Laboratory: LaboratoryAt{View: OneWay, Way: "none"}}, {Subject: Laboratory, Laboratory: LaboratoryAt{View: OneTerm, Term: "none"}},
	} {
		d := opened(p)
		d.Return(0)
		same(t, "its subject", d.Page().Subject, p.Subject)
		same(t, "its view", view(d.Page()), 0)
		same(t, "its layer", d.Page().Body.Layer, Bones)
	}
	d := opened(Page{Subject: Systems, Systems: SystemsAt{View: SideBySide, Structure: "femur", Beside: [MostBeside]string{"tibia", "none"}}})
	d.Return(0)
	same(t, "those side by side", d.Page().Systems, SystemsAt{View: SideBySide, Structure: "femur", Beside: [MostBeside]string{"tibia"}})
}

// FR-006, FR-086: a kept experiment has its settings; one that is past a limit has those of the
// first start.
func TestAKeptExperiment(t *testing.T) {
	t.Parallel()
	first := opened().Page().Laboratory
	good := first
	good.View, good.Tube.Radius = TubeBench, 40
	d := opened(Page{Subject: Laboratory, Laboratory: good})
	d.Return(0)
	same(t, "a tube of 0.4 mm", d.Page().Laboratory.Tube.Radius, 40)
	bad := LaboratoryAt{Tube: laboratory.TubeSet{Radius: -1}, Lever: laboratory.LeverSet{Arm: -1}, Lens: laboratory.LensSet{Focal: -1}, Diffusion: laboratory.DiffusionSet{Spreads: -1}, Scanner: laboratory.ScannerSet{Echo: -1}}
	for v := TubeBench; v <= ScannerBench; v++ {
		bad.View = v
		d := opened(Page{Subject: Laboratory, Laboratory: bad})
		d.Return(0)
		at := d.Page().Laboratory
		at.View = first.View
		same(t, "settings past a limit", at, first)
	}
}

// FR-009: a page kept or found changes where the reader is in its own subject and nothing that it
// does not show.
func TestWhatStaysWithAnotherPage(t *testing.T) {
	t.Parallel()
	mine := Page{
		Body: BodyAt{Layer: Vessels, Region: "r", Depth: 1}, Systems: SystemsAt{System: "s", Structure: "t", Choice: StructureChoice{Pictured: true}, Beside: [MostBeside]string{"b"}},
		Tissues: TissuesAt{Kind: things.Cell, Entry: "e"}, Timeline: TimelineAt{TimesAt: atlas.TimesAt{Region: "r", Moment: "m"}}, People: PeopleAt{Region: "r", Person: "p"}, Plates: PlatesAt{ByMaker: true, Plate: "p"},
		Laboratory: LaboratoryAt{Way: "w", Term: "t", Tube: laboratory.FirstTube, Lever: laboratory.FirstLever, Lens: laboratory.FirstLens, Diffusion: laboratory.FirstDiffusion, Scanner: laboratory.FirstScanner},
	}
	other := Page{
		Body: BodyAt{Layer: Organs, Back: true, Region: "R", Depth: 2}, Systems: SystemsAt{System: "S", Structure: "T", Choice: StructureChoice{Systems: 1}, Beside: [MostBeside]string{"B"}, Place: 1},
		Tissues: TissuesAt{Kind: things.Part, Pictured: true, Entry: "E"}, Processes: ProcessesAt{Process: "P"}, Timeline: TimelineAt{TimesAt: atlas.TimesAt{Region: "R", Sort: "S", Moment: "M", ByEvent: true}}, People: PeopleAt{Region: "R", Person: "P"}, Plates: PlatesAt{Plate: "P"},
		Laboratory: LaboratoryAt{Way: "W", Term: "T", Tube: laboratory.TubeSet{Radius: 1}, Lever: laboratory.LeverSet{Arm: 1}, Lens: laboratory.LensSet{Focal: 1}, Diffusion: laboratory.DiffusionSet{Spreads: 1}, Scanner: laboratory.ScannerSet{Echo: 1}},
	}
	for what, c := range map[string]struct {
		at     Subject
		view   func(p *Page)
		change func(p *Page)
	}{
		"the whole body": {Body, func(p *Page) { p.Body.View = WholeBody }, func(p *Page) { p.Body.Layer, p.Body.Back = Organs, true }},
		"a region":       {Body, func(p *Page) { p.Body.View = OneRegion }, func(p *Page) { p.Body.Region, p.Body.Depth = "R", 2 }},
		"the origin":     {Body, func(p *Page) { p.Body.View = Origin }, func(*Page) {}},
		"a system":       {Systems, func(p *Page) { p.Systems.View = OneSystem }, func(p *Page) { p.Systems.System = "S" }},
		"a choice":       {Systems, func(p *Page) { p.Systems.View = Choosing }, func(p *Page) { p.Systems.Choice = StructureChoice{Systems: 1} }},
		"a structure":    {Systems, func(p *Page) { p.Systems.View = CutOpen }, func(p *Page) { p.Systems.Structure = "T" }},
		"side by side": {Systems, func(p *Page) { p.Systems.View = SideBySide }, func(p *Page) {
			p.Systems.Structure, p.Systems.Beside, p.Systems.Place = "T", [MostBeside]string{"B"}, 1
		}},
		"a kind":          {Tissues, func(p *Page) { p.Tissues.View = AllOfAKind }, func(p *Page) { p.Tissues.Kind, p.Tissues.Pictured = things.Part, true }},
		"an entry":        {Tissues, func(p *Page) { p.Tissues.View = OneEntry }, func(p *Page) { p.Tissues.Kind, p.Tissues.Entry = things.Part, "E" }},
		"a process":       {Processes, func(p *Page) { p.Processes.View = OneProcess }, func(p *Page) { p.Processes.Process = "P" }},
		"the moments":     {Timeline, func(p *Page) { p.Timeline.View = AllMoments }, func(p *Page) { p.Timeline.Region, p.Timeline.Sort, p.Timeline.ByEvent = "R", "S", true }},
		"a moment":        {Timeline, func(p *Page) { p.Timeline.View = OneMoment }, func(p *Page) { p.Timeline.Moment = "M" }},
		"the people":      {People, func(p *Page) { p.People.View = AllPeople }, func(p *Page) { p.People.Region = "R" }},
		"a person":        {People, func(p *Page) { p.People.View = OnePerson }, func(p *Page) { p.People.Person = "P" }},
		"the plates":      {Plates, func(p *Page) { p.Plates.View = AllPlates }, func(p *Page) { p.Plates.ByMaker = false }},
		"a plate":         {Plates, func(p *Page) { p.Plates.View = OnePlate }, func(p *Page) { p.Plates.Plate = "P" }},
		"a tube":          {Laboratory, func(p *Page) { p.Laboratory.View = TubeBench }, func(p *Page) { p.Laboratory.Tube = laboratory.TubeSet{Radius: 1} }},
		"a lever":         {Laboratory, func(p *Page) { p.Laboratory.View = LeverBench }, func(p *Page) { p.Laboratory.Lever = laboratory.LeverSet{Arm: 1} }},
		"a lens":          {Laboratory, func(p *Page) { p.Laboratory.View = LensBench }, func(p *Page) { p.Laboratory.Lens = laboratory.LensSet{Focal: 1} }},
		"a sheet":         {Laboratory, func(p *Page) { p.Laboratory.View = SheetBench }, func(p *Page) { p.Laboratory.Diffusion = laboratory.DiffusionSet{Spreads: 1} }},
		"a scanner":       {Laboratory, func(p *Page) { p.Laboratory.View = ScannerBench }, func(p *Page) { p.Laboratory.Scanner = laboratory.ScannerSet{Echo: 1} }},
		"a way of seeing": {Laboratory, func(p *Page) { p.Laboratory.View = OneWay }, func(p *Page) { p.Laboratory.Way = "W" }},
		"a term":          {Laboratory, func(p *Page) { p.Laboratory.View = OneTerm }, func(p *Page) { p.Laboratory.Term = "T" }},
		"the chart":       {Laboratory, func(p *Page) { p.Laboratory.View = HounsfieldChart }, func(*Page) {}},
	} {
		from, want := other.At(c.at), mine.At(c.at)
		c.view(&from)
		c.view(&want)
		c.change(&want)
		same(t, what, mine.With(from), want)
	}
}

// FR-009: a page that is led to has no settings of its own, so those of an experiment stay.
func TestTheSettingsStay(t *testing.T) {
	t.Parallel()
	mine := opened(Page{Subject: Laboratory, Laboratory: LaboratoryAt{View: TubeBench, Tube: laboratory.TubeSet{Radius: 40, Length: 500, Viscosity: 40, Pressure: 1000}}})
	mine.Return(0)
	mine.Contents()
	mine.See(things.Ref{Kind: things.Experiment, ID: laboratory.TubeID})
	same(t, "a tube of 0.4 mm", mine.Page().Laboratory.Tube.Radius, 40)
	mine.Contents()
	mine.ShowTile(len(Subjects) - 1)
	same(t, "the list of them", mine.Page().Laboratory.View, AllExperiments)
	same(t, "and still", mine.Page().Laboratory.Tube.Radius, 40)
}

// FR-006: a kept cell is shown again under its own kind.
func TestAKeptCell(t *testing.T) {
	t.Parallel()
	d := opened(Page{Subject: Tissues, Tissues: TissuesAt{View: OneEntry, Entry: "red-blood-cell"}})
	d.Return(0)
	same(t, "its title", d.Head().Title, "Red blood cell")
}
