package paint

import (
	"fmt"
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"anatomica/internal/application"
	"anatomica/internal/ui/theme"
)

// Inside draws a structure cut open (FR-043): its parts numbered and named, then what is told of
// its hollows.
func (p *Painter) Inside(h worded.Head, of application.InsidePage) atlas.Drawn {
	const (
		each     = 6 // names at each side
		from, to = atlas.SmallPx, atlas.AxisPx
	)
	s := p.head(h)
	at := s.g.Structure.Inside
	p.Turned(s.Sheet, of.Shown.Figure, at.Turned)
	room := at.Box
	room.Min.X, room.Max.X = room.Min.X+at.Beside, room.Max.X-at.Beside
	in := p.Modelled(s.Sheet, Placed{Of: of.Shown.Figure, Box: room})
	p.structureNames(s, of.Shown.Figure.View, in[0], at.Turned, of.Shown.Names, each, true)
	s.underStructure(of.Shown, nil, at.Turned, at.Box.Max.Y+underDown, true)
	for i, box := range s.g.Structure.Told {
		if i == len(of.Told) {
			break
		}
		s.Barred(image.Rect(box.Min.X, box.Min.Y, box.Max.X, box.Min.Y+atlas.HeadBar), of.Told[i].Name)
		words := atlas.Column{X: box.Min.X, Room: box.Dx(), TitleY: box.Min.Y + atlas.HeadBar + toStructureWords}
		flow, sentences := atlas.Flow{Beside: words, Foot: box.Max.Y}, p.allLegible(of.Told[i].Sentences)
		for len(sentences) > 1 && s.FlowEnd([]atlas.Said{{Words: sentences[0]}}, flow, to) > flow.Foot { // the next one may have room
			sentences = sentences[1:]
		}
		s.Told(sentences, 1, flow, from, to)
	}
	strip := []atlas.Button{{Label: "Whole", Act: SeeStructureWhole}}
	if of.Process != "" {
		strip = append(strip, atlas.Button{Label: of.Process, Act: SeeStructureProcess})
	}
	strip = append(strip, atlas.Button{Label: bodyFromBrief, Act: SeeOrigin})
	s.Pressed(s.Between(len(strip)), strip...)
	return s.Controls(h, atlas.Contents, atlas.ToList)
}

// scaleLengths are those the line beside the pictures may stand for, in millimetres, the longest first.
var scaleLengths = []float64{500, 200, 100, 50, 20, 10, 5, 2, 1, .5}

// scaleNamed is one of them in words.
func scaleNamed(mm float64) string {
	const centimetre = 10
	if mm >= centimetre {
		return fmt.Sprintf("%g cm", mm/centimetre)
	}
	return fmt.Sprintf("%g mm", mm)
}

// CompareStructures draws some structures side by side at one scale, standing on one line, with a
// length to measure them by (FR-044, FR-045). asks says what a tap on one of them does.
func (p *Painter) CompareStructures(h worded.Head, of application.BesidePage, asks application.BesideAsks) atlas.Drawn {
	const (
		aside, inside      = 24, 12 // round a picture; from a column's edge to its words
		namePx, nameLeast  = atlas.FigurePx, atlas.LeastPx
		notePx, noteStep   = 32, 40
		noteLines          = 2
		addTall, addAside  = 110, 40
		fourth, askedAside = 4, 20
	)
	s := p.head(h)
	at := s.g.Structure.Beside
	high, wide := 0., 0.
	for _, x := range of.Of {
		high, wide = max(high, x.High), max(wide, x.Wide)
	}
	scale := min(float64(at.Foot-at.Top)/high, float64(at.Columns[0].Dx()-aside)/wide)
	acts := [...]atlas.Act{application.BesideNothing: SeeStructureBeside, application.BesideWhichChanges: ChangeStructure, application.BesideWhichGoes: TakeOutStructure}
	var models []Placed
	for i, x := range of.Of {
		c := at.Columns[i]
		size := image.Pt(max(1, int(x.Wide*scale)), max(1, int(x.High*scale)))
		corner := image.Pt(c.Min.X+(c.Dx()-size.X)/2, at.Foot-size.Y)
		models = append(models, Placed{Of: x.Figure, Box: image.Rectangle{Min: corner, Max: corner.Add(size)}})
		s.InTwo(x.Name, image.Pt(c.Min.X+inside, at.NameY-namePx/3), c.Dx()-inside-inside, namePx, canvas.SansBold, canvas.Start)
		s.Spot(image.Rect(c.Min.X, at.Top, c.Max.X, at.Foot), acts[asks], i)
	}
	p.Modelled(s.Sheet, models...)
	if of.Adds && asks == application.BesideNothing {
		c := at.Columns[len(of.Of)]
		mid := (at.Top + at.Foot) / 2
		s.Press(image.Rect(c.Min.X+addAside, mid-addTall/2, c.Max.X-addAside, mid+addTall/2), AddStructure, len(of.Of), "Add one")
	}
	s.heightBar(at.Bar, at.Foot, scale)
	table, rows := at.Table, of.Rows
	table.Columns = table.Columns[:len(of.Of)]
	for i := range rows {
		rows[i].Cells = p.allLegible(rows[i].Cells)
	}
	for len(rows) > of.AlwaysRow && !s.Holds(rows, table) {
		rows = rows[:len(rows)-1]
	}
	s.Compared(rows, table)
	note, st := of.Note, canvas.SerifItalic
	if of.Asks != "" {
		note, st = of.Asks, canvas.SansBold
	}
	for i, l := range s.Broken(note, at.Note.Room, notePx, st) {
		if i == noteLines {
			s.Cut = append(s.Cut, note)
		}
		s.Label(l, image.Pt(at.Note.X, at.Note.TitleY+i*noteStep), at.Note.Room, notePx, st, canvas.Start)
	}
	strip := []atlas.Button{
		{Label: "Change one", Act: AskWhichChanges, On: asks == application.BesideWhichChanges}, {Label: "Take one out", Act: AskWhichGoes, On: asks == application.BesideWhichGoes, Idle: !of.TakesOut},
		{Label: of.Turn, Act: TurnStructures}, {Label: bodyFromBrief, Act: SeeOrigin},
	}
	s.Pressed(s.g.Along(len(strip)), strip...)
	return s.Controls(h, atlas.Contents, atlas.ToList)
}

// heightBar draws the length that is the same for every picture beside it, up from their foot, as
// long as it may be.
func (s *sheet) heightBar(at atlas.Column, foot int, scale float64) {
	const (
		most, wide, across = 200, 6, 32 // the longest it is drawn; its line; the strokes at its ends
		in, px, aside      = 34, 34, 28
		over, step         = 30, 42
	)
	mm := scaleLengths[len(scaleLengths)-1]
	for _, l := range scaleLengths {
		if l*scale <= most {
			mm = l
			break
		}
	}
	tall := mm * scale
	x, low := float64(at.X+in+across/2), float64(foot)-wide/2
	s.Line(x, low-tall, x, low, wide, theme.Black)
	for _, y := range []float64{low - tall, low} {
		s.Line(x-across/2, y, x+across/2, y, wide, theme.Black)
	}
	left := int(x) + aside
	s.Label(scaleNamed(mm), image.Pt(left, int(low-tall/2)+px/3), at.X+at.Room-left, px, canvas.SansBold, canvas.Start)
	y := int(low-tall) - over
	for i, l := range []string{"for all", "one scale"} {
		s.Label(l, image.Pt(at.X, y-i*step), at.Room, px, canvas.Sans, canvas.Start)
	}
}

// PickStructure asks which structure stands beside the others.
func (p *Painter) PickStructure(h worded.Head, of application.PickStructurePage, page int) atlas.Drawn {
	s := p.head(h)
	var models []Placed
	groups := make([]atlas.PickGroup, len(of.Groups))
	for i, g := range of.Groups {
		groups[i].Name = g.Name
		for _, x := range g.Of {
			draws := func(box image.Rectangle) { models = append(models, Placed{Of: x.Figure, Box: box}) }
			groups[i].Of = append(groups[i].Of, atlas.Pickable{Shown: atlas.Shown{Otherwise: draws}, Name: x.Name, Under: x.Under})
		}
	}
	s.Picking(p.photographs, of.Question, groups, s.g.Picking(len(groups)), of.Near, page, PickedStructure, atlas.Button{Label: "Back", Act: KeepStructures})
	p.Modelled(s.Sheet, models...)
	return s.Controls(h, atlas.Contents, atlas.ToList)
}
