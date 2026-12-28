package application_test

import (
	"errors"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/cited"
	commonkit "remarkablepro-common/testkit"

	. "anatomica/internal/application"
	"anatomica/internal/domain/laboratory"
	"anatomica/internal/domain/things"
	"anatomica/testkit"
)

type desk struct {
	*Desk
	own  *testkit.Own
	kept *commonkit.Kept[atlas.State[Page]]
	log  *commonkit.Log
	// books are the notebooks of what the pages show.
	books *commonkit.Notebooks[string]
}

// opened is the desk over what is built in, with pages kept from before.
func opened(marks ...Page) desk {
	d := desk{own: testkit.NewOwn(), kept: &commonkit.Kept[atlas.State[Page]]{State: atlas.State[Page]{Bookmarks: marks}}, log: &commonkit.Log{}, books: &commonkit.Notebooks[string]{}}
	d.Desk = Open(testkit.Sources(), d.own.Kept(), d.kept, d.books, d.log)
	return d
}

func same[T comparable](t *testing.T, what string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s: %v, not %v", what, got, want)
	}
}

// headings are the titles of the pages that are not the name on their tile, with their bookmarks.
var headings = map[Subject][2]string{Body: {"The body", "The body: Bones, front"}, Tissues: {"Body to molecule", "Body to molecule"}}

// titled is the title of the page a subject opens on and the name of its bookmark.
func titled(s Subject) [2]string {
	if of, own := headings[s]; own {
		return of
	}
	return [2]string{s.String(), s.String()}
}

// FR-001: eight subjects, each opened by its own tile, in the order of the drawings, with the
// lines the drawings have.
func TestTheSubjects(t *testing.T) {
	t.Parallel()
	d := opened()
	of := d.TheFront()
	var said []string
	for i, s := range Subjects {
		d.ShowTile(i)
		same(t, "what the tile opens", d.Page().Subject, s)
		same(t, "its title", d.Head().Title, titled(s)[0])
		said = append(said, s.String()+": "+of.Under[i])
	}
	same(t, "the tiles", strings.Join(said, "; "), "Body: layer by layer; Systems: 399 structures; Tissues and cells: to the molecule; How it works: 104 processes; Timeline: 89 moments; People: 48 of them; Plates: 40 old pictures; Laboratory: 11 experiments")
}

// FR-009: every start shows the front page, with the settings every experiment starts with.
func TestOpensOnTheFrontPage(t *testing.T) {
	t.Parallel()
	d := opened(Page{Subject: Timeline})
	same(t, "the first page", d.Page().Subject, Front)
	same(t, "nothing stands round it", d.Head(), atlas.Head{})
	same(t, "the experiments", d.Page().Laboratory, LaboratoryAt{Tube: laboratory.FirstTube, Lever: laboratory.FirstLever, Lens: laboratory.FirstLens, Diffusion: laboratory.FirstDiffusion, Scanner: laboratory.FirstScanner,
		Rod: laboratory.FirstRod, Heat: laboratory.FirstHeat, Binding: laboratory.FirstBinding, Pump: laboratory.FirstPump, Osmosis: laboratory.FirstOsmosis, Membrane: laboratory.FirstMembrane})
	d.Show(Body)
	d.Contents()
	same(t, "back on it", d.Page().Subject, Front)
}

// FR-002, FR-003: each subject's page has the word for what stands behind it and says where its
// figures are from; it has no article and none stands beside it.
func TestEachSubjectsPage(t *testing.T) {
	t.Parallel()
	d := opened()
	for s, kind := range map[Subject]string{Body: "Model", Systems: "Sources", Tissues: "Sources", Processes: "Sources", Timeline: "Sources", People: "Sources", Plates: "Old plate", Laboratory: "Worked out"} {
		d.Show(s)
		same(t, s.String(), d.Head().Kind, kind)
		same(t, "its credit is said", d.Head().Credit != "", true)
		same(t, s.String()+"'s article", d.Article(), "")
		same(t, "its notes", d.Head().Notes, "")
		before := d.Page()
		d.Move(1)
		same(t, "after the arrow", d.Page(), before)
		same(t, "a page leads to it", d.Inner(), false)
	}
}

// FR-002: the word for what is showing on the pages within a subject.
func TestTheWordForAPage(t *testing.T) {
	t.Parallel()
	d := opened()
	for what, c := range map[string]struct {
		see  func(*Desk)
		kind string
	}{
		"a system in the models":      {func(d *Desk) { d.See(things.Ref{Kind: things.System, ID: "skeletal"}) }, "Model"},
		"one under the microscope":    {func(d *Desk) { d.See(things.Ref{Kind: things.System, ID: "integumentary"}) }, "Microscope"},
		"a structure":                 {func(d *Desk) { d.See(things.Ref{Kind: things.Structure, ID: "femur"}) }, "Model"},
		"one the models do not hold":  {func(d *Desk) { d.See(things.Ref{Kind: things.Structure, ID: "brocas-area"}) }, "Sources"},
		"a cell with a photograph":    {func(d *Desk) { d.See(things.Ref{Kind: things.Cell, ID: "red-blood-cell"}) }, "Microscope"},
		"where the bodies are from":   {(*Desk).SeeOrigin, "Sources"},
		"a region":                    {(*Desk).SeeRegions, "Model"},
		"a way of seeing":             {func(d *Desk) { d.See(things.Ref{Kind: things.Way, ID: "x-ray"}) }, "Schematic"},
		"the ways of seeing":          {(*Desk).SeeWays, "Sources"},
		"one material, many energies": {(*Desk).SeeHounsfield, "Worked out"},
	} {
		d = opened()
		c.see(d.Desk)
		same(t, what, d.Head().Kind, c.kind)
	}
	lacks := false
	for _, s := range d.Body.Systems.All() {
		lacks = lacks || s.View == "" && s.Micrograph == ""
	}
	same(t, "a system with no picture", lacks, false)
}

// FR-004, FR-013: each subject has a part of About these figures, which ends with what the app is
// not for; the front page has them all after its own.
func TestAboutTheseFigures(t *testing.T) {
	t.Parallel()
	d := opened()
	const least = 3 // its heading, its words and what it is not for
	all := len(d.Figures().Body)
	for _, s := range Subjects {
		d.Show(s)
		of := d.Figures().Body
		same(t, "it says something", len(of) >= least, true)
		all -= len(of)
		same(t, "its heading", of[0].Text, s.String())
		last := of[len(of)-1].Text
		same(t, "what it is not for", strings.HasPrefix(last, "Anatomica is for learning.") && strings.Contains(last, "a doctor is the one to ask") && strings.Contains(last, "Nobody qualified in anatomy has read it."), true)
		read := false
		for _, b := range of {
			read = read || strings.Contains(b.Text, "26 to 28 December 2026")
		}
		same(t, s.String()+": the day it was read", read, true)
	}
	same(t, "what the front page has over them", all, len(Notice)+1)
}

// FR-004: every source of a word that a thing shows is in its subject's part.
func TestEverySourceIsNamed(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, s := range Subjects {
		d.Show(s)
		var said strings.Builder
		for _, b := range d.Figures().Body {
			said.WriteString(b.Text + "\n")
		}
		for _, e := range d.Things() {
			if e.Page.Subject != s {
				continue
			}
			of, _ := e.Page.Shown()
			for _, from := range cited.Sources(d.WordsOf(of)) {
				name := strings.TrimPrefix(from.Name, "Wikipedia: ")
				if !strings.Contains(said.String(), name) {
					t.Errorf("%s does not name %s, of which %s has words", s, from.Name, e.Name)
				}
			}
		}
	}
}

// FR-006: a page of every subject is kept, listed the latest first and shown again.
func TestBookmarks(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, s := range Subjects {
		d.Show(s)
		same(t, "keeping", d.Keep(), atlas.NoteKept)
	}
	after := opened(d.kept.State.Bookmarks...)
	rows, _ := after.Bookmarks()
	for i, s := range Subjects {
		at := len(Subjects) - 1 - i
		same(t, "its name", rows[at].Name, titled(s)[1])
		after.Return(at)
		same(t, "the page kept", after.Page().Subject, s)
	}
}

// FR-007: a bookmark that cannot be saved is said to be.
func TestABookmarkThatCannotBeSaved(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Timeline)
	d.kept.Err = errors.New("the disk is full")
	same(t, "keeping", d.Keep(), atlas.NoteNotKept)
	same(t, "the log", d.log.Says("the disk is full"), true)
}
