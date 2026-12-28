package application

import (
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"
)

// The sources that are no article, as About these figures has them with their terms (FR-003,
// FR-004). The credits are in the words their makers ask for.
const (
	teachingSource   = "Teaching models: BodyParts3D, © The Database Center for Life Science licensed under CC Attribution 4.0 International. They were made in Japan from scanned teaching models of plastic, from clinical images and from textbooks; the heart comes from a scan. Many parts are one side mirrored to make the other. Their makers write: “There could be many ERRORS”. They have no lungs but their airways; most nerves, every lymph vessel and every lymph node are missing. Pictures were made of them for this app and their parts coloured."
	manSource        = "The Visible Human: one man, photographed slice by slice after his death, whose pictures the US National Library of Medicine gives out. The shapes of his organs are from Voxel-Man (CC BY) and from the Human Reference Atlas 1.10, CC BY 4.0. The timeline tells whose body it is and how it came to science; it is kept apart until you ask for it."
	bodyIsNobodys    = "Every size beside a picture is that of the model and nobody's own."
	quizKeepsNothing = "The quiz asks only for parts of these pictures large enough to touch. It counts nothing and keeps nothing."
	namesSource      = "Names, systems, regions and what is part of what: Uberon, release of 5 November 2026, CC BY 3.0; the Foundational Model of Anatomy 5.1.0, CC BY 4.0; the Human Reference Atlas 1.10, CC BY 4.0. A structure stands in a system or a region only where two of them agree. Where sources differ on a fact it is left out and the page says so. The group of eye and ear is our own."
	cellsSource      = "Names of the cells: Cell Ontology, release of 22 December 2026, CC BY 4.0."
	wholeSentences   = "The words are whole sentences of the sources named here, unchanged. The headings are our own."
)

// behind is a subject's part of About these figures: what is said of it, then the sources of every
// word it shows.
func (t ofSubject) behind(of []cited.Words, said ...string) (heading string, words []string) {
	return t.of.String(), append(append(said, readOn), credits.Sources(of)...)
}

// pictured credits some pictures in full, each named by what it is of.
func pictured(name string, p *cited.Picture) string { return credits.Picture(name, p) }
