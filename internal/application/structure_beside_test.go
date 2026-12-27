package application_test

import (
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"

	. "anatomica/internal/application"
)

// beside puts some structures side by side, as a reader does.
func beside(d desk, first string, others ...string) {
	seeStructure(d, first)
	d.StartBeside()
	for i, id := range others {
		if i > 0 {
			d.PickBeside(i + 1)
		}
		d.PickedBeside(d.PickPlace(id))
	}
}

func namesBeside(of BesidePage) string {
	var out []string
	for _, s := range of.Of {
		out = append(out, s.Name)
	}
	return joined(out)
}

func cells(rows []atlas.Compared, name string) string {
	for _, r := range rows {
		if r.Name == name {
			return joined(r.Cells)
		}
	}
	return ""
}

// FR-044: three bones stand side by side at one scale, each as tall as the model has it; under them
// is where each is, what it is and the facts at least two have.
func TestThreeBonesSideBySide(t *testing.T) {
	t.Parallel()
	d := opened()
	beside(d, "femur", "tibia", "humerus")
	of := d.TheBeside(BesideNothing)
	same(t, "their names", namesBeside(of), "Femur; Tibia; Humerus")
	same(t, "how tall", cells(of.Rows, "Tall here"), "466 mm; 380 mm; 307 mm")
	same(t, "where", cells(of.Rows, "Region"), "Lower limb; Lower limb; Upper limb")
	same(t, "a fact one lacks", strings.HasSuffix(cells(of.Rows, "Joints"), "; not known"), true)
	same(t, "what is said", of.Note, "Seen from the front, the right side at the left. Each is the left one. The sizes are those of the model and nobody's own.")
	same(t, "no room for more", of.Adds, false)
	same(t, "its title", d.Head().Title, "Side by side")
	same(t, "its word", d.Head().Kind, "Model")
	same(t, "whose they are", d.Head().Credit, "Model: BodyParts3D, © DBCLS, CC BY 4.0. Words and facts: Wikipedia, CC BY-SA 4.0.")
	d.Keep()
	rows, _ := d.Bookmarks()
	same(t, "the bookmark", rows[0].Name, "Femur, Tibia and Humerus side by side")
	d.SeeBeside(1)
	same(t, "one of them", d.Head().Title, "Tibia")
}

// FR-044: they turn to their other side and back.
func TestTheirOtherSide(t *testing.T) {
	t.Parallel()
	d := opened()
	beside(d, "femur", "tibia")
	front := d.TheBeside(BesideNothing)
	d.TurnBeside()
	back := d.TheBeside(BesideNothing)
	same(t, "said", strings.HasPrefix(back.Note, "Seen from the back, the right side at the right."), true)
	same(t, "the buttons", front.Turn+", "+back.Turn, "From the back, From the front")
	same(t, "another picture", back.Of[0].Figure.View != front.Of[0].Figure.View, true)
	same(t, "the heart is not the left one", func() string { beside(d, "heart", "aorta"); return d.TheBeside(BesideNothing).Note }(), "Seen from the back, the right side at the right. The sizes are those of the model and nobody's own.")
}

// FR-044, FR-045: one may be changed, taken out or added; the first may be changed too and the
// others stay. Taken out down to one, its own page shows.
func TestChangingThoseSideBySide(t *testing.T) {
	t.Parallel()
	d := opened()
	beside(d, "femur", "tibia")
	names := func() string { return namesBeside(d.TheBeside(BesideNothing)) }
	same(t, "asked", d.TheBeside(BesideWhichChanges).Asks+" "+d.TheBeside(BesideWhichGoes).Asks, "Tap the one to change. Tap the one to take out.")
	d.PickBeside(1)
	d.PickedBeside(d.PickPlace("humerus"))
	same(t, "the second changed", names(), "Femur; Humerus")
	d.PickBeside(0)
	d.PickedBeside(d.PickPlace("fibula"))
	same(t, "the first changed", names(), "Humerus; Fibula")
	d.PickBeside(2)
	d.BackToBeside()
	same(t, "the question left", names(), "Humerus; Fibula")
	d.TakeOutBeside(0)
	same(t, "one left", d.Head().Title, "Fibula")
	same(t, "its own page", d.Page().Systems.View, OneStructure)
}

// FR-044, FR-045: what may stand beside a structure is of the same body and shares a system, else a
// region; those that stand there already are not offered. The page opens on its own region.
func TestWhatMayStandBeside(t *testing.T) {
	t.Parallel()
	d := opened()
	seeStructure(d, "femur")
	d.StartBeside()
	of := d.ThePickBeside()
	same(t, "the question", of.Question, "Which is to stand beside: Femur?")
	same(t, "its own region", of.Groups[of.Near].Name, "Lower limb")
	same(t, "whose shapes", d.Head().Credit, "Model: BodyParts3D, © DBCLS, CC BY 4.0.")
	for _, id := range []string{"femur", "heart", "biceps-brachii", "brocas-area"} {
		same(t, id+" is offered", d.PickPlace(id) >= 0, false)
	}
	d.PickedBeside(d.PickPlace("tibia"))
	d.PickBeside(2)
	same(t, "one that stands there", d.PickPlace("tibia") >= 0, false)
	d.BackToBeside()
	seeStructure(d, "heart")
	d.StartBeside()
	same(t, "another structure asks anew", d.Page().Systems.View, PickStructure)
	seeStructure(d, "left-lobe-of-liver")
	same(t, "in no system: by its region", d.TheStructure().Compares, true)
	d.StartBeside()
	same(t, "the liver", d.PickPlace("liver") >= 0, true)
}

// FR-005, FR-044: what is short in the model is told to a tenth; one with no words says so.
func TestWhatIsShortSideBySide(t *testing.T) {
	t.Parallel()
	d := altered(func(of *Altered) { of.structure("iris").Words = nil })
	small := false
	for _, s := range d.Body.All() {
		if seeStructure(d, s.ID); !d.TheStructure().Compares {
			continue
		}
		d.StartBeside()
		if d.Page().Systems.View == PickStructure {
			d.PickedBeside(0)
		}
		tall := cells(d.TheBeside(BesideNothing).Rows, "Tall here")
		same(t, s.ID+" has a height", strings.Contains(tall, "-") || strings.HasPrefix(tall, "0"), false)
		small = small || strings.Contains(tall, ".")
	}
	same(t, "one is short", small, true)
	seeStructure(d, "iris")
	d.StartBeside()
	d.PickedBeside(0)
	same(t, "no words", strings.HasPrefix(cells(d.TheBeside(BesideNothing).Rows, "In words"), "No source was read for it"), true)
}
