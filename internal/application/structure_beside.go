package application

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/keyed"

	"anatomica/internal/domain/body"
)

// BesideAsks is what the page of structures side by side asks of the one tapped next.
type BesideAsks int

// The questions.
const (
	BesideNothing BesideAsks = iota
	BesideWhichChanges
	BesideWhichGoes
)

// pictureEdge is how many points of a picture of one structure are the white round it, both sides
// together, so that they are none of its size.
const pictureEdge = 12

// millimetres is a length in the model.
func millimetres(points int, v *body.View) float64 { return float64(points-pictureEdge) * v.MM }

// StructureBeside is one of those side by side: Wide and High are the whole picture's in
// millimetres of the model.
type StructureBeside struct {
	Name       string
	Figure     Figure
	Wide, High float64
}

// BesidePage is some structures side by side at one scale (FR-044, FR-045). Of Rows, whose last
// ones may be left out where they have no room, the first two always stand. Adds says that there is
// room for one more; Asks is the question put, empty for none.
type BesidePage struct {
	Of        []StructureBeside
	Rows      []atlas.Compared
	Note      string
	Asks      string
	Adds      bool
	TakesOut  bool
	Turn      string
	AlwaysRow int
}

const (
	sizeNote   = "The sizes are those of the model and nobody's own."
	frontNote  = "Seen from the front, the right side at the left."
	backNote   = "Seen from the back, the right side at the right."
	leftNote   = " Each is the left one."
	fromBack   = "From the back"
	fromFront  = "From the front"
	tallRow    = "Tall here"
	wordsRow   = "In words"
	asksChange = "Tap the one to change."
	asksGoes   = "Tap the one to take out."
)

// besideIDs are those side by side, the one compared first.
func (at SystemsAt) besideIDs() []string {
	of := []string{at.Structure}
	for _, id := range at.Beside {
		if id != "" {
			of = append(of, id)
		}
	}
	return of
}

func (d *Desk) structuresBeside() (out []*body.Structure) {
	for _, id := range d.page.Systems.besideIDs() {
		out = append(out, d.Body.One(id))
	}
	return out
}

// setBeside keeps those side by side, of which there is one at least.
func (d *Desk) setBeside(ids []string) {
	at := &d.page.Systems
	at.Structure, at.Beside = ids[0], [MostBeside]string{}
	copy(at.Beside[:], ids[1:])
}

// ofOneBody reports whether two structures have a picture of the same body each, so that they may be
// at one scale.
func (d *Desk) ofOneBody(id, other string) bool {
	a, b := d.Body.One(id), d.Body.One(other)
	return a != nil && b != nil && a != b && a.Alone != "" && b.Alone != "" && d.Body.Views.One(a.Alone).Body == d.Body.Views.One(b.Alone).Body
}

// mayStandBeside reports whether one structure may be picked to stand beside another: they share a
// system, else a region where the first is in no system.
func (d *Desk) mayStandBeside(id, other string) bool {
	if !d.ofOneBody(id, other) {
		return false
	}
	a, b := d.Body.One(id), d.Body.One(other)
	of, others := a.Systems, b.Systems
	if len(of) == 0 {
		of, others = a.Regions, b.Regions
	}
	return slices.ContainsFunc(of, func(x string) bool { return slices.Contains(others, x) })
}

// mayStand are all that may stand beside one.
func (d *Desk) mayStand(s *body.Structure) []*body.Structure {
	return d.Body.Where(func(x *body.Structure) bool { return d.mayStandBeside(s.ID, x.ID) })
}

// StartBeside compares the structure showing with those still beside it; where none of them may
// stand there it first asks for one.
func (d *Desk) StartBeside() {
	at := &d.page.Systems
	ids := at.besideIDs()
	d.setBeside(append(ids[:1:1], slices.DeleteFunc(ids[1:], func(id string) bool { return !d.mayStandBeside(at.Structure, id) })...))
	if at.View = SideBySide; len(at.besideIDs()) == 1 {
		d.PickBeside(1)
	}
}

// PickBeside asks which structure goes into a place among those side by side; 0 is that of the one
// compared.
func (d *Desk) PickBeside(place int) {
	at := &d.page.Systems
	at.View, at.Place = PickStructure, max(0, place-1)
	if place == 0 { // the others stay; the one after it is then the one compared
		ids := at.besideIDs()
		d.setBeside(append(ids[1:], ids[0]))
		at.Place = len(ids) - 2
	}
}

// PickedBeside puts the structure in a place of those to pick from where one was asked for.
func (d *Desk) PickedBeside(i int) {
	at := &d.page.Systems
	ids := at.besideIDs()
	d.setBeside(append(ids[:1:1], keyed.Into(ids[1:], d.besidePicks().ids[i], at.Place, MostBeside)...))
	at.View = SideBySide
}

// PickPlace is where a structure stands among those to pick from; below 0 where it does not.
func (d *Desk) PickPlace(id string) int { return slices.Index(d.besidePicks().ids, id) }

// TakeOutBeside takes one of them out; one is always left. BackToBeside goes back to them, else to
// the page of the one alone.
func (d *Desk) TakeOutBeside(i int) {
	ids := d.page.Systems.besideIDs()
	d.setBeside(slices.Delete(ids, i, i+1))
	d.BackToBeside()
}

func (d *Desk) BackToBeside() {
	at := &d.page.Systems
	if at.View = SideBySide; len(at.besideIDs()) == 1 {
		at.View = OneStructure
	}
}

// TurnBeside shows them from their other side.
func (d *Desk) TurnBeside() { d.page.Systems.Back = !d.page.Systems.Back }

// SeeBeside shows the page of one of them.
func (d *Desk) SeeBeside(i int) { d.See(ofStructure(d.page.Systems.besideIDs()[i])) }

// TheBeside are those side by side.
func (d *Desk) TheBeside(asks BesideAsks) BesidePage {
	at, some := d.page.Systems, d.structuresBeside()
	page := BesidePage{
		Adds: len(some) <= MostBeside, TakesOut: len(some) > 1, Turn: fromBack, AlwaysRow: 2,
		Asks: [...]string{BesideNothing: "", BesideWhichChanges: asksChange, BesideWhichGoes: asksGoes}[asks],
	}
	region, tall := atlas.Compared{Name: regionRow}, atlas.Compared{Name: tallRow}
	words := atlas.Compared{Name: wordsRow}
	left, side := true, frontNote
	for _, s := range some {
		view := s.Alone
		if at.Back {
			view, side, page.Turn = body.BackOf(s.Alone), backNote, fromFront
		}
		v := d.Body.Views.One(view)
		page.Of = append(page.Of, StructureBeside{Name: s.Name, Figure: d.FigureOf(view), Wide: float64(v.Wide) * v.MM, High: float64(v.High) * v.MM})
		region.Cells = append(region.Cells, or(strings.Join(d.regionNames(s), ", "), regionless))
		tall.Cells = append(tall.Cells, inModelMillimetres(millimetres(v.High, v)))
		words.Cells = append(words.Cells, or(firstOfWords(allSentences(s.Words)), nothingRead))
		for _, p := range v.Parts {
			left = left && strings.HasPrefix(p.Name, "Left ")
		}
	}
	page.Rows = append([]atlas.Compared{region, tall, words}, factsBeside(some)...)
	if page.Note = side + " " + sizeNote; left {
		page.Note = side + leftNote + " " + sizeNote
	}
	return page
}

func firstOfWords(of []string) string {
	if len(of) == 0 {
		return ""
	}
	return of[0]
}

// inModelMillimetres is a length of a model as it is written: whole, else with one place where it is
// short.
func inModelMillimetres(mm float64) string {
	const short = 10
	if mm < short {
		return fmt.Sprintf("%.1f mm", mm)
	}
	return fmt.Sprintf("%d mm", int(math.Round(mm)))
}

// factsBeside are the facts that at least two of some structures have, in the order they come.
func factsBeside(some []*body.Structure) (rows []atlas.Compared) {
	const two = 2
	says, many := map[string][]string{}, map[string]int{}
	var names []string
	for i, s := range some {
		for _, f := range s.Facts {
			if says[f.Name] == nil {
				says[f.Name] = make([]string, len(some))
				names = append(names, f.Name)
			}
			says[f.Name][i] = f.Says
			many[f.Name]++
		}
	}
	for _, name := range names {
		if many[name] < two {
			continue
		}
		row := atlas.Compared{Name: name}
		for _, words := range says[name] {
			row.Cells = append(row.Cells, or(words, NotKnown))
		}
		rows = append(rows, row)
	}
	return rows
}

// PickableStructure is one to pick with its picture and where it is.
type PickableStructure struct {
	Name, Under string
	Figure      Figure
}

// PickableGroup are some of them under a region's name.
type PickableGroup struct {
	Name string
	Of   []PickableStructure
}

// PickStructurePage asks which structure stands beside the others. Near is the group the one
// compared is in.
type PickStructurePage struct {
	Question string
	Groups   []PickableGroup
	Near     int
	ids      []string
}

// ThePickBeside is that page: every structure that may stand beside the one compared and does not
// yet, under the first region it lies in.
func (d *Desk) ThePickBeside() PickStructurePage { return d.besidePicks() }

func (d *Desk) besidePicks() PickStructurePage {
	at, s := d.page.Systems, d.theStructure()
	page := PickStructurePage{Question: "Which is to stand beside: " + s.Name + "?"}
	in := func(x *body.Structure) string { return or(firstOfWords(d.regionNames(x)), noRegion) }
	groups := append(d.everyRegion(), noRegion)
	some := structuresByName(d.mayStand(s))
	for _, name := range groups {
		group := PickableGroup{Name: name}
		for _, x := range some {
			if in(x) != name || slices.Contains(at.besideIDs(), x.ID) {
				continue
			}
			group.Of = append(group.Of, PickableStructure{Name: x.Name, Under: strings.Join(d.systemNames(x), ", "), Figure: d.FigureOf(x.Alone)})
			page.ids = append(page.ids, x.ID)
		}
		if len(group.Of) == 0 {
			continue
		}
		if name == in(s) {
			page.Near = len(page.Groups)
		}
		page.Groups = append(page.Groups, group)
	}
	return page
}

func (d *Desk) everyRegion() (out []string) {
	for _, r := range d.Body.Regions.All() {
		out = append(out, r.Name)
	}
	return out
}
