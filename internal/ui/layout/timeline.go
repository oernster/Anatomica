package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Timeline is where the parts of the pages of the moments sit: Times those of the list, Note the
// words between its lines of time and its cells, Moment those of one moment.
type Timeline struct {
	Times  atlas.Times
	Note   atlas.Column
	Moment Story
}

// Story is where the parts of the page of one moment, person or plate sit: its Picture, what stands
// Beside that and what goes Under it. Where Under has no room everything stays beside the picture.
// Whole is for a page with no picture. Each column starts at its TitleY, which is no baseline.
type Story struct {
	Picture              image.Rectangle
	Beside, Under, Whole atlas.Column
	Foot                 int
}

// story is a page whose picture may be so large, with so much between it and what is beside it.
func (g *Geometry) story(wide, tall, apart int, under bool) Story {
	x, w := g.Across()
	beside := x + wide + apart
	s := Story{
		Picture: rect(x, atlas.PageTop, wide, tall), Foot: g.End(),
		Beside: atlas.Column{X: beside, Room: x + w - beside, TitleY: atlas.PageTop}, Whole: atlas.Column{X: x, Room: w, TitleY: atlas.PageTop},
	}
	if under {
		s.Under = atlas.Column{X: x, Room: w, TitleY: atlas.PageTop + tall}
	}
	return s
}

func (g *Geometry) timeline() {
	// The sizes of the drawings: a line of time, the cells down a column and the width of a date.
	line, down, first, noted := 68, 4, 270, 58
	moment := g.story(640, 950, 60, false)
	if !g.Wide() {
		line, down, first, noted = 74, 8, 330, 96
		moment = g.story(560, 820, 60, true)
	}
	const lines, noteY, apart = 8, 46, 40
	t := Timeline{Times: g.Times(lines, line, down, first), Moment: moment}
	x, w := g.Across()
	foot := t.Times.Rows[lines-1].Max.Y
	t.Note = atlas.Column{X: x, Room: w, TitleY: foot + noteY}
	across := len(t.Times.Cells) / down
	t.Times.Cells = nil
	for _, column := range atlas.Grid(image.Rect(x, foot+noted, x+w, g.End()), across, 1, apart) {
		t.Times.Cells = append(t.Times.Cells, atlas.Grid(column, 1, down, 0)...)
	}
	g.Timeline = t
}
