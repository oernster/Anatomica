package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"anatomica/internal/application"
	"anatomica/internal/ui/paint"
)

func (p drawn) Processes(h worded.Head, of application.ProcessesPage) atlas.Drawn {
	return p.Said(p.Painter.Processes(h, of), "processes: %d groups", len(of.Groups))
}

func (p drawn) ProcessList(h worded.Head, of application.ProcessesListed, page int) atlas.Drawn {
	return p.Said(p.Painter.ProcessList(h, of, page), "processes: %s, page %d", h.Title, page)
}

func (p drawn) Process(h worded.Head, of application.ProcessPage, article bool, says string) atlas.Drawn {
	return p.Said(p.Painter.Process(h, of, article, says), "processes: %s in %d stages", h.Title, len(of.Stages))
}

func (p drawn) Senses(h worded.Head, more string, of []application.SenseCard, all int) atlas.Drawn {
	return p.Said(p.Painter.Senses(h, more, of, all), "processes: %d senses of %d", len(of), all)
}

// FR-001, FR-008: one of the pages of how the body works opens, turns with the tablet and leads back to the front page.
func TestProcessesOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Processes)
	r.Sees("processes: 11 groups")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("processes: 11 groups")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-060, FR-061: a group opens its list, the list a process, the process what it leads to; the
// heartbeat stands in three stages and leads to where its models come from.
func TestTheWaysOfAProcess(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Processes)
	r.Sees("11 groups")
	r.Does(paint.OpenProcesses, 0)
	r.Sees("processes: All processes, page 0")
	r.Does(atlas.Turn, 1)
	r.Sees("processes: All processes, page 1")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("11 groups")
	r.Does(paint.OpenProcesses, 1)
	r.Sees("processes: ", "page 0")
	r.Does(paint.OpenProcess, 0)
	r.Sees("processes: The heartbeat in 3 stages")
	r.Does(paint.FollowProcess, 1)
	r.Sees("tissues: Cardiac muscle cell")
}

// FR-032: the picture of a model leads to where the bodies come from.
func TestTheHeartbeatLeadsToItsModels(t *testing.T) {
	t.Parallel()
	r := over(t, application.Page{Subject: application.Processes, Processes: application.ProcessesAt{View: application.OneProcess, Process: "the-heartbeat"}})
	r.Sees("The heartbeat")
	r.Does(paint.SeeOrigin, 0)
	r.Sees("body: ")
}

// FR-062: seeing leads to its process, its organ and its cell; the page to the list of all the
// senses and to the system of the eye and the ear.
func TestTheWaysOfTheSenses(t *testing.T) {
	t.Parallel()
	senses := application.Page{Subject: application.Processes, Processes: application.ProcessesAt{View: application.TheSenses}}
	for at, sees := range []string{"processes: Visual perception", "structure: ", "tissues: Rod cell"} {
		r := over(t, senses)
		r.Sees("processes: 6 senses of 20")
		r.Does(paint.FollowSense, at)
		r.Sees(sees)
	}
	r := over(t, senses)
	r.Sees("6 senses")
	r.Does(paint.ListSenses, 0)
	r.Sees("processes: ", "page 0")
	r = over(t, senses)
	r.Sees("6 senses")
	r.Does(paint.SeeEyeAndEar, 0)
	r.Sees("system: Eye and ear")
}
