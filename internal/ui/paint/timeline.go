package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"anatomica/internal/application"
	"anatomica/internal/domain/things"
)

// The acts of the pages of the moments.
const (
	ChooseLine = TimelineActs + iota // the line of time's place
	SeeMoment                        // the moment's place among all
	LayByPlace
	LayBySort
	MomentWay  // the place among what a moment leads to
	MomentNear // the place among the two close to it
	MomentPicture
)

// Timeline draws the lines of time over a page of the list of the moments (FR-065, FR-066).
func (p *Painter) Timeline(h worded.Head, of application.TimelinePage, page int) atlas.Drawn {
	const notePx, step, most = 34, 42, 2
	s, at := p.head(h), p.g.Timeline
	place := s.Times(at.Times, of.Times, page, ChooseLine, SeeMoment)
	s.Para(of.Note, image.Pt(at.Note.X, at.Note.TitleY), at.Note.Room, most, notePx, step)
	s.Turning(place, atlas.Button{Label: "By place", Act: LayByPlace, On: !of.BySort}, atlas.Button{Label: "By sort", Act: LayBySort, On: of.BySort})
	return s.Finish(h)
}

// FirstListed is the place among all the moments of the first on a page of the list.
func (p *Painter) FirstListed(of application.TimelinePage, page int) int {
	return p.g.Timeline.Times.FirstOn(of.Times, page)
}

// Moment draws one moment (FR-067): what stands beside it is a plate or a portrait with its own
// name under it.
func (p *Painter) Moment(h worded.Head, of application.MomentPage, says string) atlas.Drawn {
	s := p.head(h)
	ways := s.leads(application.LeadsTo, leadsOf(of.Ways.Names(), MomentWay))
	from := story{
		caption: of.Beside.Caption, opens: MomentPicture, most: ownSize,
		title: of.Date, marks: of.Marks, facts: of.Facts, told: of.Told,
		blocks: []block{ways, s.leads(application.CloseTo, leadsOf(of.Near.Names(), MomentNear))},
		tight:  []block{ways}, // the arrows lead to those close in time as well
	}
	switch id := of.Beside.ID; of.Beside.Kind {
	case things.Plate:
		from.key = ofAPlate + id
	case things.Person:
		from.key, from.most = ofAPerson+id, enlarged
	}
	p.story(s, p.g.Timeline.Moment, from)
	s.Footed([]atlas.Button{{Label: "Timeline", Act: atlas.Go, At: atlas.NavFirst}}, true, says)
	return s.Finish(h)
}
