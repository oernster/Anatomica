package application

import (
	"anatomica/internal/domain/seeing"
	"anatomica/internal/domain/things"
)

// termSort is a sort of the words of anatomists: what one of them is called and what all are.
type termSort struct{ sort, one, all string }

// termSorts are the sorts in the order of the list.
var termSorts = []termSort{
	{"direction", "A word for a direction", "Directions"}, {"plane", "A word for a plane", "Planes"},
	{"movement", "A word for a movement", "Movements"}, {"word", "A word of anatomists", "Other words"},
}

// TermsListed is every word of anatomists under the heading of its sort. At is the place of the one
// last looked at.
type TermsListed struct {
	Groups []SmallGroup
	At     int
}

// termsInOrder are the words of anatomists sort after sort.
func (d *Desk) termsInOrder() (out []*seeing.Term) {
	for _, s := range termSorts {
		out = append(out, d.Seeing.Terms.Where(func(t *seeing.Term) bool { return t.Sort == s.sort })...)
	}
	return out
}

// TheTerms is that list; SeeTerms shows it; OpenTerm the word in a place of it.
func (d *Desk) TheTerms() (of TermsListed) {
	all := d.termsInOrder()
	for i, t := range all {
		if i == 0 || t.Sort != all[i-1].Sort {
			of.Groups = append(of.Groups, SmallGroup{Name: termSorts[len(of.Groups)].all})
		}
		if t.ID == d.page.Laboratory.Term {
			of.At = i
		}
		into := &of.Groups[len(of.Groups)-1]
		into.Rows = append(into.Rows, SmallRow{Name: t.Name})
	}
	return of
}

func (d *Desk) SeeTerms() { d.page.Subject, d.page.Laboratory.View = Laboratory, EveryTerm }

func (d *Desk) OpenTerm(i int) { d.See(things.Ref{Kind: things.Term, ID: d.termsInOrder()[i].ID}) }
