package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"

	"anatomica/internal/application"
	"anatomica/internal/domain/things"
	"anatomica/internal/ui/paint"
)

// timelinePainter draws the pages of the moments.
type timelinePainter interface {
	Timeline(h worded.Head, of application.TimelinePage, page int) atlas.Drawn
	Moment(h worded.Head, of application.MomentPage, says string) atlas.Drawn
}

func (a *pages) timeline(p Painter, says string) atlas.Drawn {
	if a.desk.OnAMoment() {
		return p.Moment(a.desk.Head(), a.desk.TheMoment(), says)
	}
	return p.Timeline(a.desk.Head(), a.desk.TheTimeline(), a.view.page)
}

// timelineTap answers a tap on one of them.
func (a *pages) timelineTap(_ Painter, s atlas.Spot, _ image.Point) {
	a.Leave()
	switch s.Act {
	case paint.ChooseLine:
		a.desk.ChooseLine(s.At)
		a.Turn(loop.LastLookedAt)
	case paint.LayByPlace, paint.LayBySort:
		a.desk.LayOut(s.Act == paint.LayBySort)
		a.Turn(loop.LastLookedAt)
	case paint.SeeMoment:
		a.desk.SeeMomentAt(s.At)
	case paint.MomentWay:
		a.desk.TheMoment().Ways[s.At].See()
	case paint.MomentNear:
		a.desk.TheMoment().Near[s.At].See()
	case paint.MomentPicture:
		a.desk.See(things.Ref(a.desk.TheMoment().Beside.Ref))
	}
}
