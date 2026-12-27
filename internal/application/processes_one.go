package application

import "strings"

// ProcessPage is one process (FR-061): its sentences in the order of the source and what it leads
// to. Where pictures of a model show it, Told is what stands before the first of its Stages.
type ProcessPage struct {
	Told   []string
	Stages []BeatStage
	Leads  []string
}

// BeatStage is a part of the heartbeat: the picture with the chambers that it is about in colour,
// what it shows from where with what those are and what is said of it.
type BeatStage struct {
	Name, Hued string
	Model      Figure
	Told       []string
}

// The process with pictures and the picture they are made of.
const (
	theHeartbeat = "the-heartbeat"
	heartCut     = "bp_heart_section"
)

// beat are its stages: the parts of the picture in colour and how many of the sentences are told
// up to the end of each. The headings are our own; intro sentences stand before the first.
var beat = []struct {
	name, hued string
	parts      []string
	upTo       int
}{
	{"1. Resting and filling", "ventricles", []string{"Cavity of left ventricle", "Cavity of right ventricle"}, 4},
	{"2. The atria contract", "right atrium", []string{"Cavity of right atrium"}, 5},
	{"3. The ventricles contract", "ventricles", []string{"Cavity of left ventricle", "Cavity of right ventricle"}, 8},
}

const intro = 2

// beats reports whether the page showing is that of the heartbeat.
func (d *Desk) beats() bool { return d.page.Processes.shown().ID == theHeartbeat }

// TheProcess is the one showing.
func (d *Desk) TheProcess() ProcessPage {
	p := d.Processes.One(d.page.Processes.Process)
	of := ProcessPage{Told: allTold(p.Words), Leads: d.Ways(p.Leads).Names()}
	if !d.beats() {
		return of
	}
	v, told, from := d.Body.Views.One(heartCut), of.Told, intro
	of.Told = told[:intro]
	for _, b := range beat {
		hues := map[int]string{}
		for i, hue := range v.Hues() {
			for _, name := range b.parts {
				if v.Part(i).Name == name {
					hues[i] = hue
				}
			}
		}
		f := figureOf(v, hues)
		of.Stages = append(of.Stages, BeatStage{Name: b.name, Hued: strings.Replace(f.Caption, modelSeen, ", ", 1) + "; in colour: " + b.hued, Model: f, Told: told[from:b.upTo]})
		from = b.upTo
	}
	return of
}

// FollowProcess goes where a process leads by the place among its Leads.
func (d *Desk) FollowProcess(i int) {
	d.Ways(d.Processes.One(d.page.Processes.Process).Leads)[i].See()
}
