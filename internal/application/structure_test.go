package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"

	. "anatomica/internal/application"
	"anatomica/internal/domain/things"
)

// row is the row of a page by its name; empty where it has none.
func row(rows []atlas.Row, name string) string {
	for _, r := range rows {
		if r.Label == name {
			return r.Value
		}
	}
	return ""
}

// FR-041: the heart has its facts, its sentences, its parts, which are in the models first, then
// what it leads to. Its left ventricle is a tap away with its own page.
func TestTheHeart(t *testing.T) {
	t.Parallel()
	d := opened()
	seeStructure(d, "heart")
	of := d.TheStructure()
	same(t, "its system", row(of.Rows, "System"), "Cardiovascular")
	same(t, "its region", row(of.Rows, "Region"), "Thorax")
	same(t, "a fact of its article", row(of.Rows, "Nerve"), "Accelerans nerve, vagus nerve")
	same(t, "it is no muscle", of.Muscle, false)
	same(t, "the first sentence", of.Sentences[0], "The heart is a muscular organ found in humans and other animals.")
	same(t, "its parts", len(of.Parts), 18)
	same(t, "what it leads to", joined(of.Leads.Names()), "The heartbeat; Cardiac muscle; Harvey: the blood goes round; The heart from the front with its own arteries and veins; Lung")
	same(t, "cut open, beside others, to be read about", of.Cut && of.Compares && of.Article, true)
	same(t, "whose it is", d.Head().Credit, "Model: BodyParts3D, © DBCLS, CC BY 4.0. Words and facts: Wikipedia, CC BY-SA 4.0.")
	ventricle := slices.Index(of.Parts, "Left ventricle")
	same(t, "among those shown", ventricle >= 0 && ventricle < 5, true)
	d.SeePartOfIt(ventricle)
	same(t, "the left ventricle", d.Head().Title, "Left ventricle")
	same(t, "what it is part of", row(d.TheStructure().Rows, "Part of"), "Heart")
	same(t, "the way back to it", d.TheStructure().Leads[0].Name, "Heart")
}

// FR-042, FR-033: a muscle is told by its facts; what its sources do not agree on is said and none
// of it is shown.
func TestTheBiceps(t *testing.T) {
	t.Parallel()
	d := opened()
	seeStructure(d, "biceps-brachii")
	of := d.TheStructure()
	same(t, "it is a muscle", of.Muscle, true)
	var facts []string
	for _, r := range of.Rows {
		facts = append(facts, r.Label)
	}
	same(t, "its rows", joined(facts), "System; Region; Origin; Insertion; Action; Artery; Nerve; Antagonist")
	same(t, "its nerve has no roots", row(of.Rows, "Nerve"), "Musculocutaneous nerve")
	same(t, "why", joined(of.Says), "Sources differ on the roots of the nerve: none is given.")
	same(t, "its opposite is a tap away", of.Leads[0].Name, "Triceps brachii")
	seeStructure(d, "femur")
	same(t, "a bone with the origins of others is none", d.TheStructure().Muscle, false)
}

// FR-005, FR-031, FR-037: what no source gives is said to be so; nothing stands in for it.
func TestWhatNoSourceGives(t *testing.T) {
	t.Parallel()
	d := opened()
	seeStructure(d, "brocas-area")
	of := d.TheStructure()
	same(t, "its region", row(of.Rows, "Region"), "no region given")
	same(t, "no sentence", of.None, "No source was read for it: its names and its place are all there is.")
	same(t, "no picture", len(of.Pictures), 0)
	same(t, "said", joined(of.Says), "Not in the models.")
	same(t, "nothing to read, nothing to stand beside", of.Article || of.Compares || of.Cut, false)
	same(t, "its credit", d.Head().Credit, "Names, regions and what is part of what: Uberon, FMA, Human Reference Atlas.")
	seeStructure(d, "skin")
	same(t, "the skin's own words", joined(d.TheStructure().Says), "The app draws no whole figure with its skin.")
}

// FR-041: the parts of a structure stand in a list; everything held of it on a page of its own.
// Both lead back to it.
func TestTheListsOfAStructure(t *testing.T) {
	t.Parallel()
	d := opened()
	seeStructure(d, "heart")
	d.SeeItsParts()
	of := d.TheStructures()
	same(t, "how many", len(of.Of), 18)
	same(t, "whose", of.Said, "The parts of: Heart.")
	same(t, "the way back", of.OfOne && !of.Chooses, true)
	same(t, "its word", d.Head().Kind, "Sources")
	same(t, "its source", strings.HasPrefix(d.Head().Credit, "Names, regions"), true)
	d.SeeItsFacts()
	held := d.StructureHeld()
	same(t, "its groups", held[0].Title+", "+held[1].Title, "Where it belongs, What its article gives")
	same(t, "all the rows", len(held[0].Rows)+len(held[1].Rows), len(d.TheStructure().Rows))
	same(t, "whose they are", d.Head().Credit, "Words and facts: Wikipedia, CC BY-SA 4.0.")
	d.SeeWhole()
	same(t, "back on it", d.Page().Systems.View, OneStructure)
	seeStructure(d, "brocas-area")
	same(t, "one with no facts", len(d.StructureHeld()), 1)
}

// FR-039: the arrows go through the list the reader chose; one that stands outside it goes through
// all of them.
func TestTheArrowsOfAStructure(t *testing.T) {
	t.Parallel()
	d := opened()
	chosen(d, "Muscular")
	seeStructure(d, "biceps-brachii")
	d.SeePicture(1)
	d.Move(1)
	same(t, "a muscle", slices.Contains(d.Body.One(d.Page().Systems.Structure).Systems, "muscular"), true)
	same(t, "its first picture", d.Page().Systems.Picture, 0)
	seeStructure(d, "heart")
	d.Move(1)
	same(t, "after the heart", d.Head().Title > "Heart" && !slices.Contains(d.Body.One(d.Page().Systems.Structure).Systems, "muscular"), true)
	d.Move(-1)
	same(t, "and back", d.Head().Title, "Heart")
}

// FR-006: a bookmark of what is no longer there opens on the nearest page that is.
func TestWhatIsKeptOfAStructureIsMended(t *testing.T) {
	t.Parallel()
	femur := SystemsAt{View: OneStructure, Structure: "femur"}
	for what, c := range map[string]struct{ kept, want SystemsAt }{
		"a picture it has":         {SystemsAt{View: OneStructure, Structure: "femur", Picture: 1}, SystemsAt{View: OneStructure, Structure: "femur", Picture: 1}},
		"one it has not":           {SystemsAt{View: OneStructure, Structure: "femur", Picture: 9}, femur},
		"a bone cut open":          {SystemsAt{View: CutOpen, Structure: "femur"}, femur},
		"the heart cut open":       {SystemsAt{View: CutOpen, Structure: "heart"}, SystemsAt{View: CutOpen, Structure: "heart"}},
		"beside one with no model": {SystemsAt{View: SideBySide, Structure: "brocas-area"}, SystemsAt{View: OneStructure, Structure: "brocas-area"}},
		"beside itself":            {SystemsAt{View: SideBySide, Structure: "femur", Beside: [MostBeside]string{"femur", "tibia"}}, SystemsAt{View: SideBySide, Structure: "femur", Beside: [MostBeside]string{"", "tibia"}}},
		"the same one twice":       {SystemsAt{View: SideBySide, Structure: "femur", Beside: [MostBeside]string{"tibia", "tibia"}}, SystemsAt{View: SideBySide, Structure: "femur", Beside: [MostBeside]string{"tibia"}}},
		"no such structure":        {SystemsAt{View: OneStructure, Structure: "gone"}, SystemsAt{Structure: "gone"}},
		"no such system":           {SystemsAt{View: OneSystem, System: "gone"}, SystemsAt{System: "gone"}},
		"no such page":             {SystemsAt{View: 99}, SystemsAt{}},
		"no such place":            {SystemsAt{View: PickStructure, Structure: "femur", Place: 7}, SystemsAt{Structure: "femur"}},
		"choices that are gone":    {SystemsAt{View: AllStructures, Choice: StructureChoice{Systems: 1 << 31, Regions: 1 << 30}}, SystemsAt{View: AllStructures}},
	} {
		d := opened(Page{Subject: Systems, Systems: c.kept})
		d.Bookmarks()
		d.Return(0)
		got := d.Page().Systems
		if c.want.View == AllSystems {
			got = SystemsAt{View: got.View}
			c.want = SystemsAt{}
		}
		same(t, what, got, c.want)
	}
}

// FR-039, FR-041: a structure in many regions is told by their number; one with what is neither its
// part nor its whole twice among its ways has it once.
func TestAStructureInManyRegions(t *testing.T) {
	t.Parallel()
	d := altered(func(of *Altered) {
		s := of.structure("femur")
		s.Regions = nil
		for _, r := range of.regions[:4] {
			s.Regions = append(s.Regions, r.ID)
		}
		s.Leads = append(slices.Clone(s.Leads), s.Leads...)
	})
	same(t, "in the list", under(d, "femur"), "4 regions")
	seeStructure(d, "femur")
	same(t, "each once", joined(d.TheStructure().Leads.Names()), "Hip joint; Tibia; Patella")
	same(t, "it is found", d.NameOf(things.Ref{Kind: things.Structure, ID: "femur"}), "Femur")
}
