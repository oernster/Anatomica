package application

import (
	"slices"
	"strings"

	"remarkablepro-common/application/credits"

	"anatomica/internal/domain/body"
	"anatomica/internal/domain/things"
	"anatomica/internal/domain/tissues"
)

// ThingShown is what shows a system or a structure: a picture of a body model, a photograph through
// the microscope by its ID or what is said in the place of one kept apart. Label is on the button
// that leads to it. Key says what each colour of it is and Names what may be named beside it; Under
// are the lines under it.
type ThingShown struct {
	Figure     Figure // with no View where it is none of a model
	Micrograph string
	Apart      *HiddenPage
	Label      string
	Key        []Hued
	Names      []NamedPart
	Under      []string
}

// Hued is a colour of a picture with the words for what has it.
type Hued struct{ Hue, Words string }

// Nothing reports whether there is no picture at all.
func (t ThingShown) Nothing() bool {
	return t.Figure.View == "" && t.Micrograph == "" && t.Apart == nil
}

// basis is the word for what a page with it is (FR-002).
func (t ThingShown) basis() string {
	switch {
	case t.Figure.View != "":
		return modelled
	case t.Micrograph != "":
		return microscope
	}
	return sourced
}

// The labels of the buttons that lead to another picture of the same thing.
const (
	toNeighbours = "Its neighbours"
	toItself     = "By itself"
	toDrawn      = "Its parts"
	toMicroscope = "Under the microscope"
	toBorrowed   = "Where it lies"
	toApart      = "Kept apart"
)

// pointedHue is the colour of the one structure a picture is about.
const pointedHue = "orange"

// systemShown is what shows a system: its picture in the models, else its photograph through the
// microscope. Those of the reproductive system are pictures of the models alone.
func (d *Desk) systemShown(s *body.System) ThingShown {
	switch {
	case s.View != "":
		return d.modelShown(d.FigureOf(s.View), nil, notAtAll)
	case s.ID == body.Reproductive:
		return d.shownAmong(d.Body.In(s.ID))
	}
	if m := d.Tissues.Micrographs.One(s.Micrograph); m != nil && d.ShowsMicrograph(m) {
		return slideShown(m)
	}
	return ThingShown{}
}

// shownAmong is the first picture that one of some structures shows best in, with a colour on the
// parts of theirs alone.
func (d *Desk) shownAmong(some []*body.Structure) ThingShown {
	for _, s := range some {
		if s.Among != "" {
			return d.pointingAt(s.Among, s)
		}
	}
	return ThingShown{}
}

// pointingAt is a picture with a structure in one colour and everything else grey.
func (d *Desk) pointingAt(view string, s *body.Structure) ThingShown {
	return d.modelShown(d.Pointing(view, s.ID, pointedHue), s, byItsName)
}

// structureShown is every picture of a structure, the first the one its page opens with: the one
// drawn for it, the figure it shows best in, itself alone, its photographs through the microscope.
// One the models do not hold borrows a picture (FR-031).
func (d *Desk) structureShown(s *body.Structure) (out []ThingShown) {
	if v := d.drawnFor(s); v != nil {
		t := d.modelShown(d.FigureOf(v.ID), s, byItsParts)
		t.Label = toDrawn
		out = append(out, t)
	}
	if s.Among != "" {
		t := d.pointingAt(s.Among, s)
		if v := d.Body.Views.One(s.Among); ofItAlone(v, s) && (viewSays[v.ID] != "" || len(huesOf(v)) > 1) { // the drawing coloured it part by part
			t = d.modelShown(d.FigureOf(s.Among), s, notAtAll)
		}
		t.Label = toNeighbours
		out = append(out, t)
	}
	if s.Alone != "" {
		t := d.modelShown(d.FigureOf(s.Alone), s, notAtAll)
		t.Label = toItself
		out = append(out, t)
	}
	for _, m := range d.slidesOf(s) {
		t := slideShown(m)
		if !d.ShowsMicrograph(m) {
			t = ThingShown{Label: toApart}
			of, _ := d.on(Page{Subject: Systems, Systems: SystemsAt{View: OneStructure, Structure: s.ID}}).Hidden()
			t.Apart = &of
		}
		out = append(out, t)
	}
	if s.Alone == "" {
		if t, ok := d.Borrowed(s); ok {
			out = append(out, t)
		}
	}
	return out
}

// Borrowed is the picture of a structure the models do not mark apart: that of the whole it is part
// of, else a layer of the first region it lies in, told as what it is and with nothing coloured in
// it. false where it has neither and for a reproductive organ that neither model holds: a layer
// of its region would show other organs in its place.
func (d *Desk) Borrowed(s *body.Structure) (ThingShown, bool) {
	const notApart = ". The models do not mark it apart."
	grey := func(view, under string) (ThingShown, bool) {
		return ThingShown{Figure: figureOf(d.Body.Views.One(view), nil), Label: toBorrowed, Under: []string{under + notApart}}, true
	}
	for _, id := range s.PartOf {
		if whole := d.Body.One(id); whole != nil && whole.Alone != "" {
			return grey(whole.Alone, "Part of: "+whole.Name)
		}
	}
	if s.Unshown != "" && slices.Contains(s.Systems, body.Reproductive) {
		return ThingShown{}, false
	}
	for _, id := range s.Regions {
		if r := d.Body.Regions.One(id); len(r.Layers) > 0 {
			return grey(d.layerFor(s, r).View, "It lies in: "+r.Name)
		}
	}
	return ThingShown{}, false
}

// layerFor is the layer of a region with the most parts of the systems a structure is in, the first
// where none has more.
func (d *Desk) layerFor(s *body.Structure, r *body.Region) body.Layer {
	akin := func(p body.Part) int {
		if len(p.Of) == 0 {
			return 0
		}
		return oneIf(slices.ContainsFunc(d.Body.One(p.Of[0]).Systems, func(id string) bool { return slices.Contains(s.Systems, id) }))
	}
	best, most := r.Layers[0], 0
	for _, layer := range r.Layers {
		n := 0
		for _, p := range d.Body.Views.One(layer.View).Parts {
			n += akin(p)
		}
		if n > most {
			best, most = layer, n
		}
	}
	return best
}

// slidesOf are the photographs of a structure through the microscope. Those of the reproductive
// system have none here: pictures of the models alone show them.
func (d *Desk) slidesOf(s *body.Structure) []*tissues.Micrograph {
	if slices.Contains(s.Systems, body.Reproductive) {
		return nil
	}
	return d.Tissues.Showing(s.ID)
}

// slidesHere are the photographs the pages of this subject may show.
func (d *Desk) slidesHere() []*tissues.Micrograph {
	return d.Tissues.Micrographs.Where(func(m *tissues.Micrograph) bool {
		if s := d.Body.One(m.Structure); s != nil {
			return len(d.slidesOf(s)) > 0
		}
		return slices.ContainsFunc(d.Body.Systems.All(), func(s body.System) bool { return s.Micrograph == m.ID && s.ID != body.Reproductive })
	})
}

// ofItAlone reports whether every part of a picture that has a colour is of one structure.
func ofItAlone(v *body.View, s *body.Structure) bool {
	coloured := false
	for _, p := range v.Parts {
		if p.Hue != "" {
			if coloured = true; !slices.Contains(p.Of, s.ID) {
				return false
			}
		}
	}
	return coloured
}

// huesOf are the different colours of a picture.
func huesOf(v *body.View) map[string]bool {
	hues := map[string]bool{}
	for _, hue := range v.Hues() {
		hues[hue] = true
	}
	return hues
}

// drawnFor is the picture that was drawn for a structure by itself, its parts in colours of their
// own: whole, from the front and no other structure's best; nil for none.
func (d *Desk) drawnFor(s *body.Structure) *body.View {
	for i := range d.Body.Views.All() {
		v := &d.Body.Views.All()[i]
		if len(huesOf(v)) < 2 || v.Cut || v.Seen != body.Front || !ofItAlone(v, s) {
			continue
		}
		if len(d.Body.Where(func(x *body.Structure) bool { return x.Among == v.ID })) == 0 {
			return v
		}
	}
	return nil
}

// notNamed is said of a photograph whose source does not name the microscope; the guess in the data
// is shown nowhere.
const notNamed = "The source does not name the microscope."

// slideShown is a photograph through the microscope with what is told of it (FR-053 to FR-055).
func slideShown(m *tissues.Micrograph) ThingShown {
	told := "Tissue: " + m.Whose + "."
	if m.Stain != "" {
		told += " Stain: " + m.Stain + "."
	}
	seen := notNamed
	if !m.Guessed {
		seen = "Seen through: " + m.Microscope + "."
	}
	size := "Its size is not known."
	if m.Bar != "" {
		size = "The bar in it is " + m.Bar + " long."
	}
	return ThingShown{Micrograph: m.ID, Label: toMicroscope, Under: []string{m.Shows, told, seen + " " + size}}
}

// picturedBy credits whose bodies some pictures are of, then the makers of the photographs, each
// once.
func (d *Desk) picturedBy(some ...ThingShown) (out string) {
	var bodies, makers []string
	add := func(to []string, one string) []string {
		if slices.Contains(to, one) {
			return to
		}
		return append(to, one)
	}
	for _, t := range some {
		if t.Figure.View != "" {
			bodies = add(bodies, t.Figure.Credit)
		}
		if m := d.Tissues.Micrographs.One(t.Micrograph); m != nil {
			makers = add(makers, strings.TrimSuffix(strings.TrimPrefix(credits.Picture("", &m.Picture), ": "), "."))
		}
	}
	if len(bodies) > 0 {
		out = "Model: " + strings.Join(bodies, "; ") + ". "
	}
	if len(makers) > 0 {
		out += "Photograph: " + strings.Join(makers, "; ") + ". "
	}
	return out
}

// SeePicture shows the picture of the structure showing in a place among them.
func (d *Desk) SeePicture(i int) { d.page.Systems.Picture = i }

// ofStructure is the reference of one.
func ofStructure(id string) things.Ref { return things.Ref{Kind: things.Structure, ID: id} }
