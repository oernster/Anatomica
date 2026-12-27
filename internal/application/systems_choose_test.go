package application_test

import (
	"strings"
	"testing"

	. "anatomica/internal/application"
)

// chosen puts the choices of some names on; the first letter of each says under which heading.
func chosen(d desk, names ...string) {
	for _, name := range names {
		found := false
		for of, options := range d.TheStructureChoices().Of {
			for _, o := range options {
				if o.Name == name {
					found = true
					d.ChooseStructures(ChoiceOf(of), o.At)
				}
			}
		}
		if !found {
			panic(name + " is no choice")
		}
	}
}

// FR-039: any of the choices under one heading will do; each heading chosen has to fit. The page
// says what each choice alone has and what all of them leave.
func TestChoosingStructures(t *testing.T) {
	t.Parallel()
	d := opened()
	all := len(d.Body.All())
	d.StartChoosingStructures()
	same(t, "its title", d.Head().Title, "Choose")
	of := d.TheStructureChoices()
	same(t, "nothing chosen leaves all", of.Show, "Show the 399 structures")
	same(t, "the muscular ones", of.Of[BySystem][1].Count, 45)
	fitting := func(names ...string) int {
		d.ClearStructureChoices()
		chosen(d, names...)
		return len(d.TheStructureChoices().Fitting)
	}
	same(t, "muscles of the upper limb", fitting("Muscular", "Upper limb"), 13)
	same(t, "among them", strings.Contains(joined(d.TheStructureChoices().Fitting), "Biceps brachii"), true)
	muscles, bones := fitting("Muscular"), fitting("Skeletal")
	both := fitting("Muscular", "Skeletal")
	same(t, "either of two systems", both > max(muscles, bones) && both <= muscles+bones, true)
	held, not := fitting("In the models"), fitting("Not joined to them")
	same(t, "in the models or not", held+not, all)
	same(t, "both ways", fitting("In the models", "Not joined to them"), all)
	same(t, "those with no region", fitting("No region given"), 70)
	same(t, "with those of the back", fitting("No region given", "Back") > 70, true)
	chosen(d, "Back", "No region given")
	same(t, "each taken back", len(d.TheStructureChoices().Fitting), all)
}

// FR-039: the list says what it is chosen by, as does its bookmark; a heading with more than two
// choices is told by their number.
func TestWhatTheListIsChosenBy(t *testing.T) {
	t.Parallel()
	d := opened()
	for want, names := range map[string][]string{
		"Muscular; Upper limb":                {"Muscular", "Upper limb"},
		"3 systems; In the models":            {"Muscular", "Skeletal", "Nervous", "In the models"},
		"Skeletal, Muscular; Abdomen":         {"Muscular", "Skeletal", "Abdomen"},
		"No region given; Not joined to them": {"No region given", "Not joined to them"},
	} {
		d.ClearStructureChoices()
		chosen(d, names...)
		d.SeeChosenStructures()
		same(t, "the list", d.TheStructures().Said, "Chosen: "+want+".")
		d.Keep()
		rows, _ := d.Bookmarks()
		same(t, "the bookmark", rows[0].Name, "Structures: "+want)
		d.Contents()
		d.Return(0)
		same(t, "the bookmark brings it back", d.TheStructures().Said, "Chosen: "+want+".")
	}
	d.ClearStructureChoices()
	same(t, "all of them", d.TheStructures().Said, "")
	same(t, "whose names they are", strings.Contains(d.Head().Credit, "Uberon"), true)
}

// FR-040: choices that nothing fits are said to be so and stay as they were made.
func TestNothingFits(t *testing.T) {
	t.Parallel()
	d := opened()
	d.StartChoosingStructures()
	chosen(d, "Endocrine")
	one := false
	for _, o := range d.TheStructureChoices().Of[ByRegion] {
		chosen(d, o.Name)
		of := d.TheStructureChoices()
		if len(of.Fitting) == 1 {
			one = true
			same(t, "one alone", of.Show, "Show the one structure")
		}
		chosen(d, o.Name)
	}
	same(t, "a choice that leaves one", one, true)
	d.ClearStructureChoices()
	chosen(d, "Urinary", "Upper limb")
	before := d.Page()
	of := d.TheStructureChoices()
	same(t, "said", of.None, "No structure fits these choices. They are kept.")
	same(t, "the button", of.Show, "No structure fits")
	d.SeeChosenStructures()
	same(t, "the list says so too", d.TheStructures().None, of.None)
	d.StartChoosingStructures()
	same(t, "they are kept", d.Page(), before)
}
