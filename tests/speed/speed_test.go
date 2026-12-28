// Package speed times the pages; it holds no checks (TESTING.md says how to run
// it on the tablet).
package speed

import (
	"fmt"
	"image"
	"log"
	"testing"

	"remarkablepro-common/infrastructure/qtfb"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"anatomica/internal/application"
	"anatomica/internal/domain/things"
	"anatomica/internal/infrastructure/packed"
	"anatomica/internal/ui/layout"
	"anatomica/internal/ui/paint"
	"anatomica/internal/ui/shot"
	"anatomica/testkit"
)

// page is one screen: how it is come to and how it is drawn.
type page struct {
	name string
	to   func()
	draw func(*paint.Painter) atlas.Drawn
}

var (
	pictures = atlas.Pictures{Read: packed.Picture, Log: log.Default()}
	models   = paint.Models{Read: packed.View, Log: log.Default()}
)

// The things whose own pages are timed.
var (
	redCell   = things.Ref{Kind: things.Cell, ID: "red-blood-cell"}
	heartbeat = things.Ref{Kind: things.Process, ID: "the-heartbeat"}
)

// afresh is p with every picture still to be read.
func afresh(p *paint.Painter) *paint.Painter { return p.Showing(pictures, models) }

// NFR-SPEED-001: from a tap to the frame handed to AppLoad.
func BenchmarkPages(b *testing.B) {
	fonts, err := canvas.NewFonts()
	if err != nil {
		b.Fatal(err)
	}
	d := application.Open(testkit.Sources(), shot.Sample(), shots.Nowhere[application.Page]{}, &shots.Notebooks{}, log.Default())
	pages := []page{
		{"front", func() {}, func(p *paint.Painter) atlas.Drawn { return p.Front(d.TheFront()) }},
		{"front, the first time", func() {}, func(p *paint.Painter) atlas.Drawn { return afresh(p).Front(d.TheFront()) }},
		{"body", func() { d.Show(application.Body) }, func(p *paint.Painter) atlas.Drawn { return p.Body(d.Head(), d.TheBody()) }},
		{"body, the organs", func() { d.Show(application.Body); d.ShowLayer(application.Organs) }, func(p *paint.Painter) atlas.Drawn { return p.Body(d.Head(), d.TheBody()) }},
		{"body, the first time", func() { d.Show(application.Body) }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Body(d.Head(), d.TheBody()) }},
		{"body, its list", func() { d.Show(application.Body) }, func(p *paint.Painter) atlas.Drawn { return p.BodyList(d.Head(), d.ListBody(), 0) }},
		{"a region", func() { d.See(things.Ref{Kind: things.Region, ID: "thorax"}) }, func(p *paint.Painter) atlas.Drawn { return p.Region(d.Head(), d.TheRegion()) }},
		{"a region, the first time", func() { d.See(things.Ref{Kind: things.Region, ID: "back"}) }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Region(d.Head(), d.TheRegion()) }},
		{"where the bodies are from", d.SeeOrigin, func(p *paint.Painter) atlas.Drawn { return p.Origin(d.Head(), d.TheOrigin()) }},
		{"a question", d.SeeQuiz, func(p *paint.Painter) atlas.Drawn { return p.Quiz(d.Head(), d.TheQuiz()) }},
		{"a question, the first time", d.SeeQuiz, func(p *paint.Painter) atlas.Drawn { return afresh(p).Quiz(d.Head(), d.TheQuiz()) }},
		{"its answer", func() { d.SeeQuiz(); d.ShowAsked() }, func(p *paint.Painter) atlas.Drawn { return p.Quiz(d.Head(), d.TheQuiz()) }},
		{"systems", func() { d.Show(application.Systems) }, func(p *paint.Painter) atlas.Drawn { return p.Systems(d.Head(), d.TheSystems()) }},
		{"tissues", func() { d.Show(application.Tissues) }, func(p *paint.Painter) atlas.Drawn { return p.Tissues(d.Head(), d.TheTissues()) }},
		{"processes", func() { d.Show(application.Processes) }, func(p *paint.Painter) atlas.Drawn { return p.Processes(d.Head(), d.TheProcesses()) }},
		{"cells", func() { d.SeeSize(1) }, func(p *paint.Painter) atlas.Drawn { return p.Entries(d.Head(), d.TheEntries(), 0) }},
		{"cells with a photograph", func() { d.SeeSize(1); d.TurnPictured() }, func(p *paint.Painter) atlas.Drawn { return p.Entries(d.Head(), d.TheEntries(), 0) }},
		{"a cell", func() { d.See(redCell) }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Entry(d.Head(), d.TheEntry(), nil, true, "") }},
		{"a cell, closer", d.SeeCloser, func(p *paint.Painter) atlas.Drawn { return afresh(p).Closer(d.Head(), *d.TheEntry().Photo) }},
		{"two cells", func() { d.PickEntryBeside(); d.SeeEntry(0) }, func(p *paint.Painter) atlas.Drawn { return p.SideBySide(d.Head(), d.SideBySide()) }},
		{"the scale, the first time", d.SeeTissues, func(p *paint.Painter) atlas.Drawn { return afresh(p).Tissues(d.Head(), d.TheTissues()) }},
		{"all processes", func() { d.Show(application.Processes); d.ListProcesses(0) }, func(p *paint.Painter) atlas.Drawn { return p.ProcessList(d.Head(), d.TheProcessList(), 0) }},
		{"the heartbeat", func() { d.See(heartbeat) }, func(p *paint.Painter) atlas.Drawn { return p.Process(d.Head(), d.TheProcess(), true, "") }},
		{"the senses, the first time", d.SeeSenses, func(p *paint.Painter) atlas.Drawn {
			return afresh(p).Senses(d.Head(), d.MoreSenses(), d.EverySense(), d.HowManySenses())
		}},
		{"timeline", func() { d.Show(application.Timeline) }, func(p *paint.Painter) atlas.Drawn { return p.Timeline(d.Head(), d.TheTimeline(), 0) }},
		{"people", func() { d.Show(application.People) }, func(p *paint.Painter) atlas.Drawn { return p.People(d.Head(), d.ThePeople(), 0) }},
		{"plates", func() { d.Show(application.Plates) }, func(p *paint.Painter) atlas.Drawn { return p.Plates(d.Head(), d.ThePlates(), 1) }},
		{"people, the first time", func() { d.Show(application.People) }, func(p *paint.Painter) atlas.Drawn { return afresh(p).People(d.Head(), d.ThePeople(), 0) }},
		{"plates, the first time", func() { d.Show(application.Plates) }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Plates(d.Head(), d.ThePlates(), 1) }},
		{"where they are from", func() { d.Show(application.People) }, func(p *paint.Painter) atlas.Drawn { return p.Homes(d.Head(), d.Homes()) }},
		{"a moment, the first time", func() { d.See(things.Ref{Kind: things.Moment, ID: "harvey-the-blood-goes-round"}) }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Moment(d.Head(), d.TheMoment(), "") }},
		{"a person, the first time", func() { d.See(things.Ref{Kind: things.Person, ID: "vesalius"}) }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Person(d.Head(), d.ThePerson(), "") }},
		{"a plate, the first time", func() { d.See(things.Ref{Kind: things.Plate, ID: "vesalius-muscles"}) }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Plate(d.Head(), d.ThePlate(), "") }},
		{"a part of a plate", func() { d.See(things.Ref{Kind: things.Plate, ID: "vesalius-muscles"}) }, func(p *paint.Painter) atlas.Drawn { return afresh(p).PlateCloser(d.Head(), d.ThePlate(), [2]float64{}) }},
		{"laboratory", func() { d.Show(application.Laboratory) }, func(p *paint.Painter) atlas.Drawn { return p.Laboratory(d.Head(), d.TheLaboratory()) }},
		{"a structure", func() { d.See(things.Ref{Kind: things.Structure, ID: "heart"}) }, func(p *paint.Painter) atlas.Drawn { return p.Structure(d.Head(), d.TheStructure(), "") }},
		{"systems, the first time", func() { d.Show(application.Systems) }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Systems(d.Head(), d.TheSystems()) }},
		{"a system, the first time", func() { d.SeeSystemAt(2) }, func(p *paint.Painter) atlas.Drawn { return afresh(p).System(d.Head(), d.TheSystem(), "") }},
		{"a structure, the first time", func() { d.See(things.Ref{Kind: things.Structure, ID: "biceps-brachii"}) }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Structure(d.Head(), d.TheStructure(), "") }},
		{"a muscle", func() { d.See(things.Ref{Kind: things.Structure, ID: "biceps-brachii"}) }, func(p *paint.Painter) atlas.Drawn { return p.Structure(d.Head(), d.TheStructure(), "") }},
		{"a system", func() { d.SeeSystemAt(2) }, func(p *paint.Painter) atlas.Drawn { return p.System(d.Head(), d.TheSystem(), "") }},
		{"structures, all of them", d.SeeChosenStructures, func(p *paint.Painter) atlas.Drawn { return p.Structures(d.Head(), d.TheStructures(), 0) }},
		{"structures, chosen among", d.StartChoosingStructures, func(p *paint.Painter) atlas.Drawn { return p.ChooseStructures(d.Head(), d.TheStructureChoices()) }},
		{"the heart cut open", func() { d.See(things.Ref{Kind: things.Structure, ID: "heart"}); d.SeeInside() }, func(p *paint.Painter) atlas.Drawn { return p.Inside(d.Head(), d.TheInside()) }},
		{"structures, one to pick", func() { d.See(things.Ref{Kind: things.Structure, ID: "femur"}); d.StartBeside() }, func(p *paint.Painter) atlas.Drawn { return p.PickStructure(d.Head(), d.ThePickBeside(), -1) }},
		{"structures side by side", func() { d.PickedBeside(d.PickPlace("tibia")) }, func(p *paint.Painter) atlas.Drawn {
			return p.CompareStructures(d.Head(), d.TheBeside(application.BesideNothing), application.BesideNothing)
		}},
		{"the words", d.SeeTerms, func(p *paint.Painter) atlas.Drawn { return p.Terms(d.Head(), d.TheTerms(), 0) }},
		{"the ways of seeing", d.SeeWays, func(p *paint.Painter) atlas.Drawn { return p.Seeing(d.Head(), d.TheSeeing()) }},
		{"the X-ray, the first time", func() { d.See(things.Ref{Kind: things.Way, ID: "x-ray"}) }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Method(d.Head(), d.TheWay()) }},
		{"a term", func() { d.See(things.Ref{Kind: things.Term, ID: "proximal-and-distal"}) }, func(p *paint.Painter) atlas.Drawn { return p.Term(d.Head(), d.TheTerm(), "") }},
		{"how bodies differ, the first time", d.SeeHowTheyDiffer, func(p *paint.Painter) atlas.Drawn { return afresh(p).HowTheyDiffer(d.Head(), d.HowTheyDiffer(), 0) }},
		{"heat, its lines close together", func() {
			d.SeeExperiment(application.HeatBench)
			for range 4 {
				d.Change(application.ConductivityKnob, -1)
			}
		}, func(p *paint.Painter) atlas.Drawn { return p.Experiment(d.Head(), d.TheExperiment()) }},
		{"the Hounsfield numbers", d.SeeHounsfield, func(p *paint.Painter) atlas.Drawn { return p.Hounsfield(d.Head(), d.TheHounsfield()) }},
	}
	for _, v := range application.Benches {
		pages = append(pages, page{v.Name(), func() { d.SeeExperiment(v); d.ResetExperiment() }, func(p *paint.Painter) atlas.Drawn { return p.Experiment(d.Head(), d.TheExperiment()) }})
	}
	for _, w := range d.Seeing.All() {
		pages = append(pages, page{w.Name, func() { d.See(things.Ref{Kind: things.Way, ID: w.ID}) }, func(p *paint.Painter) atlas.Drawn { return p.Method(d.Head(), d.TheWay()) }})
	}
	size := image.Pt(layout.Portrait.Width, layout.Portrait.Height)
	surface := make([]byte, qtfb.Bytes(size))
	for _, page := range pages {
		page.to()
		for turn, g := range map[qtfb.Turn]layout.Geometry{qtfb.TurnNone: layout.Portrait, qtfb.TurnLeft: layout.Landscape} {
			p := paint.New(g, fonts, screens.About{}).Showing(pictures, models)
			b.Run(fmt.Sprintf("%s/%s", page.name, g.Layout), func(b *testing.B) {
				for b.Loop() {
					if err := qtfb.Pack(surface, page.draw(p).Frame, size, turn); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}
