package application

import (
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/dates"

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

// TimelineAt is where the reader is in the past. Region and Sort are the part of the world and the
// sort of event chosen, empty for all; Moment is the ID of the one last looked at. BySort says that
// the lines of time are those of the sorts and not of the parts of the world; only one of the two
// is chosen at a time.
type TimelineAt struct {
	View                 TimelineView
	Region, Sort, Moment string
	BySort               bool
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
		at.Region, at.Sort, at.BySort = from.Region, from.Sort, from.BySort
	}
	return at
}

// lines are the names of the lines of time, lineOf that of the one a moment stands on.
func (at TimelineAt) lines() []string {
	if at.BySort {
		return history.Sorts
	}
	return history.Regions
}

func (at TimelineAt) lineOf(m *history.Moment) string {
	if at.BySort {
		return m.Sort
	}
	return m.Region
}

// chosen is the line of time chosen; empty for none.
func (at TimelineAt) chosen() string {
	if at.BySort {
		return at.Sort
	}
	return at.Region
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
	if at.BySort || !slices.Contains(history.Regions, at.Region) {
		at.Region = ""
	}
	if !at.BySort || !slices.Contains(history.Sorts, at.Sort) {
		at.Sort = ""
	}
}

func (t timelineTopic) Enter() { t.page.Timeline.View = AllMoments }
func (t timelineTopic) Lead()  { t.Enter() }

// Step goes round the moments listed; round all of them from one that is not among those.
func (t timelineTopic) Step(n int) {
	if m := t.moment(); m != nil {
		t.page.Timeline.Moment = stepped(t.momentsListed(), t.Desk.Moments.Where(all), m, n).ID
	}
}

// Called names what is chosen in a bookmark of the list.
func (t timelineTopic) Called() string {
	if chosen := t.page.Timeline.chosen(); t.one() == nil && chosen != "" {
		return t.of.String() + ": " + chosen
	}
	return t.Heading()
}

func (t timelineTopic) Behind() (heading string, words []string) {
	return t.behind(t.told(), "Each date is as its source writes it. On the line a moment stands at one year: that of its date or one within the age its date names. The list is what was found in the sources and not the whole history: most of it is of Europe for that reason.", wholeSentences)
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

// momentsListed are those on the line chosen, in their order; all of them for none.
func (d *Desk) momentsListed() []*history.Moment {
	at := d.page.Timeline
	return d.Moments.Where(func(m *history.Moment) bool { return at.chosen() == "" || at.lineOf(m) == at.chosen() })
}

// LayOut has a line of time for each sort of event or for each part of the world and lists every
// moment (FR-065).
func (d *Desk) LayOut(bySort bool) {
	at := &d.page.Timeline
	at.BySort, at.Region, at.Sort = bySort, "", ""
}

// ChooseLine lists the moments of the line of time in place i; all of them again where it was the
// one chosen (FR-066).
func (d *Desk) ChooseLine(i int) {
	at := &d.page.Timeline
	name := at.lines()[i]
	if name == at.chosen() {
		name = ""
	}
	if at.BySort {
		at.Sort = name
	} else {
		at.Region = name
	}
}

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
	at := d.page.Timeline
	of := TimelinePage{BySort: at.BySort, Note: d.whyThere(), Times: atlas.Times{Pace: pace}}
	names := at.lines()
	for _, name := range names {
		line := atlas.TimeLine{Name: strings.ToUpper(name[:1]) + name[1:], On: name == at.chosen()}
		for _, m := range d.Moments.All() {
			if at.lineOf(&m) == name {
				line.Years = append(line.Years, m.Year)
			}
		}
		of.Pace = of.Pace.Holding(line.Years)
		of.Lines = append(of.Lines, line)
	}
	for i, m := range d.momentsListed() {
		if m.ID == at.Moment {
			of.Chosen = i
		}
		of.Rows = append(of.Rows, atlas.Happened{
			At: d.Moments.Place(m.ID), Line: slices.Index(names, at.lineOf(m)), Year: m.Year, Date: m.Date, Sort: m.Sort, Label: m.Label, Place: d.underLabel(m),
		})
	}
	return of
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
