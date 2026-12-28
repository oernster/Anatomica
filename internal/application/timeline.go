package application

import (
	"fmt"
	"slices"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/text"

	"anatomica/internal/domain/history"
	"anatomica/internal/domain/things"
)

// TimelineView is a page of this subject. What is kept has its number, so a new one goes at the
// end.
type TimelineView int

const (
	AllMoments TimelineView = iota
	OneMoment
	timelineViews
)

// TimelineAt is where the reader is in the past: Moment is the ID of a moment. BySort is what a bookmark
// of an earlier version calls ByEvent.
type TimelineAt struct {
	View TimelineView
	atlas.TimesAt
	BySort bool `json:",omitempty"`
}

func (at TimelineAt) shown() things.Ref {
	if at.View == OneMoment {
		return things.Ref{Kind: things.Moment, ID: at.Moment}
	}
	return things.Ref{}
}

func (at TimelineAt) with(from TimelineAt) TimelineAt {
	if at.View = from.View; at.View == OneMoment {
		at.Moment = from.Moment
	} else {
		at.Region, at.Sort, at.ByEvent = from.Region, from.Sort, from.ByEvent
	}
	return at
}

// timelineTopic is the desk as this subject uses it.
type timelineTopic struct{ ofSubject }

func (t timelineTopic) Basis() string { return sourced }

func (t timelineTopic) Credits() string {
	if m := t.moment(); m != nil {
		if t.isApart(things.Ref{Kind: things.Moment, ID: m.ID}) {
			return t.wordsFrom("")
		}
		return t.wordsFrom("") + t.besideCredit(m)
	}
	return "Dates and words: Wikipedia, CC BY-SA 4.0. Each moment names its own source."
}

func (t timelineTopic) Mend(p *Page) {
	at := &p.Timeline
	if at.View < 0 || at.View >= timelineViews || at.View == OneMoment && t.Desk.Moments.One(at.Moment) == nil {
		at.View = AllMoments
	}
	at.ByEvent, at.BySort = at.ByEvent || at.BySort, false
	t.past().Mend(&at.TimesAt)
}

func (t timelineTopic) Enter() { t.page.Timeline.View = AllMoments }
func (t timelineTopic) Lead()  { t.Enter() }

// Step goes round the moments listed; round all of them from one that is not among those.
func (t timelineTopic) Step(n int) {
	if t.moment() != nil {
		t.past().Step(&t.page.Timeline.TimesAt, n)
	}
}

// Called names what is chosen in a bookmark of the list.
func (t timelineTopic) Called() string {
	if chosen := t.page.Timeline.Chosen(); t.one() == nil && chosen != "" {
		return t.of.String() + ": " + chosen
	}
	return t.Heading()
}

func (t timelineTopic) Behind() (heading string, words []string) {
	return t.behind(t.told(), "Each date is as its source writes it. On the line a moment stands at one year: that of its date or one within the age its date names. "+atlas.AboutTheDots+" The list is what was found in the sources and not the whole history: most of it is of Europe for that reason.", wholeSentences)
}

// all holds of everything.
func all[T any](*T) bool { return true }

// stepped is what stands n from one in the list it is among, round its ends; in every where the
// list has it not.
func stepped[T any](listed, every []*T, one *T, n int) *T {
	if !slices.Contains(listed, one) {
		listed = every
	}
	return listed[(slices.Index(listed, one)+n+len(listed))%len(listed)]
}

// moment is the one its page shows; nil on the list.
func (d *Desk) moment() *history.Moment {
	if d.page.Timeline.View != OneMoment {
		return nil
	}
	return d.Moments.One(d.page.Timeline.Moment)
}

// past is every moment with the lines of time it may stand on.
func (d *Desk) past() atlas.Past[history.Moment] {
	return atlas.Past[history.Moment]{
		Of: d.Moments.List, Regions: history.Regions, Sorts: history.Sorts,
		On: func(m *history.Moment) ([]string, string) { return []string{m.Region}, m.Sort },
	}
}

// StayAt keeps the list at the moment in place i of them all when its lines change.
func (d *Desk) StayAt(i int) { d.past().StayAt(&d.page.Timeline.TimesAt, i) }

// LayOut lists every moment, with a line of time for each sort of event or for each part of the
// world (FR-065).
func (d *Desk) LayOut(byEvent bool) { d.page.Timeline.LayOut(byEvent) }

// ChooseLine lists the moments of the line of time in place i; all of them again where it was the
// one chosen (FR-066).
func (d *Desk) ChooseLine(i int) { d.past().Choose(&d.page.Timeline.TimesAt, i) }

// SeeMomentAt shows the moment in place i of them all.
func (d *Desk) SeeMomentAt(i int) {
	d.See(things.Ref{Kind: things.Moment, ID: d.Moments.All()[i].ID})
}

// pace gives the last centuries, of which more is told, more of the line; it is that of the drawings.
var pace = dates.Pace{{From: -2000, To: 1000, Step: 1000, Share: 20}, {From: 1000, To: 1500, Step: 100, Share: 16}, {From: 1500, To: 1800, Step: 50, Share: 28}, {From: 1800, To: 2020, Step: 20, Share: 36}}

// ApartInAList stands in the place of what a list may not say yet of something kept apart.
const ApartInAList = "kept apart"

// TimelinePage is the list of the moments under their lines of time. Note says why most are of one
// part of the world (FR-066).
type TimelinePage struct {
	atlas.Times
	BySort bool
	Note   string
}

// TheTimeline is the list as it is chosen (FR-065).
func (d *Desk) TheTimeline() TimelinePage {
	at := d.page.Timeline.TimesAt
	return TimelinePage{Times: d.past().Times(at, pace, text.Capital, d.toldOf), BySort: at.ByEvent, Note: d.whyThere()}
}

// toldOf is a moment as a list has it.
func (d *Desk) toldOf(m *history.Moment) atlas.Happened {
	return atlas.Happened{Year: m.Year, Date: m.Date, Sort: m.Sort, Label: m.Label, Place: d.underLabel(m)}
}

// underLabel is where a moment was as far as a sentence says, else who had a part in it. A place
// that only repeats the part of the world is none.
func (d *Desk) underLabel(m *history.Moment) string {
	if !d.Shows(m.Apart, keyOf(things.Ref{Kind: things.Moment, ID: m.ID})) {
		return ApartInAList
	}
	if m.Place != "" && m.Place != m.Region {
		return m.Place
	}
	var names []string
	for _, id := range m.People {
		names = append(names, d.People.One(id).Name)
	}
	return atlas.InARow(names)
}

// whyThere counts the moments of the part of the world that has the most and of all.
func (d *Desk) whyThere() string {
	most := slices.MaxFunc(history.Regions, func(a, b string) int { return len(d.Moments.In(a)) - len(d.Moments.In(b)) })
	return fmt.Sprintf("%d of the %d moments are in %s because of what the sources hold; this is not the whole history.", len(d.Moments.In(most)), len(d.Moments.All()), most)
}
