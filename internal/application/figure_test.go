package application_test

import (
	"strings"
	"testing"

	. "anatomica/internal/application"
	"anatomica/internal/domain/things"
)

// FR-029, FR-030: every picture of a model says from which side it is seen and whose body it is;
// one from the front has the body's right at its left edge.
func TestEveryPictureOfAModel(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, v := range d.Body.Views.All() {
		f := d.FigureOf(v.ID)
		same(t, v.ID+" says whose body", f.Credit == "BodyParts3D, © DBCLS, CC BY 4.0" && v.Body == "teaching" || f.Credit == "Voxel-Man, Visible Human, CC BY" && v.Body == "man", true)
		switch v.Seen {
		case "front":
			same(t, v.ID, strings.HasSuffix(f.Caption, "seen from the front") && f.Right == "right" && f.Left == "left", true)
		case "back":
			same(t, v.ID, strings.HasSuffix(f.Caption, "seen from the back") && f.Right == "left" && f.Left == "right", true)
		default:
			same(t, v.ID, strings.HasSuffix(f.Caption, "seen from its left side") && f.Right == "" && f.Left == "", true)
		}
	}
}

// FR-025: each layer has a picture from the front and one from the back.
func TestTheLayers(t *testing.T) {
	t.Parallel()
	d := opened()
	for l := range Layers {
		for back, seen := range map[bool]string{false: "front", true: "back"} {
			v := d.Body.Views.One(l.View(back))
			same(t, l.String(), v != nil && string(v.Seen) == seen, true)
		}
	}
}

// FR-026, FR-028: a part of a picture names itself and the structure it opens; the list of a
// picture has each structure once.
func TestThePartsOfAPicture(t *testing.T) {
	t.Parallel()
	d := opened()
	femur := things.Ref{Kind: things.Structure, ID: "femur"}
	found := 0
	for i := range d.Body.Views.One("bones_front").Parts {
		if of, _ := d.PartOf("bones_front", i+1); of.Structure == femur {
			found++
			same(t, "its name", strings.Contains(of.Name, "femur"), true)
		}
	}
	same(t, "both femurs", found, 2)
	_, there := d.PartOf("bones_front", 0)
	same(t, "the paper", there, false)
	seen := map[things.Ref]bool{}
	for _, r := range d.InFigure("bones_front") {
		same(t, r.ID+" comes once and has a page", !seen[r] && d.NameOf(r) != "", true)
		seen[r] = true
	}
	same(t, "the femur is listed", seen[femur], true)
}

// FR-022: a structure among others is told from them by its colour.
func TestPointingAtAStructure(t *testing.T) {
	t.Parallel()
	d := opened()
	f := d.Pointing("brain_side", "cerebellum", "cyan")
	same(t, "it is coloured", len(f.Hues) > 0, true)
	for n, hue := range f.Hues {
		of, _ := d.PartOf("brain_side", n)
		same(t, "what is", of.Structure.ID == "cerebellum" && hue == "cyan", true)
	}
}
