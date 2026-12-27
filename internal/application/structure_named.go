package application

import (
	"slices"
	"strings"

	"anatomica/internal/domain/body"
)

// NamedPart is what may be named beside a picture of a model: Parts are its numbers on the
// picture's map. Itself says that it is what the page is about, which is named before any other;
// Known that it is a structure with a page, which is named before what only the model names.
type NamedPart struct {
	Name          string
	Parts         []int
	Itself, Known bool
}

// namesItself is how a picture names the structure it is of: not at all, where the whole picture is
// of it; by its name, where it stands among others; by its parts, where they have colours of their
// own.
type namesItself int

const (
	notAtAll namesItself = iota
	byItsName
	byItsParts
)

// What the colours of some pictures are and what is said under them, where a list of their parts
// would be too long. The words are those of the approved drawings.
var (
	hueWords = map[string]map[string]string{
		"vessels_trunk": {"red": "heart and arteries", "blue": "veins"},
		"breathing":     {"cyan": "main bronchi and bronchial trees"},
	}
	viewSays = map[string]string{
		"vessels_trunk":    "The colours tell them apart; the vessels are not red and blue.",
		"bp_heart_front":   "In colour: the coronary arteries. The shape is from a clinical scan.",
		"bp_heart_section": "In colour: the hollows. Dark grey: where the wall is cut.",
	}
)

// modelShown is a picture of a model with what its colours are and what may be named beside it; s
// is the structure it is of, nil for a system's.
func (d *Desk) modelShown(of Figure, s *body.Structure, as namesItself) ThingShown {
	v := d.Body.Views.One(of.View)
	t := ThingShown{Figure: of, Names: d.partsNamed(v, s, as)}
	switch says := viewSays[v.ID]; {
	case as == byItsName:
		t.Key = []Hued{{pointedHue, s.Name}}
	case says != "":
		t.Under = []string{says}
		if len(hueWords[v.ID]) > 0 {
			t.Key = d.hueKey(v, s)
		}
	default:
		t.Key = d.hueKey(v, s)
	}
	return t
}

// partName is what a part of a picture is called: by the most exact structure it belongs to where
// that names the same kind of thing, else by its own name in the model, since a vein in the liver is
// not the liver. page says that it is a structure with a page. A part of s itself goes by what it is
// of it, as "Long head".
func (d *Desk) partName(p *body.Part, s *body.Structure) (name string, page bool) {
	if len(p.Of) == 0 {
		return p.Name, false
	}
	if s != nil && p.Of[0] == s.ID {
		short, _, _ := strings.Cut(p.Name, " of ")
		return short, true
	}
	of := d.Body.One(p.Of[0]).Name
	kind := of[strings.LastIndex(of, " ")+1:]
	if p.Name != "" && !strings.Contains(strings.ToLower(p.Name), strings.ToLower(kind)) {
		return p.Name, false
	}
	return of, true
}

// partsNamed is everything a picture may name, each once with all of its parts.
func (d *Desk) partsNamed(v *body.View, s *body.Structure, as namesItself) (out []NamedPart) {
	at := map[string]int{}
	add := func(name string, page bool, part int, itself bool) {
		if _, ok := at[name]; !ok {
			at[name] = len(out)
			out = append(out, NamedPart{Name: name, Itself: itself, Known: page})
		}
		n := &out[at[name]]
		n.Parts = append(n.Parts, part)
	}
	for i := range v.Parts {
		p := &v.Parts[i]
		own := s != nil && slices.Contains(p.Of, s.ID)
		name, page := d.partName(p, s)
		switch {
		case p.Name == "":
		case own && as == byItsName:
			add(s.Name, true, i+1, true)
		case own && as == byItsParts:
			add(name, page, i+1, true)
		case !own || p.Of[0] != s.ID:
			add(name, page, i+1, false)
		}
	}
	return out
}

// hueKey are the colours the drawing gave the parts of a picture, each with the names of what has
// it.
func (d *Desk) hueKey(v *body.View, s *body.Structure) (key []Hued) {
	parts := map[string][]*body.Part{} // the grey ones too, under no hue
	for i := range v.Parts {
		p := &v.Parts[i]
		if p.Hue != "" && parts[p.Hue] == nil {
			key = append(key, Hued{Hue: p.Hue})
		}
		parts[p.Hue] = append(parts[p.Hue], p)
	}
	for i, k := range key {
		if key[i].Words = hueWords[v.ID][k.Hue]; key[i].Words == "" {
			key[i].Words = d.wordsOfHue(parts, k.Hue, s)
		}
	}
	return key
}

// wordsOfHue names what has one of the colours of a picture: the structure that all its parts and
// no part of another colour belong to, else each of them.
func (d *Desk) wordsOfHue(parts map[string][]*body.Part, hue string, s *body.Structure) string {
	const most = 3
	var names []string
	for _, p := range parts[hue] {
		if name, _ := d.partName(p, s); !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	if len(names) == 1 {
		return names[0]
	}
	for _, id := range parts[hue][0].Of {
		if partsHeld(parts[hue], id) == len(parts[hue]) && !slices.ContainsFunc(otherParts(parts, hue), func(p *body.Part) bool { return slices.Contains(p.Of, id) }) {
			return d.Body.One(id).Name
		}
	}
	if len(names) > most {
		return strings.Join(names[:most], ", ") + " and more"
	}
	return strings.Join(names, ", ")
}

// partsHeld is how many of some parts belong to a structure; others are the parts that have not one of
// the colours.
func partsHeld(parts []*body.Part, id string) (n int) {
	for _, p := range parts {
		if slices.Contains(p.Of, id) {
			n++
		}
	}
	return n
}

func otherParts(parts map[string][]*body.Part, hue string) (out []*body.Part) {
	for h, some := range parts {
		if h != hue {
			out = append(out, some...)
		}
	}
	return out
}
