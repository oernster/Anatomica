package application

import (
	"cmp"
	"math/bits"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"

	"anatomica/internal/domain/body"
	"anatomica/internal/domain/things"
)

// ChoiceOf is a heading the structures are chosen under.
type ChoiceOf int

// The headings.
const (
	BySystem ChoiceOf = iota
	ByRegion
	ByPicture
	choicesOf // how many there are
)

// ChoiceHeadings stand over the choices.
var ChoiceHeadings = [choicesOf]string{BySystem: "System", ByRegion: "Region", ByPicture: "Picture"}

const (
	noRegion   = "No region given"
	inModels   = "In the models"
	notJoined  = "Not joined to them"
	noneFit    = "No structure fits these choices. They are kept."
	chooseTell = "Any of the choices under one heading will do; each heading chosen has to fit."
)

// The places of the choices of a picture.
const (
	withPicture = iota
	withoutPicture
)

func choiceBit(place int) uint32 { return 1 << place }

// fitsStructure reports whether a structure is one of a choice: any of the choices of a heading will do; each
// heading that has one has to fit (FR-039).
func (d *Desk) fitsStructure(c StructureChoice, s *body.Structure) bool {
	return (c.Systems == 0 || c.Systems&choicePlaces(s.Systems, d.Body.Systems.Place) != 0) &&
		(c.Regions == 0 && !c.Unplaced || c.Regions&choicePlaces(s.Regions, d.Body.Regions.Place) != 0 || c.Unplaced && len(s.Regions) == 0) &&
		(c.Pictured == c.Unpictured || c.Pictured == (s.Alone != ""))
}

// choicePlaces are the bits of some IDs.
func choicePlaces(ids []string, place func(string) int) (out uint32) {
	for _, id := range ids {
		out |= choiceBit(place(id))
	}
	return out
}

// structuresByName puts structures in the order of the letters.
func structuresByName(some []*body.Structure) []*body.Structure {
	slices.SortStableFunc(some, func(a, b *body.Structure) int {
		return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return some
}

// structuresFitting are the structures of a choice in the order of the letters.
func (d *Desk) structuresFitting(c StructureChoice) []*body.Structure {
	return structuresByName(d.Body.Where(func(s *body.Structure) bool { return d.fitsStructure(c, s) }))
}

// StructureOptions are the choices under each heading, by its ChoiceOf.
type StructureOptions [choicesOf][]atlas.Option

// structureOptions are the choices with how many structures each has alone.
func (d *Desk) structureOptions() (out StructureOptions) {
	c, all := d.page.Systems.Choice, d.Body.All()
	many := func(of StructureChoice) int { return len(d.structuresFitting(of)) }
	for i, s := range d.Body.Systems.All() {
		out[BySystem] = append(out[BySystem], atlas.Option{Name: s.Name, Count: len(d.Body.In(s.ID)), On: c.Systems&choiceBit(i) != 0, At: i})
	}
	for i, r := range d.Body.Regions.All() {
		out[ByRegion] = append(out[ByRegion], atlas.Option{Name: r.Name, Count: len(d.Body.At(r.ID)), On: c.Regions&choiceBit(i) != 0, At: i})
	}
	out[ByRegion] = append(out[ByRegion], atlas.Option{Name: noRegion, Count: many(StructureChoice{Unplaced: true}), On: c.Unplaced, At: len(out[ByRegion])})
	held := many(StructureChoice{Pictured: true})
	out[ByPicture] = []atlas.Option{
		{Name: inModels, Count: held, On: c.Pictured, At: withPicture}, {Name: notJoined, Count: len(all) - held, On: c.Unpictured, At: withoutPicture},
	}
	return out
}

// ChooseStructuresPage is what the structures are chosen by. Fitting are the names of those that
// fit; None says that none does; Show is on the button to them.
type ChooseStructuresPage struct {
	Of               StructureOptions
	Tell, None, Show string
	Fitting          []string
}

// TheStructureChoices is that page.
func (d *Desk) TheStructureChoices() ChooseStructuresPage {
	page := ChooseStructuresPage{Of: d.structureOptions(), Tell: chooseTell}
	for _, s := range d.structuresFitting(d.page.Systems.Choice) {
		page.Fitting = append(page.Fitting, s.Name)
	}
	switch n := len(page.Fitting); n {
	case 0:
		page.None, page.Show = noneFit, "No structure fits"
	case 1:
		page.Show = "Show the one structure"
	default:
		page.Show = "Show the " + atlas.HowMany(n, "structure")
	}
	return page
}

// StartChoosingStructures goes to that page.
func (d *Desk) StartChoosingStructures() {
	d.page.Subject, d.page.Systems.View = Systems, Choosing
}

// ChooseStructures takes the choice in a place under a heading; one that was taken it leaves out.
func (d *Desk) ChooseStructures(of ChoiceOf, i int) {
	c := &d.page.Systems.Choice
	switch {
	case of == BySystem:
		c.Systems ^= choiceBit(i)
	case of == ByRegion && i < len(d.Body.Regions.All()):
		c.Regions ^= choiceBit(i)
	case of == ByRegion:
		c.Unplaced = !c.Unplaced
	case i == withPicture:
		c.Pictured = !c.Pictured
	default:
		c.Unpictured = !c.Unpictured
	}
}

// ClearStructureChoices lists every structure again.
func (d *Desk) ClearStructureChoices() { d.page.Systems.Choice = StructureChoice{} }

// SeeChosenStructures lists those of the choice.
func (d *Desk) SeeChosenStructures() { d.page.Subject, d.page.Systems.View = Systems, AllStructures }

// structuresChosenBy says what the list is chosen by, many choices of one heading by their number; empty for
// all of them.
func (d *Desk) structuresChosenBy() string {
	const most = 2
	var headings []string
	for of, options := range d.structureOptions() {
		var on []string
		for _, o := range options {
			if o.On {
				on = append(on, o.Name)
			}
		}
		switch {
		case len(on) > most:
			headings = append(headings, atlas.HowMany(len(on), strings.ToLower(ChoiceHeadings[of])))
		case len(on) > 0:
			headings = append(headings, strings.Join(on, ", "))
		}
	}
	return strings.Join(headings, "; ")
}

// oneSystem is the system that alone is chosen; nil where anything else is.
func (d *Desk) oneSystem() *body.System {
	c := d.page.Systems.Choice
	if bits.OnesCount32(c.Systems) != 1 || c != (StructureChoice{Systems: c.Systems}) {
		return nil
	}
	return &d.Body.Systems.All()[bits.TrailingZeros32(c.Systems)]
}

// structuresTitled heads the list of the choice: by the system that alone is chosen, else as what it
// lists.
func (d *Desk) structuresTitled() string {
	if s := d.oneSystem(); s != nil {
		return d.NameOf(things.Ref{Kind: things.System, ID: s.ID})
	}
	return structuresTitle
}
