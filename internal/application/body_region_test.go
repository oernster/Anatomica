package application_test

import (
	"slices"
	"strings"
	"testing"

	"anatomica/internal/domain/body"
	"anatomica/internal/domain/things"
)

// eachRegion runs a test over all seven, each on a desk of its own.
func eachRegion(test func(d desk, r *body.Region)) {
	for _, r := range opened().Body.Regions.All() {
		d := opened()
		d.See(things.Ref{Kind: things.Region, ID: r.ID})
		test(d, d.Body.Regions.One(r.ID))
	}
}

// FR-038: the thorax shows ribs, lungs and heart as three layers of the Visible Human.
func TestTheThorax(t *testing.T) {
	t.Parallel()
	d := opened()
	d.See(things.Ref{Kind: things.Region, ID: "thorax"})
	of := d.TheRegion()
	var names []string
	for _, l := range of.Layers {
		names = append(names, l.Name)
		same(t, l.Name+" is of the man", d.Body.Views.One(l.Figure.View).Body, body.Man)
	}
	same(t, "its layers", strings.Join(names, ", "), "Ribs and sternum, Lungs, Heart")
	same(t, "how many structures", of.Counted, "60 structures of the thorax")
	same(t, "what is told of first", of.Chosen.Name, "Rib cage")
	same(t, "from which side", of.Seen, "Seen from the front: the body's right is on the left of each picture. Each has a scale of its own.")
}

// FR-029, FR-030, FR-038: each of the seven regions has its layers, all of one body and from one
// side, which the page says; its structures are of that region.
func TestEveryRegion(t *testing.T) {
	t.Parallel()
	const layers, some = 3, 8
	regions := 0
	eachRegion(func(d desk, r *body.Region) {
		regions++
		of := d.TheRegion()
		same(t, r.Name+"'s layers", len(of.Layers), layers)
		first := d.Body.Views.One(of.Layers[0].Figure.View)
		for _, l := range of.Layers {
			v := d.Body.Views.One(l.Figure.View)
			same(t, l.Name+" in "+r.Name, v.Body == first.Body && v.Seen == first.Seen, true)
		}
		want := map[body.Side]string{body.Front: "Seen from the front: ", body.Back: "Seen from the back: ", body.Left: "Seen from the body's left side."}[first.Seen]
		same(t, r.Name+" says its side", want != "" && strings.HasPrefix(of.Seen, want), true)
		same(t, r.Name+" tells of a structure", of.Chosen.Opens() && len(of.Chosen.Told) > 0 && !of.Touched, true)
		same(t, r.Name+" shows some", len(of.Some) == some && len(of.Names) == some, true)
		for _, s := range of.Some {
			same(t, s.ID+" is there", slices.ContainsFunc(d.Body.At(r.ID), func(at *body.Structure) bool { return at.ID == s.ID }), true)
		}
	})
	same(t, "how many regions", regions, 7)
}

// NFR-COLOUR-004: every colour of a region's picture is said in words; red vessels are the heart's
// only where the picture holds it.
func TestTheColoursOfARegion(t *testing.T) {
	t.Parallel()
	eachRegion(func(d desk, r *body.Region) {
		for _, l := range d.TheRegion().Layers {
			said := map[string]bool{}
			heart, walls := false, false
			for _, k := range l.Keys {
				said[k.Hue] = k.Words != ""
				heart = heart || k.Words == "heart"
			}
			for n, hue := range l.Figure.Hues {
				same(t, r.Name+", "+l.Name+": "+hue, said[hue], true)
				if part, _ := d.PartOf(l.Figure.View, n); strings.HasPrefix(part.Name, "Wall of ") {
					walls = true
				}
			}
			if l.Name == "Vessels" {
				same(t, r.Name+" names the heart where its walls are", heart, walls)
			}
			if r.ID == "lower-limb" || r.ID == "head-neck" {
				same(t, r.Name+" holds no heart", heart, false)
			}
		}
	})
}

// FR-026, FR-027: a part touched on a layer of a region is named, coloured on that layer alone and
// opens; a touch on the paper changes nothing.
func TestTouchingARegion(t *testing.T) {
	t.Parallel()
	d := opened()
	d.See(things.Ref{Kind: things.Region, ID: "lower-limb"})
	d.TouchRegion(1, 0)
	same(t, "after a touch on the paper", d.TheRegion().Touched, false)
	const depth = 2
	d.TouchRegion(depth, numberOf(d, d.TheRegion().Layers[depth].Figure.View, "eft femur"))
	of := d.TheRegion()
	same(t, "it is touched", of.Touched && of.Chosen.Opens(), true)
	same(t, "its name", of.Chosen.Name, "Femur")
	same(t, "the word for its colour", len(of.Layers[depth].Keys) == 1 && of.Layers[depth].Keys[0].Words == "the part touched", true)
	same(t, "the other layers", len(of.Layers[0].Figure.Hues), 0)
}

// FR-028: the list of a region opens every structure of it and every other one its pictures hold.
func TestTheListOfARegion(t *testing.T) {
	t.Parallel()
	eachRegion(func(d desk, r *body.Region) {
		of := d.ListBody()
		same(t, "its heading", of.Title, r.Name)
		here := len(d.Body.At(r.ID))
		same(t, r.Name+": those of it first, then the others", slices.IsSorted(of.Names[:here]) && slices.IsSorted(of.Names[here:]), true)
		same(t, r.Name+" says that there are others", strings.Contains(of.Says, " more that its pictures show"), len(of.Of) > here)
		seen := map[things.Ref]bool{}
		for i, s := range of.Of {
			same(t, s.ID+" comes once", seen[s], false)
			seen[s] = true
			same(t, "its name", d.NameOf(s), of.Names[i])
		}
		for _, l := range r.Layers {
			for _, s := range d.InFigure(l.View) {
				same(t, s.ID+" is in the list", seen[s], true)
			}
		}
	})
}

// FR-038: all seven are in one list with how many structures each has.
func TestTheListOfTheRegions(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeRegions()
	of := d.ListRegions()
	same(t, "how many", len(of.Of), 7)
	for i, r := range of.Of {
		d.See(r)
		same(t, "a line", of.Names[i], d.Head().Title+": "+strings.Split(d.TheRegion().Counted, " of the ")[0])
	}
}
