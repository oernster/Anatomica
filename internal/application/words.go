package application

import (
	"fmt"

	"anatomica/internal/domain/laboratory"
	"anatomica/internal/domain/things"
)

// Subtitle is the line under the app's name on the front page and on About.
const Subtitle = "Explore the human body."

// Kinds of page (FR-002).
const (
	sourced    = "Sources"
	modelled   = "Model"
	microscope = "Microscope"
	oldPlate   = "Old plate"
	worked     = "Worked out"
	schematic  = "Schematic" // a drawing of the app's own
)

// What the app is not for, which About, the first start and About these figures say (FR-013). That
// nobody qualified has read it is the user's own ruling.
const (
	forLearning = "Anatomica is for learning. It tells you nothing about your own health or anybody else's; a doctor is the one to ask."
	unqualified = "Nobody qualified in anatomy has read it."
	noBodyIsAll = "Bodies differ in size, in shape and in where vessels run. Each model is one body or one set of teaching models."
	noDevice    = "It is no medical device. It is not connected with any of its sources."

	// Disclaimer is what About says of it.
	Disclaimer = forLearning + " " + unqualified
	// NoticeTitle heads the page of the first start; Understood is its button.
	NoticeTitle      = "Before you start"
	UnderstoodButton = "Understood"
)

// Notice is what the first start says.
var Notice = []string{forLearning, unqualified, noBodyIsAll, noDevice}

const (
	// notFor ends every subject's part of About these figures.
	notFor = forLearning + " " + unqualified + " " + noDevice
	// readOn is when the sources were read (FR-004).
	readOn = "Everything was read from 26 to 28 December 2026."
)

// NotKnown stands for what no source gives (FR-005); the others for a picture none is held of
// (FR-031, FR-055, FR-056).
const (
	NotKnown     = "not known"
	NotInModels  = "not in the models"
	NoPhotograph = "no photograph"
	NoPortrait   = "no portrait"
	NoSize       = "size not known"
)

// Whose body a picture of a model is of with its terms, short enough to stand under the picture.
const (
	teachingCredit = "BodyParts3D, © DBCLS, CC BY 4.0"
	manCredit      = "Voxel-Man, Visible Human, CC BY"
	bodysRight     = "right"
	bodysLeft      = "left"
)

var names = [subjects]string{
	Body: "Body", Systems: "Systems", Tissues: "Tissues and cells", Processes: "How it works",
	Timeline: "Timeline", People: "People", Plates: "Plates", Laboratory: "Laboratory",
}

func (s Subject) String() string { return names[s] }

// noted are the kinds of thing that may be written about (FR-019).
var noted = map[things.Kind]bool{
	things.Structure: true, things.System: true, things.Tissue: true, things.Cell: true, things.Process: true, things.Person: true, things.Moment: true, things.Plate: true,
}

// under are the lines under the subjects' names on their tiles, with how many of each are built
// in. The chart beside the scanner is no experiment (FR-085).
func (d *Desk) under() (out [subjects]string) {
	experiments := 0
	for _, e := range d.Laboratory.All() {
		if e.ID != laboratory.HounsfieldID {
			experiments++
		}
	}
	return [subjects]string{
		Body: "layer by layer", Systems: fmt.Sprintf("%d structures", len(d.Body.All())), Tissues: "to the molecule", Processes: fmt.Sprintf("%d processes", len(d.Processes.All())),
		Timeline: fmt.Sprintf("%d moments", len(d.Moments.All())), People: fmt.Sprintf("%d of them", len(d.People.All())), Plates: fmt.Sprintf("%d old pictures", len(d.Plates.All())),
		Laboratory: fmt.Sprintf("%d experiments", experiments),
	}
}

// or is words; it is others where there are none.
func or(words, others string) string {
	if words == "" {
		return others
	}
	return words
}
