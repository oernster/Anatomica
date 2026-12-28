package application

import (
	"anatomica/internal/domain/body"
	"anatomica/internal/domain/things"
)

// Figure is a picture of a body model as a page shows it: View is its ID and Hues the colour of
// each part that has one, by its number on the picture's map; every other part stays grey.
// Caption says what it shows and from which side (FR-029); Credit whose body it is (FR-030).
type Figure struct {
	View            string
	Hues            map[int]string
	Caption, Credit string
	// Right is the word for the body's side that is at the left edge of the picture, Left that at
	// its right edge; both are empty for a picture from the side.
	Right, Left string
}

// FigureOf is a picture in the colours its drawing gives its parts.
func (d *Desk) FigureOf(view string) Figure {
	v := d.Body.Views.One(view)
	return figureOf(v, v.Hues())
}

// Pointing is a picture with one structure in a colour and everything else grey.
func (d *Desk) Pointing(view, structure, hue string) Figure {
	v, hues := d.Body.Views.One(view), map[int]string{}
	for _, n := range v.Holding(structure) {
		hues[n] = hue
	}
	return figureOf(v, hues)
}

// figureOf words a picture.
func figureOf(v *body.View, hues map[int]string) Figure {
	f := Figure{View: v.ID, Hues: hues, Credit: teachingCredit}
	if v.Body == body.Man {
		f.Credit = manCredit
	}
	f.Caption = v.Shows + ", " + sideSeen(v.Seen)
	switch v.Seen {
	case body.Front:
		f.Right, f.Left = bodysRight, bodysLeft
	case body.Back:
		f.Right, f.Left = bodysLeft, bodysRight
	}
	return f
}

// sideSeen says from where a picture is seen.
func sideSeen(side body.Side) string {
	if side == body.Left {
		return "seen from its left side"
	}
	return "seen from the " + string(side)
}

// Touched is a part of a picture: its name in the model and the structure it opens, whose ID is
// empty where the app has no page of it.
type Touched struct {
	Name      string
	Structure things.Ref
}

// PartOf is the part a picture's map has by a number; false for the paper.
func (d *Desk) PartOf(view string, number int) (Touched, bool) {
	p := d.Body.Views.One(view).Part(number)
	if p == nil {
		return Touched{}, false
	}
	of := Touched{Name: p.Name}
	if len(p.Of) > 0 {
		of.Structure = things.Ref{Kind: things.Structure, ID: p.Of[0]}
	}
	return of, true
}

// InFigure are the structures a picture holds, each once, in the order of the parts: the list
// that stands for touching it (FR-028).
func (d *Desk) InFigure(view string) (out []things.Ref) {
	seen := map[string]bool{}
	for _, p := range d.Body.Views.One(view).Parts {
		if len(p.Of) > 0 && !seen[p.Of[0]] {
			seen[p.Of[0]] = true
			out = append(out, things.Ref{Kind: things.Structure, ID: p.Of[0]})
		}
	}
	return out
}
