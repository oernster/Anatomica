package shot

import (
	"anatomica/internal/application"
	"anatomica/internal/domain/things"
	"anatomica/internal/ui/paint"
)

// apartShots are a plate kept apart, its question and what the first start says.
func apartShots(add adds, p *paint.Painter, d *application.Desk) {
	d.See(things.Ref{Kind: things.Plate, ID: "hunter"})
	of, _ := d.Hidden()
	add("hidden", p.Hidden(d.Head(), of, false))
	add("hidden-asks", p.Hidden(d.Head(), of, true))
	add("notice", p.Notice())
}
