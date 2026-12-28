package application_test

import (
	"slices"
	"strings"
	"testing"

	. "anatomica/internal/application"
	"anatomica/internal/domain/things"
	"anatomica/internal/domain/tissues"
)

func cell(id string) things.Ref { return things.Ref{Kind: things.Cell, ID: id} }

// on is the desk on the page of one thing.
func on(of things.Ref) desk {
	d := opened()
	d.See(of)
	return d
}

func rowsOf(of []SmallGroup) (out []SmallRow) {
	for _, g := range of {
		out = append(out, g.Rows...)
	}
	return out
}

// FR-050: seven steps, one example to each, every one but the last joined to the next by the
// sentence of a source, which is on the page; a tap on a step opens its example.
func TestTheScale(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Tissues)
	same(t, "the title", d.Head().Title, "Body to molecule")
	of := d.TheTissues()
	var names, counts, said []string
	for _, s := range of.Steps {
		names, counts, said = append(names, s.Name+" ("+s.Here+")"), append(counts, s.Count), append(said, s.Told)
		same(t, s.Name+" has a picture or words", s.Model != nil || s.Photo != nil || s.Told != "", true)
	}
	same(t, "the steps", strings.Join(names, "; "), "1. The body (); 2. System (here: cardiovascular system); 3. Structure (here: heart); 4. Tissue (here: blood); 5. Cell (here: red blood cell); 6. Cell part (here: cytoplasm); 7. Molecule (here: hemoglobin)")
	same(t, "how many there are", strings.Join(counts, "; "), "2 models; 11 in the app; 399 in the app; 40 in the app; 78 in the app; 29 in the app; 16 in the app")
	for _, j := range of.Aside {
		said = append(said, j.Told)
	}
	same(t, "the first that no tile holds", of.Aside[0].Steps, "From 1 to 2")
	steps := d.Tissues.Steps
	for i, s := range steps {
		if s.Joins == nil {
			same(t, "the step that leads nowhere", i, len(steps)-1)
			continue
		}
		same(t, "the sentence after "+s.Name, slices.Contains(said, strings.Join(s.Joins.Sentences, " ")), true)
	}
	d.SeeStep(0)
	same(t, "the body", d.Page().Subject, Body)
	for i, s := range steps[1:] {
		d.SeeStep(i + 1)
		shown, _ := d.Page().Shown()
		same(t, s.Name, shown, *s.Of)
	}
}

// FR-029: a model on the scale says from where it is seen and which side is which.
func TestTheModelsOfTheScale(t *testing.T) {
	t.Parallel()
	heart := opened().TheTissues().Steps[2].Model
	same(t, "the caption", heart.Caption, "from the front")
	same(t, "the sides", heart.Right+", "+heart.Left, "right, left")
}

// FR-051: 40 tissues, 78 cells, 29 parts and 16 molecules, each in the lists once, the cells in
// their groups; each list leads to the next size.
func TestTheLists(t *testing.T) {
	t.Parallel()
	d := opened()
	seen := map[string]int{}
	for i, want := range []int{40, 78, 29, 16} {
		d.SeeSize(i)
		same(t, "the title", d.Head().Title, Sizes[i])
		of := d.TheEntries()
		rows := rowsOf(of.Groups)
		same(t, Sizes[i], len(rows), want)
		next := i + 1
		if next == len(Sizes) {
			next = -1
		}
		same(t, "the size after "+Sizes[i], of.Next, next)
		if d.Page().Tissues.Kind == things.Cell {
			var groups []string
			for _, g := range of.Groups {
				groups = append(groups, g.Name)
			}
			same(t, "the groups", strings.Join(groups, "; "), strings.Join(tissues.Groups[:], "; "))
		} else {
			same(t, "groups", len(of.Groups), 1)
		}
		for n := range rows {
			d.SeeSize(i)
			d.SeeEntry(n)
			shown, _ := d.Page().Shown()
			seen[string(shown.Kind)+"/"+shown.ID]++
			same(t, "its name", d.Head().Title, rows[n].Name)
			d.First()
			same(t, "its place", d.TheEntries().At, n)
		}
	}
	for id, n := range seen {
		same(t, id, n, 1)
	}
	same(t, "all of them", len(seen), len(d.Tissues.All()))
}

// FR-051: the reader may list only those with a photograph.
// Going to a page changes no choice (FR-009).
func TestOnlyThoseWithAPhotograph(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeTissues()
	same(t, "all at first", d.TheEntries().Pictured, false)
	d.TurnPictured()
	of := d.TheEntries()
	same(t, "it is chosen", of.Pictured, true)
	same(t, "fewer", len(rowsOf(of.Groups)) < 40, true)
	for _, r := range rowsOf(of.Groups) {
		same(t, r.Name+" has one", r.Photo != nil, true)
	}
	d.SeeSize(3)
	of = d.TheEntries()
	same(t, "the molecules that have one", len(rowsOf(of.Groups)), 6)
	d.See(cell("neuron"))
	same(t, "the choice stays", d.Page().Tissues.Pictured, true)
	d.TurnPictured()
	same(t, "it is taken back", d.Page().Tissues.Pictured, false)
}

// FR-052, FR-053: the red blood cell has every sentence of its source, the smear of blood with all
// that stands beside it and the ways it leads to.
func TestTheRedBloodCell(t *testing.T) {
	t.Parallel()
	d := on(cell("red-blood-cell"))
	of := d.TheEntry()
	same(t, "the photograph", of.Photo.ID, "blood")
	var facts []string
	for _, f := range of.Photo.Facts {
		facts = append(facts, f.Label+": "+f.Value)
	}
	same(t, "the facts", strings.Join(facts, " | "), "Shows: Blood smear: many red cells and three white cells with dark nuclei. | Whose: human | Stain: Giemsa; the colours are those of the stain | Made with: light microscope, differential interference contrast (Nomarski)")
	same(t, "its words", strings.Join(of.Told, " "), strings.Join(d.WordsOf(cell("red-blood-cell"))[0].Sentences, " "))
	same(t, "its credit", d.Head().Credit, "Photographs: Doc. RNDr. Josef Reischig, CC BY-SA 3.0. Words: Wikipedia, CC BY-SA 4.0.")
	same(t, "it leads to the bone marrow", slices.Contains(of.Leads, "Bone marrow: structure"), true)
	d.FollowEntry(slices.Index(of.Leads, "Hemoglobin"))
	same(t, "where that leads", d.Head().Title, "Hemoglobin")
}

// FR-052: the arrows go through the list, round at both ends, through those with a photograph where
// only these are listed; on a list they go nowhere.
func TestTheArrowsOfAnEntry(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeSize(3)
	before := d.Page()
	d.Move(1)
	same(t, "on the list", d.Page(), before)
	d.SeeEntry(0)
	first := d.Head().Title
	d.Move(-1)
	same(t, "the last", d.Head().Title, "DNA")
	d.Move(1)
	same(t, "round to the first", d.Head().Title, first)

	d.SeeTissues()
	d.TurnPictured()
	d.SeeEntry(0)
	d.Move(1)
	same(t, "the next with a photograph", d.TheEntry().Photo != nil, true)
	d.See(things.Ref{Kind: things.Tissue, ID: "epithelium"})
	d.Move(1)
	same(t, "from one with none", d.Head().Title, "Simple squamous epithelium")
}

// FR-052: closer stays the page of the entry: its name, its photograph's credit and its notes.
func TestCloser(t *testing.T) {
	t.Parallel()
	d := on(cell("red-blood-cell"))
	d.SeeCloser()
	same(t, "the title", d.Head().Title, "Red blood cell")
	same(t, "the credit", d.Head().Credit, "Photographs: Doc. RNDr. Josef Reischig, CC BY-SA 3.0.")
	same(t, "the notes", d.Head().Notes != "", true)
	d.Keep()
	same(t, "the bookmark", bookmarked(d), "Red blood cell, closer")
	d.BackToEntry()
	same(t, "back", d.Page().Tissues.View, OneEntry)
	d.SeeCloser()
	d.First()
	same(t, "to the list", d.Page().Tissues.View, AllOfAKind)
	d.First()
	same(t, "to the scale", d.Page().Tissues.View, TheScale)
}

// Two of one size stand side by side, each with its own facts and whole sentences; one with no
// photograph says so.
func TestTwoSideBySide(t *testing.T) {
	t.Parallel()
	d := on(cell("red-blood-cell"))
	d.PickEntryBeside()
	same(t, "the title", d.Head().Title, "Red blood cell: compare with")
	list := d.TheEntries()
	same(t, "it leads nowhere", list.Picks && list.Next < 0, true)
	rows := rowsOf(list.Groups)
	same(t, "the others", len(rows), 77)
	same(t, "it is not among them", slices.ContainsFunc(rows, func(r SmallRow) bool { return r.Name == "Red blood cell" }), false)
	d.SeeEntry(slices.IndexFunc(rows, func(r SmallRow) bool { return r.Name == "Podocyte" }))
	same(t, "the word for the page", d.Head().Kind+", "+d.Head().Title, "Microscope, Side by side")
	of := d.SideBySide()
	same(t, "the first row", strings.Join(of.Rows[0][0].Cells, " | "), "Blood smear: many red cells and three white cells with dark nuclei. | no photograph")
	same(t, "how large", of.Rows[0][4].Cells[0], "The whole picture is 217 µm wide.")
	last := of.Rows[len(of.Rows)-1]
	same(t, "one whole sentence at the least", last[len(last)-1].Cells[1], of.Of[1].Told[0])
	d.Keep()
	same(t, "the bookmark", bookmarked(d), "Red blood cell and Podocyte")
	d.SeeOneOfTwo(1)
	same(t, "one of them", d.Head().Title, "Podocyte")

	d.PickEntryBeside()
	d.SeeEntry(slices.IndexFunc(rowsOf(d.TheEntries().Groups), func(r SmallRow) bool { return r.Name == "Interneuron" }))
	same(t, "two without a photograph", d.SideBySide().Rows[0][0].Name, "Microscope")
	same(t, "the word for that page", d.Head().Kind, "Sources")
	d.First()
	same(t, "to the list", d.Page().Tissues.View, AllOfAKind)
}

// FR-006: a kept page whose entry or whose second one is no longer there shows what is.
func TestKeptPagesOfEntries(t *testing.T) {
	t.Parallel()
	for what, c := range map[string]struct {
		at   TissuesAt
		want TissuesView
	}{
		"closer without a photograph": {TissuesAt{View: CloserEntry, Entry: "podocyte"}, OneEntry},
		"closer":                      {TissuesAt{View: CloserEntry, Entry: "blood"}, CloserEntry},
		"beside none":                 {TissuesAt{View: EntriesBeside, Entry: "neuron", Beside: "none"}, OneEntry},
		"beside itself":               {TissuesAt{View: EntriesBeside, Entry: "neuron", Beside: "neuron"}, OneEntry},
		"beside another size":         {TissuesAt{View: EntriesBeside, Entry: "neuron", Beside: "blood"}, OneEntry},
		"side by side":                {TissuesAt{View: EntriesBeside, Entry: "neuron", Beside: "astrocyte"}, EntriesBeside},
		"none to pick for":            {TissuesAt{View: PickEntry, Entry: "none"}, TheScale},
	} {
		d := opened(Page{Subject: Tissues, Tissues: c.at})
		d.Return(0)
		same(t, what, d.Page().Tissues.View, c.want)
	}
}

// bookmarked is the name of the first bookmark.
func bookmarked(d desk) string {
	rows, _ := d.Bookmarks()
	return rows[0].Name
}

// FR-051: one with no photograph, reached while only those with one are listed, steps among all.
func TestSteppingFromOneWithNoPhotograph(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeSize(1)
	d.TurnPictured()
	of := d.TheEntries()
	listed := map[string]bool{}
	for _, e := range d.Tissues.All() {
		if e.Kind != d.Page().Tissues.Kind || e.Micrograph != "" {
			continue
		}
		listed[e.ID] = true
		d.See(things.Ref{Kind: e.Kind, ID: e.ID})
		d.Move(1)
		same(t, "it moves on from "+e.ID, d.Page().Tissues.Entry != e.ID, true)
		break
	}
	same(t, "there is one with none", of.Pictured && len(listed) == 1, true)
}
