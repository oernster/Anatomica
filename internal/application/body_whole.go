package application

import (
	"slices"
	"strings"

	"anatomica/internal/domain/body"
	"anatomica/internal/domain/things"
)

// BodyPage is one layer of the whole body (FR-025). Closer are the numbers of the parts its
// picture is drawn closer round, none where the whole figure is shown.
type BodyPage struct {
	Layer       Layer
	Back        bool
	Figure      Figure
	Closer      []int
	Left, Right []Beside
	Chosen      Chosen
	Keys        []Key
	Note        string
}

// Beside is a name beside a figure, joined to its part: Parts are the numbers of that.
type Beside struct {
	Of    things.Ref
	Name  string
	Parts []int
}

// Chosen is the part of a figure that a page tells of. Of is the structure it opens; its ID is
// empty where the app has no page of it. Told are the sentences of its sources in their order.
type Chosen struct {
	Of   things.Ref
	Name string
	Told []string
}

// Opens reports whether there is a page of it.
func (c Chosen) Opens() bool { return c.Of.ID != "" }

// Key says in words what a colour of a picture stands for (NFR-COLOUR-004).
type Key struct{ Hue, Words string }

// named are the structures whose names stand beside a picture: among the largest seen in it. Those
// at its left edge are joined to a part in that half where there is one.
type named struct{ left, right []string }

// laid is what a layer shows of its own: from each side the names and the structure told of until
// another is touched; the colour of the one touched; the system whose gaps in the models are told
// under it (FR-031); whether it is seen closer than the whole figure.
var laid = [Layers]struct {
	front, back    named
	before, behind string
	hue, system    string
	closer         bool
}{
	Bones: {
		front:  named{[]string{"clavicle", "humerus", "radius", "ulna", "bony-pelvis", "patella", "fibula"}, []string{"mandible", "sternum", "femur", "tibia", "sacrum"}},
		back:   named{[]string{"parietal-bone", "scapula", "ulna", "radius", "bony-pelvis", "fibula"}, []string{"occipital-bone", "humerus", "lumbar-vertebra", "sacrum", "femur", "tibia", "calcaneus"}},
		before: "femur", behind: "femur", hue: "orange", system: "skeletal",
	},
	Muscles: {
		front:  named{[]string{"deltoid", "biceps-brachii", "brachialis-muscle", "sartorius-muscle", "gastrocnemius"}, []string{"trapezius-muscle", "pectoralis-major", "external-oblique-muscle", "biceps-femoris", "tibialis-anterior", "soleus-muscle"}},
		back:   named{[]string{"trapezius-muscle", "triceps-brachii", "gluteus-maximus", "soleus-muscle"}, []string{"deltoid", "external-oblique-muscle", "biceps-femoris", "gastrocnemius"}},
		before: "pectoralis-major", behind: "gastrocnemius", hue: "red", system: "muscular",
	},
	Vessels: {
		front:  named{[]string{"internal-jugular-vein", "pulmonary-vein", "radial-artery", "common-iliac-artery", "femoral-vein"}, []string{"subclavian-vein", "abdominal-aorta", "ulnar-artery", "femoral-artery", "great-saphenous-vein"}},
		back:   named{[]string{"pulmonary-vein", "radial-artery", "femoral-vein", "popliteal-artery"}, []string{"aorta", "ulnar-artery", "femoral-artery", "great-saphenous-vein"}},
		before: "femoral-artery", behind: "popliteal-artery", hue: "orange", system: "lymphatic-immune",
	},
	Organs: {
		front:  named{[]string{"trachea", "liver", "ascending-colon", "urinary-bladder"}, []string{"heart", "stomach", "spleen", "small-intestine"}},
		back:   named{[]string{"stomach", "spleen", "descending-colon", "urinary-bladder"}, []string{"heart", "liver", "kidney", "ascending-colon", "rectum"}},
		before: "liver", behind: "liver", hue: "orange", system: "respiratory", closer: true,
	},
	Brain: {
		front:  named{[]string{"telencephalon", "optic-nerve", "medulla-oblongata"}, []string{"precentral-gyrus", "cerebellum", "pons"}},
		back:   named{[]string{"occipital-lobe", "medulla-oblongata"}, []string{"telencephalon", "postcentral-gyrus", "cerebellum"}},
		before: "telencephalon", behind: "cerebellum", hue: "orange", system: "nervous", closer: true,
	},
}

// What the colours that a whole layer has stand for. Red is of two things on the vessels.
var (
	vesselKeys = []Key{{"red", "heart"}, {"red", "arteries"}, {"blue", "veins"}}
	layerKeys  = map[Layer][]Key{
		Vessels: vesselKeys,
		Organs:  {{"cyan", "airways"}, {"red", "heart"}, {"orange", "liver"}, {"yellow", "stomach"}, {"purple", "spleen"}, {"green", "gut"}, {"blue", "kidneys, bladder"}},
		Brain:   {{"purple", "brain"}, {"yellow", "nerves"}},
	}
)

// TheBody is the layer showing: in the colours of its drawing until a part is touched, which then
// has the only one.
func (d *Desk) TheBody() BodyPage {
	at := d.page.Body
	view, own := at.Layer.View(at.Back), laid[at.Layer]
	v, names := d.Body.Views.One(view), own.front
	if at.Back {
		names = own.back
	}
	of := BodyPage{Layer: at.Layer, Back: at.Back, Figure: d.FigureOf(view), Left: d.beside(v, names.left), Right: d.beside(v, names.right), Chosen: d.chosenOnBody(), Note: d.gapsOf(own.system)}
	for _, k := range layerKeys[at.Layer] {
		if slices.ContainsFunc(v.Parts, func(p body.Part) bool { return p.Hue == k.Hue }) {
			of.Keys = append(of.Keys, k)
		}
	}
	if at.Part != "" || len(of.Keys) == 0 {
		of.Figure, of.Keys = d.filled(view, of.Chosen, own.hue), nil
	}
	if own.closer {
		for n := range v.Hues() {
			of.Closer = append(of.Closer, n)
		}
		slices.Sort(of.Closer)
	}
	return of
}

// gapsOf is what the model does not hold of a system, else that no size is anybody's own. A layer shows
// one of the models, so that what the data say of the teaching models is said of it.
func (d *Desk) gapsOf(system string) string {
	if s := d.Body.Systems.One(system); s != nil && s.Lacks != "" {
		for _, models := range []string{"The teaching models have ", "The models have "} {
			if rest, plain := strings.CutPrefix(s.Lacks, models); plain {
				return "This model has " + rest
			}
		}
		return s.Lacks
	}
	return "The size is the model's and nobody's own."
}

// beside are the names of some structures with their parts in a picture; one that is not in it is
// left out.
func (d *Desk) beside(v *body.View, ids []string) (out []Beside) {
	for _, id := range ids {
		of := things.Ref{Kind: things.Structure, ID: id}
		if parts, name := v.Holding(id), d.NameOf(of); len(parts) > 0 && name != "" {
			out = append(out, Beside{Of: of, Name: name, Parts: parts})
		}
	}
	return out
}

// bodyShowing is the picture of the layer showing; in a region that of the one touched last.
func (d *Desk) bodyShowing() string {
	at := d.page.Body
	if at.View == OneRegion {
		return d.Body.Regions.One(at.Region).Layers[at.Depth].View
	}
	return at.Layer.View(at.Back)
}

// numberOf is the first part of a picture with a name; 0 for none.
func (d *Desk) numberOf(view, name string) int {
	if name == "" {
		return 0
	}
	return 1 + slices.IndexFunc(d.Body.Views.One(view).Parts, func(p body.Part) bool { return p.Name == name })
}

// chosenOnBody is the part touched on the whole figure, else the structure its layer starts with.
func (d *Desk) chosenOnBody() Chosen {
	at := d.page.Body
	if n := d.numberOf(at.Layer.View(at.Back), at.Part); n > 0 {
		return d.touched(at.Layer.View(at.Back), n)
	}
	if at.Back {
		return d.telling(laid[at.Layer].behind)
	}
	return d.telling(laid[at.Layer].before)
}

// touched is what a page tells of the part of a picture with a number (FR-026).
func (d *Desk) touched(view string, number int) Chosen {
	of, _ := d.PartOf(view, number)
	if of.Structure.ID == "" {
		return Chosen{Name: of.Name}
	}
	return d.telling(of.Structure.ID)
}

// telling is what a page tells of a structure.
func (d *Desk) telling(id string) Chosen {
	c := Chosen{Of: things.Ref{Kind: things.Structure, ID: id}}
	c.Name = d.NameOf(c.Of)
	for _, w := range d.WordsOf(c.Of) {
		c.Told = append(c.Told, w.Sentences...)
	}
	return c
}

// filled is a picture with what is chosen in one flat colour and everything else grey.
func (d *Desk) filled(view string, of Chosen, hue string) Figure {
	if of.Opens() {
		return d.Pointing(view, of.Of.ID, hue)
	}
	v, hues := d.Body.Views.One(view), map[int]string{}
	for i, p := range v.Parts {
		if p.Name == of.Name {
			hues[i+1] = hue
		}
	}
	return figureOf(v, hues)
}

// Named reports whether a part of a picture has a name, as one has to that a touch may mean
// (FR-027).
func (d *Desk) Named(view string) func(number int) bool {
	return func(number int) bool {
		of, _ := d.PartOf(view, number)
		return of.Name != ""
	}
}

// ShowLayer shows a layer of the whole body from the side it was seen; ShowSide the same layer
// from the front or from the back. A part touched stays chosen where it is in both.
func (d *Desk) ShowLayer(l Layer)  { d.page.Body.Layer = l; d.keepTouched() }
func (d *Desk) ShowSide(back bool) { d.page.Body.Back = back; d.keepTouched() }

func (d *Desk) keepTouched() {
	if at := &d.page.Body; d.numberOf(at.Layer.View(at.Back), at.Part) == 0 {
		at.Part = ""
	}
}

// TouchBody chooses the part with a number on the whole figure; TouchRegion on the picture of a
// layer of the region showing. 0 is no part and leaves the page as it is.
func (d *Desk) TouchBody(number int) {
	if of, there := d.PartOf(d.bodyShowing(), number); there {
		d.page.Body.Part = of.Name
	}
}

func (d *Desk) TouchRegion(depth, number int) {
	at := &d.page.Body
	if of, there := d.PartOf(d.Body.Regions.One(at.Region).Layers[depth].View, number); there {
		at.Depth, at.InRegion = depth, of.Name
	}
}

// lowered is a name as it stands within a sentence.
func lowered(name string) string {
	first := min(1, len(name))
	return strings.ToLower(name[:first]) + name[first:]
}
