package application

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"

	"anatomica/internal/domain/body"
	"anatomica/internal/domain/things"
)

// RegionPage is one region of the body (FR-038): its layers one behind the other, from which side
// they are seen, what is told, how many structures there are with a few of them. Touched says that
// what is told is of a part that the reader touched.
type RegionPage struct {
	Layers  []RegionLayer
	Seen    string
	Chosen  Chosen
	Touched bool
	Counted string
	Some    []things.Ref
	Names   []string
}

// RegionLayer is one of its pictures; Keys say what its colours stand for.
type RegionLayer struct {
	Name   string
	Figure Figure
	Keys   []Key
}

// regionHue is the colour of the part touched, whose name is under the pictures.
const regionHue, regionTouched = "orange", "the part touched"

// regionNames are the structures that stand first on the page of a region: those its article
// or its pictures tell most of. One the data do not place there is left out.
var regionNames = map[string][]string{
	"head-neck":       {"skull", "mandible", "tooth", "brain", "eye", "nose", "tongue", "sternocleidomastoid"},
	"thorax":          {"heart", "lung", "trachea", "thymus", "diaphragm", "sternum", "rib", "aorta"},
	"abdomen":         {"stomach", "liver", "small-intestine", "large-intestine", "pancreas", "spleen", "kidney", "gallbladder"},
	"pelvis-perineum": {"bony-pelvis", "urinary-bladder", "rectum", "uterus", "prostate-gland", "ovary", "sacrum", "hip-joint"},
	"back":            {"vertebral-column", "thoracic-vertebra", "lumbar-vertebra", "sacrum", "spinal-cord", "intervertebral-disk", "cervical-vertebra", "atlas"},
	"upper-limb":      {"humerus", "radius", "ulna", "scapula", "deltoid", "biceps-brachii", "triceps-brachii", "elbow-joint"},
	"lower-limb":      {"femur", "tibia", "patella", "fibula", "knee-joint", "gluteus-maximus", "gastrocnemius", "femoral-vein"},
}

// TheRegion is the one showing.
func (d *Desk) TheRegion() RegionPage {
	at := d.page.Body
	r := d.Body.Regions.One(at.Region)
	here := d.Body.At(r.ID)
	of := RegionPage{Chosen: d.chosenInRegion(), Touched: at.InRegion != "", Counted: atlas.HowMany(len(here), "structure") + " of the " + lowered(r.Name)}
	for i, l := range r.Layers {
		layer := RegionLayer{Name: l.Name, Figure: d.FigureOf(l.View), Keys: d.keysOf(l.View)}
		if of.Touched && i == at.Depth {
			layer.Figure = d.filled(l.View, of.Chosen, regionHue)
			layer.Keys = []Key{{regionHue, regionTouched}}
		}
		of.Layers = append(of.Layers, layer)
	}
	of.Seen = seenFrom(d.Body.Views.One(r.Layers[0].View).Seen)
	for _, id := range regionNames[r.ID] {
		if slices.ContainsFunc(here, func(s *body.Structure) bool { return s.ID == id }) {
			of.Some = append(of.Some, things.Ref{Kind: things.Structure, ID: id})
		}
	}
	for _, s := range of.Some {
		of.Names = append(of.Names, d.NameOf(s))
	}
	return of
}

// seenFrom says from which side the pictures of a region are seen and which side of the body is
// where (FR-029).
func seenFrom(side body.Side) string {
	const apart = " Each has a scale of its own."
	switch side {
	case body.Front:
		return "Seen from the front: the body's right is on the left of each picture." + apart
	case body.Back:
		return "Seen from the back: the body's left is on the left of each picture." + apart
	}
	return "Seen from the body's left side." + apart
}

// chosenInRegion is the part touched, else the structure whose words tell of the region.
func (d *Desk) chosenInRegion() Chosen {
	at := d.page.Body
	r := d.Body.Regions.One(at.Region)
	if n := d.numberOf(r.Layers[at.Depth].View, at.InRegion); n > 0 {
		return d.touched(r.Layers[at.Depth].View, n)
	}
	return d.telling(r.Tells)
}

// ofVessels is in the ID of every picture of the vessels, whose colours are too many to name one by one.
const ofVessels = "vessels"

// keysOf says what the colours of a region's picture stand for: the names of the structures that
// have each, in the order of the parts. Where every red vessel is an artery the heart is not in it.
func (d *Desk) keysOf(view string) (keys []Key) {
	parts := d.Body.Views.One(view).Parts
	if strings.Contains(view, ofVessels) {
		if slices.ContainsFunc(parts, func(p body.Part) bool { return p.Hue == vesselKeys[0].Hue && strings.HasPrefix(p.Name, "Wall of ") }) {
			return vesselKeys
		}
		return vesselKeys[1:]
	}
	for i, p := range parts {
		if p.Hue == "" {
			continue
		}
		name := lowered(d.touched(view, i+1).Name)
		at := slices.IndexFunc(keys, func(k Key) bool { return k.Hue == p.Hue })
		switch {
		case at < 0:
			keys = append(keys, Key{p.Hue, name})
		case !slices.Contains(strings.Split(keys[at].Words, ", "), name):
			keys[at].Words += ", " + name
		}
	}
	return keys
}

// BodyListing is a list in the place of a picture (FR-028): what it is of, its lines and what
// each opens. Kind and Credit are those of the names, which are of sources and not of the model.
type BodyListing struct {
	Kind, Credit string
	Title, Says  string
	Names        []string
	Of           []things.Ref
	Back         string // what the button to the picture says
}

// namesCredit is under every list of names.
const namesCredit = "Names: Uberon, FMA, Human Reference Atlas."

// lines fills a list with things by their names.
func (d *Desk) lines(l *BodyListing, of []things.Ref) {
	slices.SortFunc(of, func(a, b things.Ref) int {
		return cmp.Or(cmp.Compare(d.NameOf(a), d.NameOf(b)), cmp.Compare(a.ID, b.ID))
	})
	for _, r := range of {
		l.Names, l.Of = append(l.Names, d.NameOf(r)), append(l.Of, r)
	}
}

// ListBody is every structure of the picture showing; of a region every one that belongs to it,
// then those its pictures hold besides.
func (d *Desk) ListBody() BodyListing {
	at := d.page.Body
	if at.View != OneRegion {
		in := d.InFigure(d.bodyShowing())
		l := BodyListing{Kind: sourced, Credit: namesCredit, Title: at.Layer.String(), Back: "The picture", Says: atlas.HowMany(len(in), "structure") + " in the picture: " + d.FigureOf(d.bodyShowing()).Caption + "."}
		d.lines(&l, in)
		return l
	}
	r := d.Body.Regions.One(at.Region)
	l := BodyListing{Kind: sourced, Credit: namesCredit, Title: r.Name, Back: "The pictures"}
	var here, besides []things.Ref
	for _, s := range d.Body.At(r.ID) {
		here = append(here, things.Ref{Kind: things.Structure, ID: s.ID})
	}
	for _, layer := range r.Layers {
		for _, of := range d.InFigure(layer.View) {
			if !slices.Contains(here, of) && !slices.Contains(besides, of) {
				besides = append(besides, of)
			}
		}
	}
	l.Says = atlas.HowMany(len(here), "structure") + " of the " + lowered(r.Name)
	if len(besides) > 0 {
		l.Says += fmt.Sprintf(", then %d more that its pictures show", len(besides))
	}
	l.Says += "."
	d.lines(&l, here)
	d.lines(&l, besides)
	return l
}

// ListRegions is all of them, each with how many structures it has.
func (d *Desk) ListRegions() BodyListing {
	l := BodyListing{Kind: sourced, Credit: namesCredit, Title: "Regions", Back: "The whole body", Says: "A structure may stand in several regions or in none."}
	for _, r := range d.Body.Regions.All() {
		l.Names = append(l.Names, r.Name+": "+atlas.HowMany(len(d.Body.At(r.ID)), "structure"))
		l.Of = append(l.Of, things.Ref{Kind: things.Region, ID: r.ID})
	}
	return l
}
