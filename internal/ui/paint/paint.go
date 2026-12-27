// Package paint draws the app's own frames in one layout, each with the places
// on it that answer a tap, so that what is drawn and what answers cannot differ.
// The frames every atlas has are the shared painter's, which this one embeds. It
// places what the application worded; it words nothing itself but its own
// buttons and the labels of its drawings.
package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"anatomica/internal/ui/layout"
)

// Credits are what About says the app ships from others (FR-003). The first is in the words its
// licence asks for.
var Credits = []screens.Credit{
	{Project: "BodyParts3D, © The Database Center for Life Science", Terms: "licensed under CC Attribution 4.0 International"},
	{Project: "Voxel-Man; Uberon, FMA, Cell Ontology, HRA", Terms: "CC BY"},
	{Project: "Wikipedia; NIH and FDA", Terms: "CC BY-SA 4.0; public domain. Each picture has its own credit"},
}

// Painter draws frames in one layout's geometry.
type Painter struct {
	*atlas.Painter
	g           layout.Geometry
	fonts       *canvas.Fonts
	photographs *atlas.Photographs // nil where there are none to show
	bodies      *bodies            // the pictures of the body models; nil as those are
	sizes       *photoSizes        // of the photographs that were read
	has         func(rune) bool    // the letters the fonts have
}

// New is a painter drawing in g with fonts for the app about describes.
func New(g layout.Geometry, fonts *canvas.Fonts, about screens.About) *Painter {
	return &Painter{Painter: atlas.New(g.Geometry, fonts, about, firsts), g: g, fonts: fonts, has: atlas.Has(fonts)}
}

// Showing is p with photographs and pictures of the body models to show; each is read when it is
// first shown.
func (p *Painter) Showing(from atlas.Pictures, models Models) *Painter {
	p.sizes = &photoSizes{of: map[string]image.Point{}}
	p.photographs, p.bodies = atlas.NewPhotographs(p.sizes.noting(from)), newBodies(models)
	return p
}

// Geometry is where everything sits.
func (p *Painter) Geometry() layout.Geometry { return p.g }

// findTitle stands over the search. The shared one calls the app an atlas, which no word of this
// one does.
const findTitle = "Find anything"

// Find draws the search.
func (p *Painter) Find(of worded.Search, page int) atlas.Drawn {
	return p.Searching(findTitle, of, page, atlas.Look, atlas.Key)
}

// sheet is a frame being drawn.
type sheet struct {
	*atlas.Sheet
	g layout.Geometry
}

func (p *Painter) over(s *atlas.Sheet) *sheet { return &sheet{Sheet: s, g: p.g} }

// head is a page with its icon, its title over the app's name and the word for its
// kind of figure (FR-002).
func (p *Painter) head(of worded.Head) *sheet { return p.over(p.Head(of)) }
