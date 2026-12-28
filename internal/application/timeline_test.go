package application_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"

	. "anatomica/internal/application"
	"anatomica/internal/domain/history"
	"anatomica/internal/domain/things"
)

func moment(id string) things.Ref { return things.Ref{Kind: things.Moment, ID: id} }

const (
	harveys    = "harvey-the-blood-goes-round"
	herophilus = "herophilus-and-erasistratus-open-human-bodies"
)

// lists reports whether a line of the list is of a moment.
func (d desk) lists(of TimelinePage, id string) bool {
	for _, row := range of.Rows {
		if row.At == d.Moments.Place(id) {
			return true
		}
	}
	return false
}

// FR-065: every moment is listed once in its order, with its date as printed, its sort and a place
// only where a sentence gives one; one with none says who had a part in it.
func TestTheListOfTheMoments(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Timeline)
	of := d.TheTimeline()
	same(t, "how many", len(of.Rows), len(d.Moments.All()))
	for i, m := range d.Moments.All() {
		row := of.Rows[i]
		if row.At != i || row.Date != m.Date || row.Sort != m.Sort || row.Label != m.Label || of.Lines[row.Line].Name == "" {
			t.Errorf("%s is listed as %+v", m.ID, row)
		}
		if i > 0 && m.Year < d.Moments.All()[i-1].Year {
			t.Errorf("%s is out of its order", m.ID)
		}
		if row.Place != "" && row.Place != m.Place && row.Place != ApartInAList && len(m.People) == 0 {
			t.Errorf("%s was in %s, which no source says", m.ID, row.Place)
		}
	}
	same(t, "a date in words", of.Rows[d.Moments.Place(herophilus)].Date, "the early part of the third century BC")
	same(t, "before the choice", of.Rows[d.Moments.Place(herophilus)].Place, ApartInAList)
	same(t, "one with no place", of.Rows[d.Moments.Place("mondino-opens-a-body-before-the-public")].Place, ApartInAList)
	d.ShowAll()
	of = d.TheTimeline()
	same(t, "after it", of.Rows[d.Moments.Place(herophilus)].Place, "Alexandria, Egypt")
	same(t, "who instead of where", of.Rows[d.Moments.Place("mondino-opens-a-body-before-the-public")].Place, "Mondino de Luzzi")
}

// FR-065, FR-066: a tap on a line lists its moments and another all of them again; the lines are
// those of the parts of the world or of the sorts and never both.
func TestChoosingALineOfTime(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Timeline)
	for _, bySort := range []bool{false, true} {
		d.LayOut(bySort)
		lines := history.Regions
		if bySort {
			lines = history.Sorts
		}
		listed := 0
		for i, name := range lines {
			d.ChooseLine(i)
			of := d.TheTimeline()
			listed += len(of.Rows)
			same(t, "it is on", of.Lines[i].On, true)
			same(t, name, strings.EqualFold(of.Lines[i].Name, name), true)
			same(t, name+": what is listed", len(of.Rows), len(of.Lines[i].Years))
			for _, row := range of.Rows {
				same(t, "its line", row.Line, i)
			}
		}
		same(t, "every moment has one line", listed, len(d.Moments.All()))
		d.ChooseLine(len(lines) - 1)
		same(t, "all of them again", len(d.TheTimeline().Rows), len(d.Moments.All()))
	}
	d.ChooseLine(slices.Index(history.Sorts, "law"))
	d.LayOut(false)
	same(t, "a sort chosen does not stay with the places", d.Page().Timeline, TimelineAt{})
	d.ChooseLine(0)
	d.Keep()
	rows, _ := d.Bookmarks()
	same(t, "a list by its line", rows[0].Name, "Timeline: Europe")
}

// FR-066: how many of the moments are in Europe is counted and said with why.
func TestWhyMostAreInEurope(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Timeline)
	in := 0
	for _, m := range d.Moments.All() {
		if m.Region == "Europe" {
			in++
		}
	}
	want := fmt.Sprintf("%d of the %d moments are in Europe because of what the sources hold; this is not the whole history.", in, len(d.Moments.All()))
	same(t, "the note", d.TheTimeline().Note, want)
	same(t, "the numbers of the requirement", strings.HasPrefix(want, "60 of the 89 "), true)
}

// FR-065: every moment stands on the scale, which has the same step from end to end of a part.
func TestTheScaleOfTheYears(t *testing.T) {
	t.Parallel()
	d := opened()
	pace := d.TheTimeline().Pace
	for _, m := range d.Moments.All() {
		if m.Year < pace[0].From || m.Year > pace[len(pace)-1].To {
			t.Errorf("%s has no place on the scale", m.ID)
		}
	}
}

// FR-067: Harvey's book leads to Harvey, to the circulatory system and to the plate of the tied
// arm, which stands beside its words under its own name.
func TestTheMomentOfHarvey(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeMomentAt(d.Moments.Place(harveys))
	same(t, "its page", d.OnAMoment(), true)
	of := d.TheMoment()
	same(t, "its date", of.Date, "1628")
	same(t, "its place", of.Facts[1].Value, "Frankfurt, Germany")
	same(t, "it leads to", strings.Join(of.Ways.Names(), "; "), "William Harvey; Cardiovascular system; The tied arm")
	same(t, "beside it", of.Beside.Ref, things.Ref{Kind: things.Plate, ID: "harvey"})
	same(t, "the plate's own words", strings.HasPrefix(of.Beside.Caption, "Plate: Four steps of an experiment") && strings.HasSuffix(of.Beside.Caption, "William Harvey, 1628."), true)
	same(t, "before it", of.Near[0].Name, "1603: The valves of the veins")
	same(t, "the credit of both", strings.Contains(d.Head().Credit, "Wikipedia") && strings.Contains(d.Head().Credit, "Plate: "), true)
	of.Near[0].See()
	same(t, "the way there", d.Page().Timeline.Moment, "the-valves-of-the-veins")
	of.Ways[0].See()
	same(t, "the way to a person", d.Page().People.Person, "harvey")
}

// FR-005, FR-067: every moment has its words with a source for each. It says of a place that no
// sentence gives that it is not known. The first has none before it and the last none after it.
func TestEveryMoment(t *testing.T) {
	t.Parallel()
	d := opened()
	all := d.Moments.All()
	for i, m := range all {
		d.See(moment(m.ID))
		of := d.TheMoment()
		sourced(t, m.ID, of.Told)
		same(t, m.ID+"'s place", of.Facts[1].Value == NotKnown, m.Place == "")
		same(t, "found to be wrong", slices.Contains(of.Marks, Mistaken), m.Error)
		near := 2
		if i == 0 || i == len(all)-1 {
			near = 1
		}
		same(t, "those close to it", len(of.Near), near)
		if of.Beside.Kind == things.Plate {
			same(t, m.ID+" shows a plate kept apart", d.Plates.One(of.Beside.ID).Apart, false)
		}
		same(t, "a picture has its name under it", of.Beside.Caption != "", of.Beside.Kind != "")
	}
}

// sourced holds passages to have words and a source each.
func sourced(t *testing.T, what string, of []Passage) {
	t.Helper()
	if len(of) == 0 {
		t.Errorf("%s has no words", what)
	}
	for _, p := range of {
		if p.Words == "" || !strings.HasPrefix(p.From, "From ") {
			t.Errorf("%s says %q from %q", what, p.Words, p.From)
		}
	}
}

// FR-068: every moment that the sources do not settle says so; its words tell what else is
// said; no other moment says it.
func TestWhatIsNotSettled(t *testing.T) {
	t.Parallel()
	tells := map[string][]string{
		"alcmaeon-and-the-brain": {"520", "there is no evidence"}, herophilus: {"third century BC", "disputed by many historians"},
		"the-inner-canon-of-the-yellow-emperor": {"first century BCE", "far later than most scholars would have dated it"},
		"charaka-on-the-body":                   {"4th century BCE to the 2nd century CE", "between 100 BCE and 200 CE"},
		"sushruta-counts-three-hundred-bones":   {"4th or 5th century CE", "three hundred and sixty bones"},
		"the-lymphatic-system":                  {"December 1652", "before Bartholin"},
		"a-dissection-in-calcutta":              {"1835", "28 October 1836"},
		"the-third-chromosome-21":               {"May 1958", "did not return the slides"},
	}
	d := opened()
	for _, m := range d.Moments.All() {
		d.See(moment(m.ID))
		of := d.TheMoment()
		both, held := tells[m.ID]
		same(t, m.ID+" is said not to be settled", slices.Contains(of.Marks, Disputed), held)
		var said strings.Builder
		for _, p := range of.Told {
			said.WriteString(p.Words + " ")
		}
		for _, words := range both {
			same(t, m.ID+" tells "+words, strings.Contains(said.String(), words), true)
		}
	}
}

// FR-011, FR-069: how bodies were come by stands in the timeline under its own names, whether or
// not the reader has chosen to see it.
func TestHowBodiesWereComeBy(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Timeline)
	for _, id := range []string{"the-murder-act", "the-body-of-sarah-baartman", "sarah-baartman-goes-home", "the-anatomy-act", "the-nuremberg-code"} {
		same(t, id, d.Moments.One(id) != nil && d.lists(d.TheTimeline(), id), true)
	}
	d.See(moment("on-the-fabric-of-the-human-body"))
	same(t, "a way to one kept apart says so", strings.HasSuffix(d.TheMoment().Near[0].Name, "(kept apart)"), true)
	d.See(things.Ref{Kind: things.Person, ID: "vesalius"})
	same(t, "from his page", strings.HasSuffix(d.ThePerson().Moments[0].Name, "(kept apart)"), true)
	d.ShowAll()
	same(t, "after the choice", strings.HasSuffix(d.ThePerson().Moments[0].Name, "(kept apart)"), false)
}

// FR-029: the arrows go round those of the line chosen; from a moment that is not on it, round all.
func TestTheArrowsOfAMoment(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Timeline)
	d.ChooseLine(slices.Index(history.Regions, "Oceania"))
	only := d.TheTimeline().Rows[0].At
	d.SeeMomentAt(only)
	d.Move(1)
	same(t, "the only one of its line", d.Page().Timeline.Moment, d.Moments.All()[only].ID)
	d.SeeMomentAt(len(d.Moments.All()) - 1)
	d.Move(1)
	same(t, "after the last of all", d.Page().Timeline.Moment, d.Moments.All()[0].ID)
	d.Contents()
	d.Show(Timeline)
	d.ChooseLine(slices.Index(history.Regions, "Oceania"))
	of := d.TheTimeline()
	same(t, "the list opens at the one last looked at", of.Rows[of.Chosen].At, 0)
	d.ChooseLine(slices.Index(history.Regions, "Oceania"))
	same(t, "the line stays chosen", len(d.TheTimeline().Rows), 1)
}

// FR-011: a moment whose plates are all kept apart has the portrait of who had a part in it, which
// says where it was imagined later; one with neither has nothing beside it.
func TestWhatStandsBesideAMoment(t *testing.T) {
	t.Parallel()
	d := opened()
	d.See(moment("the-body-of-sarah-baartman"))
	same(t, "no picture is credited before the choice", strings.Contains(d.Head().Credit, "Portrait: ") || strings.Contains(d.Head().Credit, "Plate: "), false)
	d.ShowAll()
	kinds := map[things.Kind]int{}
	for _, m := range d.Moments.All() {
		d.See(moment(m.ID))
		of := d.TheMoment().Beside
		kinds[of.Kind]++
		if of.Kind == things.Person {
			later := d.People.One(of.ID).Portrait.Later
			same(t, of.Caption, strings.HasSuffix(of.Caption, Imagined), later)
			same(t, "its credit", strings.Contains(d.Head().Credit, "Portrait: "), true)
		}
	}
	same(t, "all three are held", kinds[things.Plate] > 0 && kinds[things.Person] > 0 && kinds[""] > 0, true)
}

// FR-007: a bookmark of an earlier version, whose names were others, has the sort of event it had.
func TestABookmarkOfAnEarlierVersion(t *testing.T) {
	t.Parallel()
	d := opened(Page{Subject: Timeline, Timeline: TimelineAt{BySort: true, TimesAt: atlas.TimesAt{Sort: "law"}}})
	d.Return(0)
	same(t, "what it shows", d.Page().Timeline, TimelineAt{TimesAt: atlas.TimesAt{Sort: "law", ByEvent: true}})
}

// FR-065: when the lines change, the list stays at the moment it was at.
func TestTheListStaysWhereItWas(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Timeline)
	last := len(d.Moments.All()) - 1
	d.StayAt(last)
	d.LayOut(true)
	page := d.TheTimeline()
	same(t, "the last moment is still the one listed", page.Rows[page.Chosen].At, last)
}
