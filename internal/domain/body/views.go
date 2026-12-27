package body

import "slices"

// Whose body a picture is of (FR-030, FR-034).
type Whose string

// The two bodies: the teaching models of BodyParts3D; one man photographed slice by slice for the
// Visible Human, as Voxel-Man named his parts.
const (
	Teaching Whose = "teaching"
	Man      Whose = "man"
)

// Side is where a picture is seen from. In one from the front the body's right is on the left of
// the picture; from the back it is on the right (FR-029).
type Side string

// The sides.
const (
	Front Side = "front"
	Back  Side = "back"
	Left  Side = "left"
)

// Part is a shape in a picture. Of are the structures it belongs to, the most exact first; Hue is
// the colour the drawing gives it, empty for grey; Hollow says that it is the hollow of something
// cut open.
type Part struct {
	Name   string
	Of     []string
	Hue    string
	Hollow bool
}

// View is a picture of a body model: a grey one with a map that has the number of the part at each
// point, which is its place in Parts counted from 1. MM is how many millimetres a point is wide in
// the model, whose sizes are nobody's own (FR-045).
type View struct {
	ID, Shows  string
	Body       Whose
	Seen       Side
	MM         float64
	Wide, High int
	Cut        bool // open, so that the cut face is told from the outside (FR-043)
	Parts      []Part
}

// Holding are the numbers of the parts that belong to a structure.
func (v *View) Holding(structure string) (out []int) {
	for i, p := range v.Parts {
		if slices.Contains(p.Of, structure) {
			out = append(out, i+1)
		}
	}
	return out
}

// Part is that of a number of the map; nil for 0, which is the paper.
func (v *View) Part(number int) *Part {
	if number < 1 || number > len(v.Parts) {
		return nil
	}
	return &v.Parts[number-1]
}

// Hues are the colours the drawing gives its parts, by their numbers.
func (v *View) Hues() map[int]string {
	out := map[int]string{}
	for i, p := range v.Parts {
		if p.Hue != "" {
			out[i+1] = p.Hue
		}
	}
	return out
}
