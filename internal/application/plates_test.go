package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"

	. "anatomica/internal/application"
	"anatomica/internal/domain/things"
)

// homeOption is a part of the world to choose from.
type homeOption = atlas.Option

func plateOf(id string) things.Ref { return things.Ref{Kind: things.Plate, ID: id} }

// FR-075: 40 plates are each in the list once, in the order of their years; a year that no source
// gives is said not to be known and its plate stands in its place.
func TestTheListOfThePlates(t *testing.T) {
	t.Parallel()
	const plates = 40
	d := opened()
	d.Show(Plates)
	of := d.ThePlates()
	same(t, "how many", len(of.Tiles), plates)
	for i, tile := range of.Tiles {
		p := d.Plates.All()[i]
		same(t, "its order", tile.ID, p.ID)
		same(t, "its place", tile.At, i)
		same(t, p.ID+"'s year", tile.Year, or(p.Date, "year not known"))
		same(t, p.ID+" is kept apart", tile.Apart, p.Apart)
		same(t, p.ID+" has a known error", tile.Wrong != "", len(p.Wrong) > 0)
		if i > 0 && p.Year < d.Plates.All()[i-1].Year {
			t.Errorf("%s is out of its order", p.ID)
		}
	}
	same(t, "one with none", of.Tiles[d.Plates.Place("aselli")].Year, YearNotKnown)
}

func or(words, others string) string {
	if words == "" {
		return others
	}
	return words
}

// FR-075: by maker the same plates stand by the names of those who made them; the choice stays with
// the list and the arrows follow it.
func TestThePlatesByMaker(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Plates)
	d.ListPlates(true)
	of := d.ThePlates()
	same(t, "it is said", of.ByMaker, true)
	same(t, "how many", len(of.Tiles), len(d.Plates.All()))
	same(t, "their order", slices.IsSortedFunc(of.Tiles, func(a, b PlateTile) int { return strings.Compare(a.Maker, b.Maker) }), true)
	d.SeePlateAt(of.Tiles[0].At)
	d.Move(1)
	same(t, "the next by maker", d.Page().Plates.Plate, of.Tiles[1].ID)
	d.First()
	same(t, "the list has it", d.ThePlates().Tiles[d.ThePlates().Chosen].ID, of.Tiles[1].ID)
}

// FR-076: the plate of the muscles leads to Vesalius, to the system and to the moment, with its
// maker, its book, its year and its place.
func TestThePlateOfTheMuscles(t *testing.T) {
	t.Parallel()
	d := opened()
	d.See(plateOf("vesalius-muscles"))
	same(t, "its page", d.OnAPlate(), true)
	of := d.ThePlate()
	same(t, "it leads to", strings.Join(of.Ways.Names(), "; "), "Andreas Vesalius; Muscular system; On the Fabric of the Human Body")
	var facts []string
	for _, row := range of.Facts {
		facts = append(facts, row.Label+": "+row.Value)
	}
	same(t, "its facts", strings.Join(facts, "; "), "Maker: Andreas Vesalius; From: De humani corporis fabrica, page 178; Year: 1543; Place: Basel; Writing: Latin")
	same(t, "the lesson", of.Lesson, NoLesson)
	of.Ways[0].See()
	same(t, "the way to him", d.Page().People.Person, "vesalius")
}

// FR-003, FR-076: every plate says what it shows and credits its picture, one kept apart only once it
// may be shown.
func TestEveryPlate(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, p := range d.Plates.All() {
		d.See(plateOf(p.ID))
		same(t, p.ID+"'s credit names its picture", strings.HasPrefix(d.Head().Credit, "Picture: "), !p.Apart)
	}
	d.ShowAll()
	for _, p := range d.Plates.All() {
		d.See(plateOf(p.ID))
		of := d.ThePlate()
		same(t, p.ID+" says what it shows", of.Shows != "", true)
		same(t, p.ID+"'s picture", strings.HasPrefix(d.Head().Credit, "Picture: "), true)
		same(t, p.ID+"'s words", strings.Contains(d.Head().Credit, " Words: "), len(of.Told)+len(of.Wrong) > 0)
		if len(of.Told) > 0 {
			sourced(t, p.ID, of.Told)
		}
		same(t, p.ID+" has an article", of.Reads, d.Article() != "")
		for _, row := range of.Facts {
			same(t, p.ID+": "+row.Label, row.Value != "", true)
		}
	}
}

// FR-078: nine plates carry a sentence that says what is wrong, with its source and which of the
// three it speaks of; every other says only that an old plate is no lesson.
func TestWhatIsWrongInAPlate(t *testing.T) {
	t.Parallel()
	const known = 9
	d := opened()
	wrong := 0
	for _, p := range d.Plates.All() {
		d.See(plateOf(p.ID))
		of := d.ThePlate()
		if of.Lesson == NoLesson {
			same(t, p.ID+" has no such sentence", len(of.Wrong), 0)
			continue
		}
		wrong++
		sourced(t, p.ID, of.Wrong)
		said := strings.TrimPrefix(of.Lesson, "Known to be wrong now: ")
		for _, about := range strings.Split(said, " and ") {
			same(t, p.ID+": "+about, slices.Contains([]string{"the plate", "the book", "the idea"}, about), true)
		}
	}
	same(t, "how many", wrong, known)
}

// FR-079: a plate of an animal names it; no other plate names one.
func TestThePlateOfAnAnimal(t *testing.T) {
	t.Parallel()
	animals := map[string]string{"aselli": "dog", "malpighi": "frog"}
	d := opened()
	for _, p := range d.Plates.All() {
		d.See(plateOf(p.ID))
		var said string
		for _, row := range d.ThePlate().Facts {
			if row.Label == "Animal" {
				said = row.Value
			}
		}
		same(t, p.ID, said, animals[p.ID])
	}
}
