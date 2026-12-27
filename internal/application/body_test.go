package application_test

import (
	"slices"
	"strings"
	"testing"

	. "anatomica/internal/application"
	"anatomica/internal/domain/things"
)

// numberOf is the first part of a picture whose name holds some words; 0 for none.
func numberOf(d desk, view, name string) int {
	for i, p := range d.Body.Views.One(view).Parts {
		if strings.Contains(p.Name, name) {
			return i + 1
		}
	}
	return 0
}

// eachLayer runs a test over every layer from both sides, each on a desk of its own.
func eachLayer(test func(d desk, l Layer, back bool)) {
	for l := range Layers {
		for _, back := range []bool{false, true} {
			d := opened()
			d.Show(Body)
			d.ShowLayer(l)
			d.ShowSide(back)
			test(d, l, back)
		}
	}
}

// FR-025, FR-026: every layer from both sides has names on both sides of the figure, each with parts
// of it and a page that opens; it tells of one of its structures, which has a page as well.
func TestEveryLayer(t *testing.T) {
	t.Parallel()
	eachLayer(func(d desk, l Layer, back bool) {
		of := d.TheBody()
		same(t, "the layer", of.Layer == l && of.Back == back && of.Figure.View == l.View(back), true)
		const least = 2
		same(t, l.String()+" has names on both sides", len(of.Left) >= least && len(of.Right) >= least, true)
		v := d.Body.Views.One(of.Figure.View)
		seen := map[things.Ref]bool{}
		for _, b := range append(of.Left, of.Right...) {
			same(t, b.Name+" comes once and is in the picture", !seen[b.Of] && slices.Equal(b.Parts, v.Holding(b.Of.ID)), true)
			seen[b.Of] = true
			d.See(b.Of)
			same(t, "what it opens", d.Head().Title, b.Name)
			d.Show(Body)
		}
		same(t, l.String()+" tells of a structure", of.Chosen.Opens() && len(of.Chosen.Told) > 0 && len(v.Holding(of.Chosen.Of.ID)) > 0, true)
		same(t, "it is drawn closer", len(of.Closer) > 0, l == Organs || l == Brain)
	})
}

// NFR-COLOUR-004: a colour that a layer has is said in words, with none said that it has not.
func TestTheColoursOfALayer(t *testing.T) {
	t.Parallel()
	eachLayer(func(d desk, l Layer, back bool) {
		of := d.TheBody()
		said, has := map[string]bool{}, map[string]bool{}
		for _, k := range of.Keys {
			said[k.Hue] = true
		}
		for _, hue := range of.Figure.Hues {
			has[hue] = true
		}
		if len(of.Keys) == 0 {
			same(t, l.String()+" has the colour of what is told", len(has), 1)
			return
		}
		same(t, l.String()+" has as many colours as words", len(said), len(has))
		for hue := range has {
			same(t, hue+" is said", said[hue], true)
		}
	})
}

// FR-026: a touch on the left femur names the femur, fills it in one colour and offers its page.
func TestTouchingTheLeftFemur(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Body)
	d.ShowLayer(Vessels)
	d.TouchBody(numberOf(d, "vessels_front", "eft femur"))
	of := d.TheBody()
	same(t, "its name", of.Chosen.Name, "Femur")
	same(t, "its page", of.Chosen.Of, things.Ref{Kind: things.Structure, ID: "femur"})
	same(t, "no other colour is left to say", len(of.Keys), 0)
	for n, hue := range of.Figure.Hues {
		part, _ := d.PartOf(of.Figure.View, n)
		same(t, "what is coloured", part.Structure.ID == "femur" && hue == "orange", true)
	}
}

// FR-026: what is touched stays chosen from the other side; a layer without it tells of its own.
func TestATouchStays(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Body)
	d.ShowLayer(Vessels)
	d.TouchBody(d.Body.Views.One("vessels_front").Holding("femoral-vein")[0])
	d.ShowSide(true)
	same(t, "from the back", d.TheBody().Chosen.Name, "Femoral vein")
	d.ShowLayer(Muscles)
	same(t, "in a layer without it", d.TheBody().Chosen.Name, "Gastrocnemius")
}

// FR-026, FR-027: a part the app has no page of is named and coloured alone; the paper is no part.
func TestTouchingAPartWithNoPage(t *testing.T) {
	t.Parallel()
	found := false
	eachLayer(func(d desk, _ Layer, _ bool) {
		view := d.TheBody().Figure.View
		for i, p := range d.Body.Views.One(view).Parts {
			if p.Name == "" || len(p.Of) > 0 {
				continue
			}
			found = true
			same(t, "it may be meant", d.Named(view)(i+1), true)
			d.TouchBody(i + 1)
			of := d.TheBody()
			same(t, "its name", of.Chosen.Name, p.Name)
			same(t, p.Name+" has no page", of.Chosen.Opens(), false)
			same(t, p.Name+" is coloured", of.Figure.Hues[i+1] != "", true)
			before := d.Page()
			d.TouchBody(0)
			same(t, "after a touch on the paper", d.Page(), before)
			same(t, "the paper may not be meant", d.Named(view)(0), false)
			return
		}
	})
	same(t, "there is one", found, true)
}

// FR-031: the layer of the brain says that most nerves are missing; that of the vessels that the
// lymph vessels and nodes are; each other one what its system lacks or that the size is nobody's.
func TestWhatALayerLacks(t *testing.T) {
	t.Parallel()
	for l, want := range map[Layer]string{
		Bones: "The size is the model's and nobody's own.", Muscles: "This model has no latissimus dorsi.", Vessels: "This model has no lymph vessels and no lymph nodes.",
		Organs: "This model has no lungs, only their airways.", Brain: "The models lack most nerves.",
	} {
		d := opened()
		d.Show(Body)
		d.ShowLayer(l)
		same(t, l.String(), d.TheBody().Note, want)
	}
}

// FR-028: the list of every layer opens each structure that its picture holds.
func TestTheListOfALayer(t *testing.T) {
	t.Parallel()
	eachLayer(func(d desk, l Layer, back bool) {
		of := d.ListBody()
		same(t, "its heading", of.Title, l.String())
		same(t, "in the order of the names", slices.IsSorted(of.Names), true)
		for _, r := range d.InFigure(l.View(back)) {
			same(t, r.ID+" is in it", slices.Contains(of.Of, r), true)
		}
		for i, r := range of.Of {
			d.See(r)
			same(t, "what a line opens", d.Head().Title, of.Names[i])
		}
	})
}

// FR-002, FR-003, FR-006: a page of the body names its model and the source of its words; a bookmark
// tells one layer from another.
func TestWhatStandsRoundABody(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Body)
	same(t, "the credit of a layer", d.Head().Credit, "Model: BodyParts3D, © DBCLS, CC BY 4.0. Words: Wikipedia, CC BY-SA 4.0.")
	d.ShowLayer(Muscles)
	d.ShowSide(true)
	d.Keep()
	rows, _ := d.Bookmarks()
	same(t, "a bookmark", rows[0].Name, "The body: Muscles, back")
	d.ShowSide(false)
	d.Keep()
	rows, _ = d.Bookmarks()
	same(t, "another", rows[0].Name, "The body: Muscles, front")
	d.See(things.Ref{Kind: things.Region, ID: "thorax"})
	same(t, "the credit of the man", d.Head().Credit, "Model: Voxel-Man, Visible Human, CC BY. Words: Wikipedia, CC BY-SA 4.0. The size is that of one man.")
	d.See(things.Ref{Kind: things.Region, ID: "back"})
	same(t, "that of the models", d.Head().Credit, "Model: BodyParts3D, © DBCLS, CC BY 4.0. Words: Wikipedia, CC BY-SA 4.0. The size is the model's.")
}

// FR-006: a kept part or layer of a region that is no longer there is left out, its page is not.
func TestAKeptTouch(t *testing.T) {
	t.Parallel()
	const far = 9
	for what, c := range map[string]struct{ at, want BodyAt }{
		"no such part":              {BodyAt{Part: "none"}, BodyAt{}},
		"no such layer of a region": {BodyAt{View: OneRegion, Region: "thorax", Depth: far, InRegion: "Sternum"}, BodyAt{View: OneRegion, Region: "thorax"}},
		"no such part of a region":  {BodyAt{View: OneRegion, Region: "thorax", Depth: 1, InRegion: "none"}, BodyAt{View: OneRegion, Region: "thorax", Depth: 1}},
	} {
		d := opened(Page{Subject: Body, Body: c.at})
		d.Return(0)
		same(t, what, d.Page().Body, c.want)
	}
}

// FR-032, FR-034: the origin of both bodies says what the rule asks for; it leads to the moment of
// the Visible Human, which is kept apart (FR-011).
func TestWhereTheBodiesComeFrom(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeOrigin()
	of := d.TheOrigin()
	for i, asked := range [][]string{{"Japan", "plastic", "clinical", "textbooks", "heart comes from a scan", "mirrored", "many ERRORS"}, {"One man", "executed", "National Library of Medicine", "timeline"}} {
		said := strings.Join(of.Bodies[i].Says, " ")
		for _, words := range asked {
			same(t, of.Bodies[i].Name+" says "+words, strings.Contains(said, words), true)
		}
		same(t, "its picture", strings.HasSuffix(of.Bodies[i].Figure.Caption, of.Bodies[i].Seen), true)
	}
	for _, words := range []string{"size", "shape", "vessels run", "set of models", "one man"} {
		same(t, "it says "+words, strings.Contains(of.Words, words), true)
	}
	d.SeeVisibleHuman()
	at, _ := d.Page().Shown()
	same(t, "the moment", at, things.Ref{Kind: things.Moment, ID: "the-visible-human"})
	_, apart := d.Hidden()
	same(t, "it is kept apart", apart, true)
}
