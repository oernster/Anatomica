package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"

	. "anatomica/internal/application"
	"anatomica/internal/domain/body"
	"anatomica/internal/domain/things"
)

func seeSystem(d desk, id string) { d.See(things.Ref{Kind: things.System, ID: id}) }

func seeStructure(d desk, id string) { d.See(things.Ref{Kind: things.Structure, ID: id}) }

// joined is some words in a row, for one comparison.
func joined(words []string) string { return strings.Join(words, "; ") }

// FR-035: twelve systems with how many structures each has; what stands in two and what is a group
// of our own is said under them. Each has a picture and its tile opens its page.
func TestTheSystemsOfTheBody(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Systems)
	of := d.TheSystems()
	var said []string
	for i, tile := range of.Tiles {
		said = append(said, tile.Name+": "+tile.Count)
		same(t, tile.Name+" has no picture", tile.Shown.Nothing(), false)
		d.SeeSystemAt(i)
		same(t, "what the tile opens", d.Page().Systems.System, d.Body.Systems.All()[i].ID)
	}
	same(t, "the tiles", joined(said), "Skeletal: 73 structures; Muscular: 45 structures; Cardiovascular: 65 structures; Nervous: 71 structures; Respiratory: 28 structures; Digestive: 44 structures; Endocrine: 8 structures; Lymphatic and immune: 14 structures; Urinary: 15 structures; Reproductive: 23 structures; Integumentary: 16 structures; Eye and ear: 30 structures")
	same(t, "under them", of.Note, "41 structures stand in two systems or more. Eye and ear are a group of our own. The colours only tell parts apart.")
	d.Show(Systems)
	same(t, "whose pictures they are", strings.Contains(d.Head().Credit, "Model: BodyParts3D") && strings.Contains(d.Head().Credit, "Photograph: "), true)
}

// FR-036: the page of a system has its sentences, its structures with those its sources lead to
// first and the processes joined to it.
func TestTheCardiovascularSystem(t *testing.T) {
	t.Parallel()
	d := opened()
	seeSystem(d, "cardiovascular")
	of := d.TheSystem()
	same(t, "how many it has", of.Title, "Its 65 structures")
	same(t, "all of them", len(of.Structures), 65)
	same(t, "the first", of.Structures[0].Name, "Heart")
	same(t, "what it is", of.Sentences[0], "In vertebrates, the circulatory system is a system of organs that includes the heart, the vascular network (i.e., all blood vessels), and blood which is circulated throughout the body.")
	same(t, "how it works", joined(of.Processes.Names()), "The heartbeat; Pulmonary circulation; Heart's conduction; Blood pressure; Microcirculation")
	same(t, "what its colours are", of.Shown.Key[0], Hued{Hue: "red", Words: "heart and arteries"})
	same(t, "what they are not", joined(of.Shown.Under), "The colours tell them apart; the vessels are not red and blue.")
	of.Processes[0].See()
	same(t, "a process opens", d.Head().Title, "The heartbeat")
}

// FR-031, FR-035, FR-036, FR-046: what the models lack of a system is said; the reproductive one
// is shown by the models alone, with no photograph of it anywhere here.
func TestWhatAPageOfASystemSays(t *testing.T) {
	t.Parallel()
	d := opened()
	for id, want := range map[string]string{"nervous": "The models lack most nerves.", "senses": "This is a group of our own.; The teaching models have parts of the eye but no whole eyeball.", "reproductive": "", "skeletal": ""} {
		seeSystem(d, id)
		same(t, id, joined(d.TheSystem().Says), want)
	}
	seeSystem(d, "reproductive")
	of := d.TheSystem().Shown
	same(t, "its picture", of.Figure.View != "" && of.Micrograph == "" && d.Head().Kind == "Model", true)
	for _, s := range d.Body.In(body.Reproductive) {
		seeStructure(d, s.ID)
		for _, p := range d.TheStructure().Pictures {
			same(t, s.ID+" has a photograph", p.Micrograph != "" || p.Apart != nil, false)
		}
	}
	seeSystem(d, "integumentary")
	same(t, "whose photograph", strings.HasPrefix(d.Head().Credit, "Photograph: "), true)
	_, behind := systemsBehind(d)
	same(t, "each photograph shown here is behind it", strings.Contains(behind, "The layers of the skin"), true)
}

func systemsBehind(d desk) (heading, words string) {
	d.Show(Systems)
	var all []string
	for _, b := range d.Figures().Body {
		all = append(all, b.Text)
	}
	return d.Figures().Title, strings.Join(all, " ")
}

// A system with nothing to show it says so to the painter: none is so in the data as it stands.
func TestASystemWithNoPicture(t *testing.T) {
	t.Parallel()
	d := altered(func(of *Altered) {
		of.systems[of.system("integumentary")].Micrograph = ""
		for i := range of.structures {
			of.structures[i].Among = ""
		}
	})
	for _, id := range []string{"integumentary", "reproductive"} {
		seeSystem(d, id)
		same(t, id, d.TheSystem().Shown.Nothing(), true)
		same(t, "its word", d.Head().Kind, "Sources")
	}
}

// FR-036, FR-039: the list of a system is that of its structures alone, by name, each with its
// regions; a tap leads to one and the arrows follow the list.
func TestTheListOfASystem(t *testing.T) {
	t.Parallel()
	d := opened()
	seeSystem(d, "skeletal")
	d.SeeAllOfIt()
	of := d.TheStructures()
	same(t, "its title", d.Head().Title, "Skeletal system")
	same(t, "all of them", len(of.Of), 73)
	same(t, "the first", of.Of[0], ListedStructure{Name: "Acetabulum", Under: "Lower limb, Pelvis and perineum, Abdomen"})
	same(t, "they may be chosen among", of.Chooses && !of.OfOne && of.Said == "" && of.None == "", true)
	same(t, "in order", slices.IsSortedFunc(of.Of, func(a, b ListedStructure) int {
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	}), true)
	place := slices.IndexFunc(of.Of, func(l ListedStructure) bool { return l.Name == "Femur" })
	d.SeeListed(place)
	same(t, "the one tapped", d.Head().Title, "Femur")
	d.Move(1)
	same(t, "the one after it", d.Head().Title, of.Of[place+1].Name)
	d.Move(-2)
	same(t, "the one before it", d.Head().Title, of.Of[place-1].Name)
	d.First()
	same(t, "where the list opens", d.TheStructures().First, place-1)
}

// under is what stands under a structure in a list of all.
func under(d desk, id string) string {
	d.ClearStructureChoices()
	d.SeeChosenStructures()
	name := d.Body.One(id).Name
	for _, l := range d.TheStructures().Of {
		if l.Name == name {
			return l.Under
		}
	}
	return ""
}

// FR-037: the structures in no system stand together with why each does.
func TestThoseInNoSystem(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeUnplaced()
	of := d.TheStructures()
	why := map[string]int{}
	for _, l := range of.Of {
		why[l.Under]++
	}
	same(t, "how many", len(of.Of), 11)
	same(t, "no source has one", why["its sources put it in no system"], 5)
	same(t, "they do not agree", why["its sources do not agree"], 6)
	same(t, "what is said", of.Said, "Two sources of names have to agree before a structure is put in a system. These stand in none.")
	same(t, "nothing to choose", of.Chooses, false)
	seeStructure(d, "brocas-area")
	same(t, "its row", d.TheStructure().Rows[0], atlas.Plain("System", "in none: its sources put it in no system"))
}
