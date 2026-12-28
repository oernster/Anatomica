package application

import (
	"strconv"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/cited"

	"anatomica/internal/domain/body"
)

const (
	differTitle = "How bodies differ"
	differTell  = "Each structure with a sentence of its source. A bar shows the share that sentence gives, from none to all. No one body stands for all."
	everySort   = "All"
)

// Differing is how a structure differs from one body to another in its source's words (FR-101). Its
// View is empty where the models do not hold it. Share is a part of one, 0 where its source gives
// none; Percent says it.
type Differing struct {
	Name, Says, Percent string
	Figure              Figure
	Share               float64
}

// DifferPage is a list of them. Sorts are what they are chosen by with how many each has; First is
// the place of the structure last looked at, 0 where it is not among them.
type DifferPage struct {
	Sorts []atlas.Option
	Tell  string
	Of    []Differing
	First int
}

// everyWord is all that is told of a structure: what it is, then how it differs.
func everyWord(l *body.List, s *body.Structure) []cited.Words {
	out := s.Words[:len(s.Words):len(s.Words)]
	if d := l.DifferenceOf(s.ID); d != nil {
		out = append(out, d.Words)
	}
	return out
}

// differs words a difference; nil for none.
func (d *Desk) differs(of *body.Difference) *Differing {
	if of == nil {
		return nil
	}
	const all, shortest, bits = 100, -1, 64
	s := d.Body.One(of.Of)
	out := &Differing{Name: s.Name, Says: of.Words.Sentences[0], Share: of.Share / all}
	if s.Alone != "" {
		out.Figure = d.FigureOf(s.Alone)
	}
	if of.Share > 0 {
		out.Percent = strconv.FormatFloat(of.Share, 'f', shortest, bits) + percent
	}
	return out
}

// sortChosen are the differences of the sort chosen.
func (d *Desk) sortChosen() []body.Difference {
	if at := d.page.Systems.Sort; at > 0 {
		return d.Body.Differing(body.Sorts[at-1])
	}
	return d.Body.Differing("")
}

// HowTheyDiffer is the list of the sort chosen.
func (d *Desk) HowTheyDiffer() DifferPage {
	at := d.page.Systems
	page := DifferPage{Tell: differTell, Sorts: []atlas.Option{{Name: everySort, Count: len(d.Body.Differing("")), On: at.Sort == 0}}}
	for i, sort := range body.Sorts {
		page.Sorts = append(page.Sorts, atlas.Option{Name: sort, Count: len(d.Body.Differing(sort)), On: at.Sort == i+1, At: i + 1})
	}
	for i, one := range d.sortChosen() {
		page.Of = append(page.Of, *d.differs(&one))
		if one.Of == at.Structure {
			page.First = i
		}
	}
	return page
}

func (t systemsTopic) differCredits() string {
	var words []cited.Words
	var shown []ThingShown
	for _, one := range t.sortChosen() {
		words, shown = append(words, one.Words), append(shown, ThingShown{Figure: t.differs(&one).Figure})
	}
	return "Words: " + wordsLine(words) + ". " + t.picturedBy(shown...)
}

// SeeHowTheyDiffer shows the list; it has the structure last looked at where that is one of them.
func (d *Desk) SeeHowTheyDiffer() {
	at := &d.page.Systems
	d.page.Subject, at.View = Systems, HowBodiesDiffer
	if one := d.Body.DifferenceOf(at.Structure); one != nil && at.Sort > 0 && one.Sort != body.Sorts[at.Sort-1] {
		at.Sort = 0
	}
}

// ChooseSort lists those of one sort, by its place among those of the page.
func (d *Desk) ChooseSort(i int) { d.page.Systems.Sort = i }

// SeeDiffering shows the page of the structure in a place of the list.
func (d *Desk) SeeDiffering(i int) { d.See(ofStructure(d.sortChosen()[i].Of)) }
