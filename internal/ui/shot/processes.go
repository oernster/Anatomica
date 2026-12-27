package shot

import (
	"anatomica/internal/application"
	"anatomica/internal/domain/things"
	"anatomica/internal/ui/paint"
)

// processesShots are the pages of how the body works.
func processesShots(add adds, p *paint.Painter, d *application.Desk) {
	d.Show(application.Processes)
	add("processes", p.Processes(d.Head(), d.TheProcesses()))
	d.ListProcesses(0)
	add("process-list", p.ProcessList(d.Head(), d.TheProcessList(), 0))
	for _, of := range [][2]string{{"heartbeat", "the-heartbeat"}, {"process", "osmosis"}} {
		d.See(things.Ref{Kind: things.Process, ID: of[1]})
		add(of[0], p.Process(d.Head(), d.TheProcess(), d.Article() != "", ""))
	}
	d.SeeSenses()
	add("senses", p.Senses(d.Head(), d.MoreSenses(), d.EverySense(), d.HowManySenses()))
}
