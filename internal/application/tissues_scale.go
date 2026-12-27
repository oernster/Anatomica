package application

import (
	"fmt"
	"strings"

	"anatomica/internal/domain/body"
	"anatomica/internal/domain/things"
	"anatomica/internal/domain/tissues"
)

// ScaleStep is one of the seven from the body to the molecule: its size, the example, how many of
// its size the app has and what shows it, a model or a photograph, else neither. Told is what
// stands in its tile: the sentence that leads to the next step or where nothing shows the
// example, the first of its own.
type ScaleStep struct {
	Name, Here, Count string
	Model             *Figure
	Photo             *MicroPhoto
	Told              string
}

// TissuesPage is the way from the body to the molecule (FR-050). Aside are the sentences that lead
// from step to step and are too long for a tile, in the order of the steps.
type TissuesPage struct {
	Steps []ScaleStep
	Aside []ScaleJoin
}

// ScaleJoin is such a sentence with the two steps it joins.
type ScaleJoin struct{ Steps, Told string }

// shortEnough is how many letters a sentence may have to stand in a tile with a picture.
const shortEnough = 60

// TheTissues is that page. A sentence that joins two steps running is told once, at the second.
func (d *Desk) TheTissues() (of TissuesPage) {
	steps := d.Tissues.Steps
	for i, s := range steps {
		step := ScaleStep{Name: fmt.Sprintf("%d. %s", i+1, s.Name), Count: d.howMany(s.Of), Photo: d.microPhoto(s.Micrograph)}
		if s.Of != nil {
			step.Here = "here: " + withinLine(d.NameOf(*s.Of))
		}
		if s.View != "" {
			f := d.FigureOf(s.View)
			_, side, _ := strings.Cut(f.Caption, modelSeen)
			f.Caption = side
			step.Model = &f
		}
		join := joining(s)
		if i+1 < len(steps) && join == joining(steps[i+1]) {
			join = ""
		}
		bare := step.Model == nil && step.Photo == nil
		switch {
		case bare && join == "":
			step.Told = d.WordsOf(*s.Of)[0].Sentences[0]
		case bare || len(join) <= shortEnough:
			step.Told = join
		default:
			of.Aside = append(of.Aside, ScaleJoin{Steps: fmt.Sprintf("From %d to %d", i+1, i+2), Told: join})
		}
		of.Steps = append(of.Steps, step)
	}
	return of
}

// modelSeen stands in the caption of a model before the side it is seen from.
const modelSeen = ", seen "

// joining is the sentence that leads from a step to the next one; empty for the last.
func joining(s tissues.Step) string {
	if s.Joins == nil {
		return ""
	}
	return strings.Join(s.Joins.Sentences, " ")
}

// withinLine is a name within a line.
func withinLine(name string) string { return strings.ToLower(name[:1]) + name[1:] }

// howMany says how many things of a sort the app has; nil stands for the whole body. The group of
// eye and ear is no system of anybody's but ours.
func (d *Desk) howMany(of *things.Ref) string {
	if of == nil {
		bodies := map[body.Whose]bool{}
		for _, v := range d.Body.Views.All() {
			bodies[v.Body] = true
		}
		return fmt.Sprintf("%d models", len(bodies))
	}
	n := len(d.Tissues.Of(of.Kind))
	switch of.Kind {
	case things.System:
		n = len(d.Body.Systems.Where(func(s *body.System) bool { return !s.Ours }))
	case things.Structure:
		n = len(d.Body.All())
	}
	return fmt.Sprintf("%d in the app", n)
}

// SeeStep opens what one of the steps shows; the first is the body itself.
func (d *Desk) SeeStep(i int) {
	if of := d.Tissues.Steps[i].Of; of != nil {
		d.See(*of)
		return
	}
	d.Show(Body)
}
