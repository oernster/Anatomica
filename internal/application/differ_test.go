package application_test

import (
	"strings"
	"testing"

	. "anatomica/internal/application"
	"anatomica/internal/domain/body"
	"anatomica/internal/domain/things"
)

// FR-101: every structure whose source tells how it differs is listed by its sort; each opens its
// page, which says the same and leads back to the list with it on.
func TestHowBodiesDiffer(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeHowTheyDiffer()
	head := d.Head()
	same(t, "its title", head.Title, "How bodies differ")
	same(t, "its kind", head.Kind, "Sources")
	same(t, "a page leads back", head.Inner, true)
	same(t, "its credits", strings.HasPrefix(head.Credit, "Words: Wikipedia") && strings.Contains(head.Credit, "BodyParts3D"), true)
	all := d.HowTheyDiffer()
	same(t, "all of them", len(all.Of), 41)
	same(t, "the sorts", len(all.Sorts), len(body.Sorts)+1)
	count, shares := 0, 0
	for _, o := range all.Sorts[1:] {
		count += o.Count
	}
	same(t, "each has one sort", count, all.Sorts[0].Count)
	for i, one := range all.Of {
		if one.Share > 0 {
			shares++
		}
		same(t, one.Name+" says its share", one.Percent != "", one.Share > 0)
		d.SeeHowTheyDiffer()
		d.SeeDiffering(i)
		same(t, "the page it opens", d.Head().Title, one.Name)
		own := d.TheStructure().Differs
		same(t, one.Name+" says the same on its page", own != nil && own.Says == one.Says, true)
		d.SeeHowTheyDiffer()
		same(t, "back at it", d.HowTheyDiffer().First, i)
	}
	same(t, "those with a share", shares, 9)
	d.See(things.Ref{Kind: things.Structure, ID: "femur"})
	same(t, "one of which nothing is told", d.TheStructure().Differs == nil, true)
}

// FR-101, FR-009: a sort chosen stays, is in the bookmark's name and gives way where the structure one
// comes from is of another.
func TestASortOfDifferences(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeHowTheyDiffer()
	d.ChooseSort(2)
	page := d.HowTheyDiffer()
	same(t, "it is on", page.Sorts[2].On && !page.Sorts[0].On, true)
	same(t, "as many as it says", len(page.Of), page.Sorts[2].Count)
	d.Keep()
	rows, _ := d.Bookmarks()
	same(t, "the bookmark", rows[0].Name, "How bodies differ: Muscles")
	d.SeeDiffering(1)
	d.SeeHowTheyDiffer()
	same(t, "it stays", len(d.HowTheyDiffer().Of), len(page.Of))
	d.See(things.Ref{Kind: things.Structure, ID: "kidney"})
	d.SeeHowTheyDiffer()
	same(t, "a kidney is no muscle", len(d.HowTheyDiffer().Of), 41)
	d.Contents()
	d.Return(0)
	same(t, "the bookmark brings it back", len(d.HowTheyDiffer().Of), len(page.Of))
	for _, wrong := range []int{-1, len(body.Sorts) + 1} {
		d = opened(Page{Subject: Systems, Systems: SystemsAt{View: HowBodiesDiffer, Sort: wrong}})
		d.Return(0)
		same(t, "a sort there is not", len(d.HowTheyDiffer().Of), 41)
	}
}
