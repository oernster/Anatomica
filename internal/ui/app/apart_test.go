package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/atlas"

	"anatomica/internal/application"
	"anatomica/internal/ui/layout"
	"anatomica/internal/ui/paint"
	"anatomica/testkit"
)

// plate is the page of one; hunter is one that is kept apart.
func plate(id string) application.Page {
	return application.Page{Subject: application.Plates, Plates: application.PlatesAt{View: application.OnePlate, Plate: id}}
}

const hunter = "hunter"

// FR-011, FR-012: a plate kept apart shows its name and one button; asked for, it shows this one or
// all of them; About these figures puts them apart again.
func TestAPlateKeptApart(t *testing.T) {
	t.Parallel()
	r := over(t, plate(hunter))
	r.Sees("hidden", "asks false")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("hidden", "asks false")
	r.Screen.Turn(t, surface.Portrait)
	r.Sees("hidden", "asks false")
	r.Does(paint.ShowIt, 0)
	r.Sees("hidden", "asks true")
	r.Does(paint.ShowOne, 0)
	r.Sees("plates: ")
	r.Menu(atlas.MenuFigures)
	r.Sees("choices " + worded.FiguresName)
	again := layout.Portrait.ChoiceButtons(2)[1]
	r.Screen.TapIn(again)
	r.Sees("menu")
	r.Screen.TapIn(layout.Portrait.Menu[atlas.MenuBack])
	r.Sees("hidden", "asks false")
	r.Does(paint.ShowIt, 0)
	r.Sees("hidden", "asks true")
	r.Does(paint.ShowAll, 0)
	r.Sees("plates: ")
	if !r.own.Choices.State.ShowsAll {
		t.Error("the choice is not kept")
	}
	r.Menu(atlas.MenuFigures)
	r.Sees("choices " + worded.FiguresName)
	r.Screen.TapIn(layout.Portrait.ChoiceButtons(2)[0])
	r.Sees("licence " + worded.FiguresName)
}

// FR-012: the question leaves with its page: it is not asked before "Show it" is tapped again.
func TestTheQuestionLeaves(t *testing.T) {
	t.Parallel()
	r := over(t, plate(hunter))
	r.Sees("hidden", "asks false")
	r.Does(paint.ShowIt, 0)
	r.Sees("hidden", "asks true")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
	r.Does(atlas.Go, atlas.NavBookmarks)
	r.Sees("bookmarks 1")
	r.Does(atlas.Bookmark, 0)
	r.Sees("hidden", "asks false")
}

// FR-013: the first start says what the app is not for until it is read; no later one does.
func TestTheFirstStart(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.own.Choices.State = application.Choice{}
	r.start()
	r.Sees("notice")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("notice")
	r.Does(paint.Understood, 0)
	r.Sees("front")
	if !r.own.Choices.State.Told {
		t.Error("it is not kept that it was read")
	}
}

// FR-032, FR-037, FR-080: the ways to the pages about no one thing.
func TestTheSharedWays(t *testing.T) {
	t.Parallel()
	for act, of := range map[atlas.Act]struct {
		from       application.Subject
		here, sees string
	}{paint.SeeRegions: {application.Systems, "systems: ", "body: "}, paint.SeeTissues: {application.Tissues, "tissues: ", "tissues: "}, paint.SeeWays: {application.Laboratory, "laboratory: ", "seeing: "}} {
		r := opened(t, of.from)
		r.Sees(of.here)
		r.Does(act, 0)
		r.Sees(of.sees)
	}
	own := testkit.NewOwn()
	a := &pages{desk: application.Open(testkit.Sources(), own.Kept(), &commonkit.Kept[worded.State[application.Page]]{}, &commonkit.Notebooks[string]{}, &commonkit.Log{})}
	a.tap(paint.SeeOrigin)
	if at := a.desk.Page(); at.Subject != application.Body || at.Body.View != application.Origin {
		t.Errorf("it is %v", at)
	}
}
