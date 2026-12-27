package application

import (
	"cmp"
	"slices"

	"anatomica/internal/domain/body"
)

// FrontPage is what the front page shows: the structure of the day and what the drawings on its
// tiles are made of. No picture of them is one that is kept apart (FR-011).
type FrontPage struct {
	Day         DayTile
	Under       []string // the line of each of Subjects, in their order
	Whole       Figure   // the tile of the body
	Coloured    Figure   // that of the systems
	Works       Figure   // that of how it works
	Micrographs [2]string
	Faces       [2]string
	Plate       string
	Years       []int // those of every moment, below 0 before our era
}

// DayTile is the structure of the day as the front page shows it (FR-022): one part of a picture
// in colour, else a picture of it alone. Told are sentences of one source, of which a page shows the first that fit. Its ID is
// empty where no structure has all it takes.
type DayTile struct {
	ID, Name string
	Figure   Figure
	Told     []string
}

// DayHeading stands over it; dayHue is its colour.
const (
	DayHeading = "Structure of the day"
	dayHue     = "cyan"
)

// TheFront is the front page.
func (d *Desk) TheFront() FrontPage {
	of := FrontPage{
		Day: d.structureOfTheDay(), Whole: d.FigureOf("muscles_front"), Coloured: d.FigureOf("digesting"), Works: d.FigureOf("bp_heart_section"),
		Micrographs: [2]string{"blood", "bone"}, Faces: [2]string{"harvey", "cajal"}, Plate: "vesalius-skeleton",
	}
	under := d.under()
	for _, s := range Subjects {
		of.Under = append(of.Under, under[s])
	}
	for _, m := range d.Moments.All() {
		of.Years = append(of.Years, m.Year)
	}
	return of
}

// structureOfTheDay goes by the date alone, so it stays all day and changes at midnight.
func (d *Desk) structureOfTheDay() DayTile {
	of := d.Body.ForADay()
	if len(of) == 0 {
		return DayTile{}
	}
	// By their IDs: a structure mended in the data does not change the order of the days.
	slices.SortFunc(of, func(p, q *body.Structure) int { return cmp.Compare(p.ID, q.ID) })
	s := of[d.own.Today().Turn(len(of))]
	day := DayTile{ID: s.ID, Name: s.Name, Figure: d.FigureOf(s.Alone), Told: s.Words[0].Sentences}
	if s.Among != "" {
		day.Figure = d.Pointing(s.Among, s.ID, dayHue)
	}
	return day
}
