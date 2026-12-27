package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"anatomica/internal/application"
	"anatomica/internal/ui/paint"
)

// processesPainter draws the pages of how the body works.
type processesPainter interface {
	Processes(h worded.Head, of application.ProcessesPage) atlas.Drawn
	ProcessList(h worded.Head, of application.ProcessesListed, page int) atlas.Drawn
	Process(h worded.Head, of application.ProcessPage, article bool, says string) atlas.Drawn
	Senses(h worded.Head, more string, of []application.SenseCard, all int) atlas.Drawn
}

func (a *pages) processes(p Painter, says string) atlas.Drawn {
	h := a.desk.Head()
	switch a.desk.Page().Processes.View {
	case application.OneProcess:
		return p.Process(h, a.desk.TheProcess(), a.desk.Article() != "", says)
	case application.TheSenses:
		return p.Senses(h, a.desk.MoreSenses(), a.desk.EverySense(), a.desk.HowManySenses())
	case application.ProcessList:
		return p.ProcessList(h, a.desk.TheProcessList(), a.view.page)
	}
	return p.Processes(h, a.desk.TheProcesses())
}

// processesTap answers a tap on one of them.
func (a *pages) processesTap(_ Painter, s atlas.Spot, _ image.Point) {
	a.view = view{}
	switch s.Act {
	case paint.OpenProcesses:
		a.desk.ListProcesses(s.At)
	case paint.OpenProcess:
		a.desk.SeeProcess(s.At)
	case paint.FollowProcess:
		a.desk.FollowProcess(s.At)
	case paint.FollowSense:
		a.desk.FollowSense(s.At)
	case paint.ListSenses:
		a.desk.ListSenses()
	case paint.SeeEyeAndEar:
		a.desk.SeeEyeAndEar()
	}
}
