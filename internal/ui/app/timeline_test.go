package app

import (
	"slices"
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"

	"anatomica/internal/application"
	"anatomica/internal/domain/history"
	"anatomica/internal/ui/paint"
)

func (p drawn) Timeline(h worded.Head, of application.TimelinePage, page int) atlas.Drawn {
	return p.Said(p.Painter.Timeline(h, of, page), "timeline: %d listed, by sort %v, page %d", len(of.Rows), of.BySort, page)
}

func (p drawn) Moment(h worded.Head, of application.MomentPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Moment(h, of, says), "moment %s of %s", h.Title, of.Date)
}

// harveys is the page of the moment of Harvey's book.
var harveys = application.Page{Subject: application.Timeline, Timeline: application.TimelineAt{View: application.OneMoment, TimesAt: worded.TimesAt{Moment: "harvey-the-blood-goes-round"}}}

// FR-001, FR-008: one of the pages of the moments opens, turns with the tablet and leads back to the front page.
func TestTimelineOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Timeline)
	r.Sees("timeline: 89 listed", "by sort false")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("timeline: 89 listed")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-065, FR-066: a tap on a line of time lists its moments and another all of them; the buttons lay
// the lines by sort and by place.
func TestTheLinesOfTime(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Timeline)
	r.Sees("timeline: 89 listed")
	africa := slices.Index(history.Regions, "Africa")
	r.Does(paint.ChooseLine, africa)
	r.Sees("timeline: 3 listed")
	r.Does(paint.ChooseLine, africa)
	r.Sees("timeline: 89 listed")
	r.Does(paint.LayBySort, 0)
	r.Sees("timeline: 89 listed", "by sort true")
	r.Does(paint.ChooseLine, slices.Index(history.Sorts, "law"))
	r.Sees("timeline: 10 listed", "by sort true")
	r.Does(paint.LayByPlace, 0)
	r.Sees("timeline: 89 listed", "by sort false")
	r.Does(paint.SeeMoment, 0)
	r.Sees("moment The Edwin Smith Papyrus")
}

// FR-067: the moment of Harvey's book leads to him, to the system, to the plate beside it and to
// what is close to it in time.
func TestTheWaysFromAMoment(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		act  atlas.Act
		at   int
		sees string
	}{
		{paint.MomentWay, 0, "person William Harvey"}, {paint.MomentWay, 1, "system: Cardiovascular system"}, {paint.MomentWay, 2, "plates: one, The tied arm"},
		{paint.MomentNear, 0, "moment The valves of the veins"}, {paint.MomentPicture, 0, "plates: one, The tied arm"}, {atlas.Go, atlas.NavFirst, "timeline: 89 listed"},
	} {
		r := over(t, harveys)
		r.Sees("moment Harvey: the blood goes round", "of 1628")
		r.Does(c.act, c.at)
		r.Sees(c.sees)
	}
}

// FR-066: the list stays at the dates it was turned to when its lines change.
func TestTheDatesStayWhenTheLinesChange(t *testing.T) {
	t.Parallel()
	const europe = 0
	r := opened(t, application.Timeline)
	r.DatesStay(paint.SeeMoment,
		atlaskit.Retimed{Act: paint.LayBySort, All: true, Say: "by sort true"}, atlaskit.Retimed{Act: paint.LayByPlace, All: true, Say: "by sort false"},
		atlaskit.Retimed{Act: paint.ChooseLine, At: europe, Say: "timeline: "}, atlaskit.Retimed{Act: paint.ChooseLine, At: europe, All: true, Say: "timeline: 89 listed"},
	)
}
