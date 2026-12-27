package application

import (
	"anatomica/internal/domain/processes"
	"anatomica/internal/domain/things"
)

// senseOf is one of the senses with the process that tells of it, the sentence of it that stands on
// its card, a photograph and the organ and the cell it leads to, each empty where none is held.
type senseOf struct {
	name, process string
	told          int
	photo, shows  string
	organ, cell   string
}

// sensed are the six on the page of the senses, in the order of the drawing.
var sensed = []senseOf{
	{"Sight", "visual-perception", 0, "retina", "the retina", "eye", "rod-cell"},
	{"Hearing", "from-sound-to-hearing", 0, "", "", "cochlea", "hair-cell"},
	{"Smell", "smelling", 0, "", "", "olfactory-epithelium", "olfactory-receptor-neuron"},
	{"Taste", "taste", 0, "tongue", "the tongue", "taste-bud", ""},
	{"Touch", "somatosensory-system", 2, "meissner", "skin", "skin", "merkel-cell"},
	{"Balance", "sense-of-balance", 0, "", "", "semicircular-canal", "hair-cell"},
}

// SenseCard is one of them as the page shows it. Leads are the process, the organ and the cell.
type SenseCard struct {
	Name, Told   string
	Photo        *MicroPhoto
	Photographed string // what the photograph shows, in a few words
	Leads        []string
}

// moreThanFive is the place, among the sentences of the process of sensing, of the one that says
// so.
const moreThanFive = 3

// EverySense are their cards; MoreSenses is the sentence over them.
func (d *Desk) EverySense() (of []SenseCard) {
	for _, s := range sensed {
		card := SenseCard{Name: s.name, Told: allTold(d.Processes.One(s.process).Words)[s.told], Photo: d.microPhoto(s.photo), Leads: d.Ways(s.leads()).Names()}
		if card.Photo != nil {
			card.Photographed = "photograph: " + s.shows
		}
		of = append(of, card)
	}
	return of
}

func (d *Desk) MoreSenses() string { return allTold(d.Processes.One("sense").Words)[moreThanFive] }

func (s senseOf) leads() []things.Ref {
	of := []things.Ref{{Kind: things.Process, ID: s.process}, {Kind: things.Structure, ID: s.organ}}
	if s.cell != "" {
		of = append(of, things.Ref{Kind: things.Cell, ID: s.cell})
	}
	return of
}

// HowManySenses is how many processes stand in the group of the senses, ListSenses lists them and
// SeeEyeAndEar shows the system of the organs.
func (d *Desk) HowManySenses() int { return len(d.Processes.Of(processes.Senses)) }
func (d *Desk) ListSenses()        { d.ListProcesses(int(processes.Senses) + 1) }
func (d *Desk) SeeEyeAndEar()      { d.See(things.Ref{Kind: things.System, ID: "senses"}) }

// FollowSense goes where a card leads by the place of the way among all of the page's.
func (d *Desk) FollowSense(i int) {
	var all []things.Ref
	for _, s := range sensed {
		all = append(all, s.leads()...)
	}
	d.See(all[i])
}
