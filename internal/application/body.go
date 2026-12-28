package application

import "anatomica/internal/domain/things"

// BodyView is a page of this subject. What is kept has its number, so a new one goes at the end.
type BodyView int

const (
	WholeBody BodyView = iota
	OneRegion
	Origin // where the bodies of the models are from (FR-032)
	Quiz   // on the names (FR-103)
	bodyViews
)

// Layer is one of the whole body (FR-025).
type Layer int

const (
	Bones Layer = iota
	Muscles
	Vessels
	Organs
	Brain
	Layers // how many there are
)

// layers are their names with what the names of their pictures start with.
var layers = [Layers]struct{ name, view string }{
	{"Bones", "bones"}, {"Muscles", "muscles"}, {"Vessels", "vessels"}, {"Organs", "organs"}, {"Brain and nerves", "brain"},
}

func (l Layer) String() string { return layers[l].name }

// View is the ID of a layer's picture from the front or from the back.
func (l Layer) View(back bool) string {
	if back {
		return layers[l].view + "_back"
	}
	return layers[l].view + "_front"
}

// BodyAt is where the reader is on the body: Layer and Back are what the whole figure shows,
// Region the ID of the one last looked at and Depth the place of its layer that was touched. Part
// is the name of the part touched on the whole figure, InRegion of that touched in the region;
// both are empty before a touch.
type BodyAt struct {
	View     BodyView
	Layer    Layer
	Back     bool
	Region   string
	Depth    int
	Part     string
	InRegion string
}

func (at BodyAt) shown() things.Ref {
	if at.View == OneRegion {
		return things.Ref{Kind: things.Region, ID: at.Region}
	}
	return things.Ref{}
}

func (at BodyAt) with(from BodyAt) BodyAt {
	switch at.View = from.View; at.View {
	case WholeBody:
		at.Layer, at.Back, at.Part = from.Layer, from.Back, from.Part
	case OneRegion:
		at.Region, at.Depth, at.InRegion = from.Region, from.Depth, from.InRegion
	}
	return at
}

// bodyTopic is the desk as this subject uses it.
type bodyTopic struct{ ofSubject }

// Basis is the word for what is showing (FR-002): the page of the origin has words of sources.
func (t bodyTopic) Basis() string {
	if t.page.Body.View == Origin {
		return sourced
	}
	return modelled
}

func (t bodyTopic) Heading() string {
	switch t.page.Body.View {
	case Origin:
		return "The bodies shown here"
	case WholeBody:
		return "The body"
	case Quiz:
		return "Quiz"
	}
	return t.ofSubject.Heading()
}

// Called tells one layer from another among the bookmarks.
func (t bodyTopic) Called() string {
	if at := t.page.Body; at.View == WholeBody {
		return t.Heading() + ": " + at.Layer.String() + ", " + sideOf(at.Back)
	}
	return t.Heading()
}

// sideOf is the word for the side a layer is seen from.
func sideOf(back bool) string {
	if back {
		return "back"
	}
	return "front"
}

// Credits name the one body of the pictures showing (FR-003, FR-030).
func (t bodyTopic) Credits() string {
	switch t.page.Body.View {
	case Origin:
		return teachingCredit + ". Voxel-Man, CC BY. Visible Human: US National Library of Medicine."
	case Quiz:
		return t.quizCredits()
	}
	figure, chosen, size := t.FigureOf(t.bodyShowing()), t.chosenOnBody(), ""
	if t.page.Body.View == OneRegion {
		chosen, size = t.chosenInRegion(), " The size is the model's."
		if figure.Credit == manCredit {
			size = " The size is that of one man."
		}
	}
	words := ""
	if of := t.WordsOf(chosen.Of); len(of) > 0 {
		words = " Words: " + wordsLine(of) + "."
	}
	return "Model: " + figure.Credit + "." + words + size
}

func (t bodyTopic) Mend(p *Page) {
	at := &p.Body
	if at.Layer < 0 || at.Layer >= Layers {
		at.Layer = Bones
	}
	if t.numberOf(at.Layer.View(at.Back), at.Part) == 0 {
		at.Part = ""
	}
	one := t.Desk.Body.Regions.One(at.Region)
	if one == nil || at.Depth < 0 || at.Depth >= len(one.Layers) {
		at.Depth, at.InRegion = 0, ""
	}
	if at.InRegion != "" && t.numberOf(one.Layers[at.Depth].View, at.InRegion) == 0 {
		at.InRegion = ""
	}
	if at.View < 0 || at.View >= bodyViews || at.View == OneRegion && one == nil {
		at.View = WholeBody
	}
}

func (t bodyTopic) Enter() { t.page.Body.View = WholeBody }
func (t bodyTopic) Lead()  { t.Enter() }

func (t bodyTopic) Behind() (heading string, words []string) {
	return t.of.String(), []string{teachingSource, manSource, bodyIsNobodys, noBodyIsAll, quizKeepsNothing, namesSource, readOn}
}
