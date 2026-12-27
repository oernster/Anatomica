package application

import "anatomica/internal/domain/things"

// OriginPage says where the two bodies come from (FR-032) and that neither stands for all
// (FR-034).
type OriginPage struct {
	Bodies [2]OriginBody
	All    string // the heading of what holds for both
	Words  string
}

// OriginBody is one of them: what is said of it in the app's own plain words. Leads is what the
// way to its moment says; empty for none.
type OriginBody struct {
	Name   string
	Figure Figure
	Seen   string
	Says   []string
	Leads  string
}

// visibleHuman is the moment that tells whose body the second one is.
const visibleHuman = "the-visible-human"

// TheOrigin is that page.
func (d *Desk) TheOrigin() OriginPage {
	const front = "seen from the front"
	return OriginPage{
		Bodies: [2]OriginBody{
			{Name: "The teaching models", Figure: d.FigureOf(Bones.View(false)), Seen: front, Says: []string{
				"BodyParts3D was made in Japan by the Database Center for Life Science.",
				"Artists drew the parts from scanned teaching models of plastic, from clinical images and from textbooks. The heart comes from a scan. Many parts are one side mirrored to make the other.",
				"Its makers say: “There could be many ERRORS”.",
				"It has no lungs but their airways; it lacks most nerves and every lymph vessel and lymph node.",
			}},
			{Name: "The Visible Human", Figure: d.FigureOf("chest_4_heart_in_lungs"), Seen: front, Leads: "Its moment in the timeline", Says: []string{
				"One man, photographed slice by slice after his death; he had been executed. The US National Library of Medicine gives the pictures out.",
				"The shapes of his organs were traced by the Voxel-Man group and for the Human Reference Atlas.",
				"Whose body it is and how it came to science is told in the timeline. It is kept apart until you ask for it.",
			}},
		},
		All:   "No one body stands for all",
		Words: "Bodies differ in size, in shape and in where their vessels run. The first of these is a set of models, the second is one man. Every picture says which it is; no picture mixes the two. Nobody qualified in anatomy has checked the names on these pictures yet.",
	}
}

// SeeVisibleHuman goes to the moment that tells whose body it is, which is kept apart (FR-011).
func (d *Desk) SeeVisibleHuman() { d.See(things.Ref{Kind: things.Moment, ID: visibleHuman}) }
