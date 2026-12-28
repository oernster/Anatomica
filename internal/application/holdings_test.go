package application_test

import (
	"slices"
	"testing"

	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"

	. "anatomica/internal/application"
	"anatomica/internal/domain/things"
)

// FR-010, FR-015, FR-017, FR-019: everything the search finds has its own page, whose title is its
// name; only what may be written about has a notebook.
func TestEverythingHasItsPage(t *testing.T) {
	t.Parallel()
	d := opened()
	noted := []things.Kind{things.Structure, things.System, things.Tissue, things.Cell, things.Process, things.Person, things.Moment, things.Plate}
	seen := map[things.Ref]bool{}
	for i, e := range d.Things() {
		d.Contents()
		d.Look(i)
		of, one := d.Page().Shown()
		same(t, e.Name+" is one thing", one && !seen[of], true)
		seen[of] = true
		same(t, "its name", d.NameOf(of), e.Name)
		same(t, "its title", d.Head().Title, e.Name)
		same(t, e.Name+"'s notes", d.Head().Notes != "", slices.Contains(noted, of.Kind))
		same(t, "a page leads to it", d.Inner(), true)
		same(t, "it is credited", d.Head().Credit != "", true)
		before := d.Page()
		d.Contents()
		d.See(of)
		same(t, "the way to it", d.Page(), before)
	}
	// What the search has to find, by the counts of the requirements.
	const all = 7 + 12 + 399 + 163 + 104 + 89 + 48 + 40 + 10 + 6 + 129
	same(t, "how many there are", len(seen), all)
}

// FR-017: a word of a name is found by its start, accents counting for nothing, as is another
// English name.
func TestFinding(t *testing.T) {
	t.Parallel()
	d := opened()
	for typed, want := range map[string]string{"thigh": "Femur", "rontg": "Wilhelm Röntgen", "red blood": "Red blood cell", "heartb": "The heartbeat"} {
		var found []string
		for _, r := range d.Find(typed).Rows {
			found = append(found, r.Name)
		}
		if !slices.Contains(found, want) {
			t.Errorf("%q finds %v and not %s", typed, found, want)
		}
	}
}

// FR-018: what is not found is said and stays as it was entered.
func TestNothingFound(t *testing.T) {
	t.Parallel()
	found := opened().Find("zzz")
	same(t, "what was entered", found.Typed, "zzz")
	same(t, "said", found.None != "", true)
}

// FR-015: the article is that of the thing showing; a page about no one thing has none.
func TestTheArticle(t *testing.T) {
	t.Parallel()
	d := opened()
	d.See(things.Ref{Kind: things.Structure, ID: "heart"})
	same(t, "the heart's", d.Article(), "Heart")
	d.First()
	same(t, "the list's", d.Article(), "")
}

// FR-019: a note on the heart is there after it is left; it leads back to the heart.
func TestANoteOnTheHeart(t *testing.T) {
	t.Parallel()
	d := opened()
	heart := things.Ref{Kind: things.Structure, ID: "heart"}
	d.See(heart)
	n := d.Write()
	n.Down(ink.Point{X: 100, Y: 100}, surface.Plain)
	n.Moved(ink.Point{X: 300, Y: 300}, surface.Plain)
	n.Up()
	n.Saved(n.Saving()())
	d.Wrote()
	d.Contents()
	same(t, "it is listed", len(d.Notes()), 1)
	d.OpenNotes(0)
	at, _ := d.Page().Shown()
	same(t, "what it leads to", at, heart)
}

// What a page leads to: each thing once by its name; one the app has no page of is left out and
// leads nowhere.
func TestTheWaysFromOneToAnother(t *testing.T) {
	t.Parallel()
	d := opened()
	of := d.Ways([]things.Ref{{Kind: things.Cell, ID: "red-blood-cell"}, {Kind: things.Cell, ID: "none"}, {Kind: things.Process, ID: "the-heartbeat"}})
	same(t, "how many", len(of), 2)
	of[1].See()
	same(t, "where the second goes", d.Head().Title, "The heartbeat")
	before := d.Page()
	d.See(things.Ref{Kind: things.Cell, ID: "none"})
	same(t, "where nothing goes", d.Page(), before)
	same(t, "its name", d.NameOf(things.Ref{Kind: things.Cell, ID: "none"}), "")
	same(t, "its words", len(d.WordsOf(things.Ref{Kind: things.Cell, ID: "none"})), 0)
}

// FR-032, FR-037, FR-038, FR-051, FR-062, FR-080, FR-096: the pages about no one thing have a way to them
// and a title of their own.
func TestThePagesAboutNoOneThing(t *testing.T) {
	t.Parallel()
	for title, see := range map[string]func(*Desk){
		"The bodies shown here": (*Desk).SeeOrigin, "Head and neck": (*Desk).SeeRegions, "In no system": (*Desk).SeeUnplaced, "Senses": (*Desk).SeeSenses, "Ways of seeing the body": (*Desk).SeeWays,
	} {
		d := opened()
		see(d.Desk)
		same(t, "its title", d.Head().Title, title)
		same(t, "a page leads to it", d.Inner(), true)
		d.Keep()
		rows, _ := d.Bookmarks()
		same(t, "its bookmark", rows[0].Name, title)
		d.First()
		same(t, "the page it opens on", view(d.Page()), 0)
	}
	d := opened()
	d.See(things.Ref{Kind: things.Region, ID: "thorax"})
	d.Contents()
	d.SeeRegions()
	same(t, "the region last looked at", d.Page().Body.Region, "thorax")
	d.SeeTissues()
	same(t, "the list of the tissues", d.Page().Tissues, TissuesAt{View: AllOfAKind, Kind: things.Tissue})
	d.SeeHounsfield()
	at, _ := d.Page().Shown()
	same(t, "the chart", at.ID, "hounsfield")
}
