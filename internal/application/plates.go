package application

import (
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"

	"anatomica/internal/domain/history"
	"anatomica/internal/domain/things"
)

// PlatesView is a page of this subject. What is kept has its number, so a new one goes at the end.
type PlatesView int

const (
	AllPlates PlatesView = iota
	OnePlate
	platesViews
)

// PlatesAt is where the reader is among the old pictures. ByMaker lists them so; Plate is the ID of
// the one last looked at.
type PlatesAt struct {
	View    PlatesView
	ByMaker bool
	Plate   string
}

func (at PlatesAt) shown() things.Ref {
	if at.View == OnePlate {
		return things.Ref{Kind: things.Plate, ID: at.Plate}
	}
	return things.Ref{}
}

func (at PlatesAt) with(from PlatesAt) PlatesAt {
	if at.View = from.View; at.View == OnePlate {
		at.Plate = from.Plate
	} else {
		at.ByMaker = from.ByMaker
	}
	return at
}

// platesFrom credits the list, on which no plate has room for its own credit.
const platesFrom = "Pictures: Wellcome Collection, CC BY 4.0; Wikimedia Commons, each with its own licence."

// platesTopic is the desk as this subject uses it.
type platesTopic struct{ ofSubject }

func (t platesTopic) Basis() string { return oldPlate }

func (t platesTopic) Credits() string {
	p := t.plate()
	if p == nil {
		return platesFrom
	}
	if t.isApart(things.Ref{Kind: things.Plate, ID: p.ID}) {
		return t.wordsFrom(platesFrom)
	}
	picture := credits.Picture("Picture", &p.Picture)
	if of := slices.Concat(p.Words, wrongWords(p)); len(of) > 0 {
		return picture + " Words: " + wordsLine(of) + "."
	}
	return picture
}

func (t platesTopic) Mend(p *Page) {
	at := &p.Plates
	if at.View < 0 || at.View >= platesViews || at.View == OnePlate && t.Desk.Plates.One(at.Plate) == nil {
		at.View = AllPlates
	}
}

func (t platesTopic) Enter() { t.page.Plates.View = AllPlates }
func (t platesTopic) Lead()  { t.Enter() }

// Step goes round the plates in the order they are listed.
func (t platesTopic) Step(n int) {
	if p := t.plate(); p != nil {
		listed := t.platesListed()
		t.page.Plates.Plate = stepped(listed, listed, p, n).ID
	}
}

func (t platesTopic) Behind() (heading string, words []string) {
	of := t.told()
	for _, p := range t.Desk.Plates.All() {
		of = append(of, wrongWords(&p)...)
	}
	heading, words = t.behind(of, "What a plate shows is said in our own words.", wholeSentences)
	for _, p := range t.Desk.Plates.All() {
		words = append(words, pictured(p.Shows, &p.Picture))
	}
	return heading, words
}

// plate is the one whose page shows; nil on the list.
func (d *Desk) plate() *history.Plate {
	if d.page.Plates.View != OnePlate {
		return nil
	}
	return d.Plates.One(d.page.Plates.Plate)
}

// platesListed are all of them, in the order of their years or by the names of their makers.
func (d *Desk) platesListed() []*history.Plate {
	out := d.Plates.Where(all)
	if d.page.Plates.ByMaker {
		slices.SortStableFunc(out, func(a, b *history.Plate) int { return strings.Compare(a.Maker, b.Maker) })
	}
	return out
}

// ListPlates lists the plates by their makers or by their years.
func (d *Desk) ListPlates(byMaker bool) { d.page.Plates.ByMaker = byMaker }

// SeePlateAt shows the plate in place i of them all.
func (d *Desk) SeePlateAt(i int) { d.See(things.Ref{Kind: things.Plate, ID: d.Plates.All()[i].ID}) }

// YearNotKnown stands for the year of a plate that no source gives (FR-075).
const YearNotKnown = "year " + NotKnown

// PlateTile is a plate in the list: At is its place among all. Apart is one that may not be drawn
// yet; Wrong says what of it is known to be wrong, if anything.
type PlateTile struct {
	At                    int
	ID, Name, Maker, Year string
	Wrong                 string
	Apart                 bool
}

// PlatesPage is the list; Chosen is the place in it of the one last looked at.
type PlatesPage struct {
	Tiles   []PlateTile
	Chosen  int
	ByMaker bool
}

// ThePlates are all of them (FR-075).
func (d *Desk) ThePlates() PlatesPage {
	of := PlatesPage{ByMaker: d.page.Plates.ByMaker}
	for i, p := range d.platesListed() {
		if p.ID == d.page.Plates.Plate {
			of.Chosen = i
		}
		var wrong string
		if len(p.Wrong) > 0 {
			wrong = "known error: " + whatIsWrong(p)
		}
		of.Tiles = append(of.Tiles, PlateTile{
			At: d.Plates.Place(p.ID), ID: p.ID, Name: plateName(p), Maker: p.Maker, Year: or(p.Date, YearNotKnown), Wrong: wrong, Apart: d.isApart(things.Ref{Kind: things.Plate, ID: p.ID}),
		})
	}
	return of
}

// whatIsWrong names which of the three are: the plate, its book or the idea it shows (FR-078).
func whatIsWrong(p *history.Plate) string {
	var about []string
	for _, w := range p.Wrong {
		about = append(about, w.About)
	}
	return atlas.InARow(about)
}
