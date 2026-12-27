// Package app is the app's own pages as the shared run loop shows them: which
// frame is drawn for what the desk is on and what a tap on one of them does.
package app

import (
	"context"
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"
	"remarkablepro-common/ui/screens"

	"anatomica/internal/application"
	"anatomica/internal/domain/things"
	"anatomica/internal/ui/layout"
	"anatomica/internal/ui/paint"
)

// InternalFault titles the screen that says the app itself failed.
const InternalFault = "Anatomica hit a problem"

// Painter draws the app's frames in one layout.
type Painter interface {
	loop.Painter
	Geometry() layout.Geometry

	Front(of application.FrontPage) atlas.Drawn
	Notice() atlas.Drawn
	Hidden(h worded.Head, of application.HiddenPage, asks bool) atlas.Drawn
	bodyPainter
	systemsPainter
	structurePainter
	tissuesPainter
	processesPainter
	timelinePainter
	peoplePainter
	platesPainter
	laboratoryPainter
	seeingPainter
}

// Deps are the collaborators the composition root hands over.
type Deps struct {
	loop.Tablet
	Desk     *application.Desk
	Painters loop.Painters[Painter]
}

// view is what is showing with all it needs to be drawn again as it was left: the page of a list,
// whether what is kept apart asks how much is to be shown, then what each subject keeps of its own
// beside its pages.
type view struct {
	page      int
	asks      bool
	body      bodyView
	structure structureView
	people    peopleView
	plates    platesView
}

// pages are the app's own.
type pages struct {
	desk     *application.Desk
	painters loop.Painters[Painter]
	view     view
}

// New builds the run loop, opening on the front page (FR-009).
func New(d Deps) *loop.Loop {
	return loop.New(d.Tablet, loop.Atlas{
		Fault: InternalFault, Desk: d.Desk, Pages: &pages{desk: d.Desk, painters: d.Painters},
		Painter: func(l surface.Layout) loop.Painter { return d.Painters.For(l) },
	})
}

// Turn goes to a page of the list showing; Leave back to the desk's own page.
func (a *pages) Turn(page int) { a.view.page = page }
func (a *pages) Leave()        { a.view = view{} }

// Page is what is showing, drawn; says is what came of asking for its article.
func (a *pages) Page(l surface.Layout, says string) atlas.Drawn {
	p := a.painters.For(l)
	if of, hidden := a.desk.Hidden(); hidden && (of.Whole || a.view.asks) {
		return p.Hidden(a.desk.Head(), of, a.view.asks)
	}
	switch a.desk.Page().Subject {
	case application.Body:
		return a.body(p, says)
	case application.Systems:
		if a.desk.OnAStructure() {
			return a.structure(p, says)
		}
		return a.systems(p, says)
	case application.Tissues:
		return a.tissues(p, says)
	case application.Processes:
		return a.processes(p, says)
	case application.Timeline:
		return a.timeline(p, says)
	case application.People:
		return a.people(p, says)
	case application.Plates:
		return a.plates(p, says)
	case application.Laboratory:
		if a.desk.OnSeeing() {
			return a.seeing(p, says)
		}
		return a.laboratory(p, says)
	}
	if a.desk.Unread() {
		return p.Notice()
	}
	return p.Front(a.desk.TheFront())
}

// Tap answers a tap on a page of a subject.
func (a *pages) Tap(l surface.Layout, s atlas.Spot, at image.Point) {
	p := a.painters.For(l)
	switch s.Act.Block() {
	case paint.BodyActs:
		a.bodyTap(p, s, at)
	case paint.SystemsActs:
		a.systemsTap(p, s, at)
	case paint.StructureActs:
		a.structureTap(p, s, at)
	case paint.TissuesActs:
		a.tissuesTap(p, s, at)
	case paint.ProcessesActs:
		a.processesTap(p, s, at)
	case paint.TimelineActs:
		a.timelineTap(p, s, at)
	case paint.PeopleActs:
		a.peopleTap(p, s, at)
	case paint.PlatesActs:
		a.platesTap(p, s, at)
	case paint.LaboratoryActs:
		a.laboratoryTap(p, s, at)
	case paint.SeeingActs:
		a.seeingTap(p, s, at)
	case paint.FrontActs:
		a.tap(s.Act)
	}
}

// tap answers what more than one subject has. Each leaves the page as its list started.
func (a *pages) tap(act atlas.Act) {
	a.view = view{asks: act == paint.ShowIt}
	switch act {
	case paint.SeeDay:
		a.desk.See(things.Ref{Kind: things.Structure, ID: a.desk.TheFront().Day.ID})
	case paint.Understood:
		a.desk.Understood()
	case paint.SeeOrigin:
		a.desk.SeeOrigin()
	case paint.SeeRegions:
		a.desk.SeeRegions()
	case paint.SeeTissues:
		a.desk.SeeTissues()
	case paint.SeeWays:
		a.desk.SeeWays()
	case paint.ShowOne:
		a.desk.ShowOne()
	case paint.ShowAll:
		a.desk.ShowAll()
	}
}

// Figures shows About these figures. Where the reader has chosen to see something that was kept
// apart, it first offers to put everything apart again (FR-012).
func (a *pages) Figures(ctx context.Context, s screens.Session, v story.View) int {
	const again, none = 1, -1
	if a.desk.ShowsSome() {
		c := s.Choose(ctx, worded.FiguresName, []string{application.ApartRead, again: application.ApartAgain}, none)
		if c == again {
			a.desk.KeepApart()
			return screens.Back
		}
		if c < 0 {
			return c
		}
	}
	chose, _ := s.Licence(ctx, v, nil, nil)
	return chose
}
