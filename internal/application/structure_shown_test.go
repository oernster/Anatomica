package application_test

import (
	"slices"
	"strings"
	"testing"

	. "anatomica/internal/application"
	"anatomica/internal/domain/body"
	"anatomica/internal/domain/tissues"
)

// FR-031, FR-046: every picture of every structure and system says what it is: its colours have
// words, what may be named has a name and a part, a borrowed one has nothing coloured and says that
// it is not the thing itself.
func TestEveryPictureSaysWhatItIs(t *testing.T) {
	t.Parallel()
	d := opened()
	borrowed, none := 0, 0
	checked := func(of string, p ThingShown) {
		for _, k := range p.Key {
			if k.Words == "" || k.Hue == "" {
				t.Errorf("%s: the colour %q is %q", of, k.Hue, k.Words)
			}
		}
		for _, n := range p.Names {
			if n.Name == "" || len(n.Parts) == 0 {
				t.Errorf("%s: a part has the name %q", of, n.Name)
			}
		}
	}
	for _, s := range d.Body.All() {
		seeStructure(d, s.ID)
		of := d.TheStructure()
		if len(of.Pictures) == 0 {
			none++
			same(t, s.ID+": its word", d.Head().Kind, "Sources")
		}
		for i, p := range of.Pictures {
			d.SeePicture(i)
			checked(s.ID, p)
			same(t, s.ID+" has a label", p.Label != "", true)
			same(t, s.ID+" is something", p.Nothing(), false)
			if p.Label == "Where it lies" {
				borrowed++
				same(t, s.ID+" is in the models", s.Alone, "")
				same(t, s.ID+" is coloured", len(p.Figure.Hues), 0)
				same(t, s.ID+" says so", strings.HasSuffix(p.Under[0], ". The models do not mark it apart."), true)
			}
		}
	}
	for _, tile := range d.TheSystems().Tiles {
		checked(tile.Name, tile.Shown)
	}
	same(t, "words alone", none, 53)
	same(t, "borrowed pictures", borrowed > 0 && none+borrowed <= 198, true)
}

// labels are the pictures of a structure by the words on the buttons to them.
func labels(of StructurePage) string {
	var out []string
	for _, p := range of.Pictures {
		out = append(out, p.Label+" "+p.Figure.View+p.Micrograph)
	}
	return joined(out)
}

// FR-041, FR-042: the biceps opens on the picture drawn for it, its two heads in their colours,
// then among its neighbours, then by itself. The heart opens on the figure of it.
func TestThePicturesOfAStructure(t *testing.T) {
	t.Parallel()
	d := opened()
	seeStructure(d, "biceps-brachii")
	of := d.TheStructure()
	same(t, "the biceps", labels(of), "Its parts biceps; Its neighbours arm_muscles; By itself one_biceps-brachii")
	same(t, "its heads", len(of.Pictures[0].Key), 2)
	same(t, "the first", of.Pictures[0].Key[0], Hued{Hue: "orange", Words: "Long head"})
	same(t, "among its neighbours", of.Pictures[1].Key[0], Hued{Hue: "orange", Words: "Biceps brachii"})
	seeStructure(d, "heart")
	of = d.TheStructure()
	same(t, "the heart", labels(of), "Its neighbours bp_heart_front; By itself one_heart")
	same(t, "what is said of it", joined(of.Pictures[0].Under), "In colour: the coronary arteries. The shape is from a clinical scan.")
	var known []string
	for _, n := range of.Pictures[0].Names {
		if n.Known {
			known = append(known, n.Name)
		}
	}
	same(t, "what is named on it", strings.Contains(joined(known), "Superior vena cava"), true)
	seeStructure(d, "ovarian-follicle")
	of = d.TheStructure()
	same(t, "an organ that neither model holds has no picture", len(of.Pictures), 0)
	same(t, "why", joined(of.Says), "Neither body model holds it.")
	seeStructure(d, "scrotum")
	of = d.TheStructure()
	same(t, "a borrowed one", joined(of.Pictures[0].Under), "It lies in: Pelvis and perineum. The models do not mark it apart.")
}

// FR-031: a part of something in the models borrows the picture of the whole.
func TestAPartBorrowsItsWhole(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, s := range d.Body.All() {
		if s.Alone != "" || len(s.PartOf) == 0 {
			continue
		}
		whole := d.Body.One(s.PartOf[0])
		p, ok := d.Borrowed(d.Body.One(s.ID))
		if whole.Alone == "" {
			continue
		}
		same(t, s.ID+" has one", ok, true)
		same(t, s.ID, p.Figure.View, whole.Alone)
		same(t, "said", p.Under[0], "Part of: "+whole.Name+". The models do not mark it apart.")
		return
	}
	t.Fatal("no part borrows a picture")
}

// FR-053, FR-054, FR-055: a photograph through the microscope says whose tissue it is, its stain and
// how long its bar is; what its source does not say is said to be not known, never guessed.
func TestAPhotographOfAStructure(t *testing.T) {
	t.Parallel()
	known := altered(func(of *Altered) {
		for i := range of.micrographs {
			if m := &of.micrographs[i]; m.Structure == "skin" {
				m.Guessed, m.Microscope, m.Bar, m.Stain = false, "light microscope", "0.1 mm", ""
			}
		}
	})
	for want, d := range map[string]desk{
		"The source does not name the microscope. Its size is not known.": opened(),
		"Seen through: light microscope. The bar in it is 0.1 mm long.":   known,
	} {
		seeStructure(d, "skin")
		p := d.TheStructure().Pictures[0]
		same(t, "seen through", p.Under[2], want)
		same(t, "whose", strings.HasPrefix(p.Under[1], "Tissue: the source does not say whose."), true)
		same(t, "its word", d.Head().Kind, "Microscope")
		same(t, "who took it", strings.HasPrefix(d.Head().Credit, "Photograph: "), true)
	}
}

// FR-011: a photograph of a structure that is kept apart is no picture on its page until the reader
// asks for it; what stands in its place has its name.
func TestAPhotographKeptApart(t *testing.T) {
	t.Parallel()
	d := altered(func(of *Altered) {
		at := slices.IndexFunc(of.micrographs, func(m tissues.Micrograph) bool { return m.Structure == "skin" })
		of.micrographs[at].Apart = true
	})
	seeStructure(d, "skin")
	p := d.TheStructure().Pictures[0]
	same(t, "no photograph", p.Micrograph, "")
	same(t, "its name", p.Apart.Name, "Skin")
	same(t, "it is something", p.Nothing(), false)
	same(t, "its word", d.Head().Kind, "Sources")
	d.ShowOne()
	same(t, "asked for", d.TheStructure().Pictures[0].Micrograph != "", true)
}

// FR-031, NFR-COLOUR-001: a colour that many parts have is told by the first three of them.
func TestAColourOfManyParts(t *testing.T) {
	t.Parallel()
	d := altered(func(of *Altered) {
		at := slices.IndexFunc(of.views, func(v body.View) bool { return v.ID == of.systems[of.system("nervous")].View })
		parts := slices.Clone(of.views[at].Parts)
		for i := range parts {
			parts[i].Hue, parts[i].Of = "red", nil
		}
		of.views[at].Parts = parts
	})
	seeSystem(d, "nervous")
	key := d.TheSystem().Shown.Key
	same(t, "one colour", len(key), 1)
	same(t, "its words", strings.HasSuffix(key[0].Words, " and more") && strings.Count(key[0].Words, ", ") == 2, true)
}
