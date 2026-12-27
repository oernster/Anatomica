package application_test

import (
	"strings"
	"testing"

	. "anatomica/internal/application"
)

// FR-043: the heart cut open is its four hollows by name with what is told of each alone; it leads
// to the heartbeat and back.
func TestTheHeartCutOpen(t *testing.T) {
	t.Parallel()
	d := opened()
	seeStructure(d, "heart")
	d.SeeInside()
	same(t, "its title", d.Head().Title, "The heart cut open")
	same(t, "its word", d.Head().Kind, "Model")
	same(t, "whose it is", d.Head().Credit, "Model: BodyParts3D, © DBCLS, CC BY 4.0. Words: Wikipedia, CC BY-SA 4.0.")
	of := d.TheInside()
	var names, first []string
	for _, told := range of.Told {
		names, first = append(names, told.Name), append(first, told.Sentences[0])
	}
	same(t, "what is told of", joined(names), "Left ventricle; Right ventricle; Right atrium; Left atrium; Mitral valve; Pulmonary valve; Tricuspid valve; Aortic valve")
	same(t, "the left ventricle", strings.HasPrefix(first[0], "The left ventricle is longer and more conical"), true)
	same(t, "what its colours are", joined(of.Shown.Under), "In colour: the hollows. Dark grey: where the wall is cut.")
	same(t, "how it works", of.Process, "The heartbeat")
	d.SeeItsProcess()
	same(t, "it opens", d.Page().Subject, Processes)
}

// FR-043: a hollow whose every sentence is told of another too keeps them; one that leads to no
// process has none.
func TestWhatIsToldOfTwoHollows(t *testing.T) {
	t.Parallel()
	d := altered(func(of *Altered) {
		of.structure("heart-left-ventricle").Words = of.structure("heart-right-ventricle").Words
		of.structure("heart").Leads = nil
	})
	seeStructure(d, "heart")
	d.SeeInside()
	of := d.TheInside()
	same(t, "both", of.Told[0].Sentences[0], of.Told[1].Sentences[0])
	same(t, "no process", of.Process, "")
}
