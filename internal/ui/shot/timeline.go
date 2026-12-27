package shot

import (
	"remarkablepro-common/ui/atlas/loop"

	"anatomica/internal/application"
	"anatomica/internal/domain/things"
	"anatomica/internal/ui/paint"
)

// timelineShots are the pages of the moments: the list about the book of William Harvey, that book
// and the list by the sorts of event.
func timelineShots(add adds, p *paint.Painter, d *application.Desk) {
	d.See(things.Ref{Kind: things.Moment, ID: "harvey-the-blood-goes-round"})
	add("moment", p.Moment(d.Head(), d.TheMoment(), ""))
	d.First()
	add("timeline", p.Timeline(d.Head(), d.TheTimeline(), loop.LastLookedAt))
	d.LayOut(true)
	add("timeline-sorts", p.Timeline(d.Head(), d.TheTimeline(), loop.LastLookedAt))
}
