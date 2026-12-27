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

// Structures draws a page of a list of structures (FR-037, FR-039), below 0 the one with that last
// looked at.
func (p *Painter) Structures(h worded.Head, of application.StructuresPage, page int) atlas.Drawn {
	const (
		namePx, underLine       = atlas.SmallPx, 32
		nameUp, twoUp, underUp  = 58, 79, 18 // from the rule under a line; twoUp to the middle of a long name
		sign, reach, thick      = 26, 13, 5
		ruleUp, saidPx, saidLow = 2, atlas.AxisPx, 40
		most                    = 2
	)
	s := p.head(h)
	at := s.g.Systems
	place := atlas.PlaceIn(len(of.Of), len(at.Lines), page, of.First)
	for i, line := range of.Of[place.From:place.To] {
		r := at.Lines[i]
		room := r.Dx() - sign - sign
		if s.WidthOf(line.Name, atlas.LeastPx, canvas.SansBold) <= room {
			s.Shrunk(line.Name, image.Pt(r.Min.X, r.Max.Y-nameUp), room, canvas.SansBold, canvas.Start, namePx, atlas.LeastPx)
		} else {
			s.InTwo(line.Name, image.Pt(r.Min.X, r.Max.Y-twoUp), room, namePx, canvas.SansBold, canvas.Start)
		}
		s.Shrunk(line.Under, image.Pt(r.Min.X, r.Max.Y-underUp), room, canvas.Sans, canvas.Start, underLine, atlas.LeastPx)
		tip := pointAt(r.Max.X-sign/2, r.Min.Y+r.Dy()/2)
		for _, side := range []float64{-reach, reach} {
			s.Line(tip[0]-reach, tip[1]+side, tip[0], tip[1], thick, theme.Black)
		}
		s.Ruled(r.Min.X, r.Max.X, r.Max.Y-ruleUp)
		s.Spot(r, SeeListedStructure, place.From+i)
	}
	if of.None != "" {
		s.Word(of.None, image.Rectangle{Min: at.Lines[0].Min, Max: at.Lines[len(at.Lines)-1].Max})
	}
	if of.Said != "" {
		s.Para(of.Said, image.Pt(at.LinesNote.X, at.LinesNote.TitleY), at.LinesNote.Room, most, saidPx, saidLow)
	}
	var own []atlas.Button
	switch {
	case of.Chooses:
		own = []atlas.Button{{Label: chooseStructuresLabel, Act: ChooseAmongStructures}}
	case of.OfOne:
		own = []atlas.Button{{Label: "Back to it", Act: SeeStructureWhole}}
	}
	s.Turning(place, own...)
	if of.OfOne {
		return s.Controls(h, atlas.Contents, atlas.ToList)
	}
	return s.Finish(h)
}

// ChooseStructures draws what the list of structures is chosen by with the names of those that fit
// (FR-039, FR-040).
func (p *Painter) ChooseStructures(h worded.Head, of application.ChooseStructuresPage) atlas.Drawn {
	const (
		tellPx, tellLeast = atlas.KeyPx, atlas.LeastPx
		namePx, step      = 36, 47
	)
	s := p.head(h)
	at := s.g.Systems
	acts := [...]atlas.Act{application.BySystem: ChooseSystem, application.ByRegion: ChooseRegion, application.ByPicture: ChoosePicture}
	for i, options := range of.Of {
		s.Options(application.ChoiceHeadings[i], at.Choices[i], options, acts[i])
	}
	s.Shrunk(of.Tell, image.Pt(at.Tell.X, at.Tell.TitleY), at.Tell.Room, canvas.Sans, canvas.Start, tellPx, tellLeast)
	s.Barred(image.Rect(at.Fitting.X, at.Fitting.TitleY, at.Fitting.X+at.Fitting.Room, at.Fitting.TitleY+atlas.HeadBar), fmt.Sprintf("Fitting: %d", len(of.Fitting)))
	deep := 1 + (s.g.End()-at.Names[0].TitleY-namePx/2)/step
	names, room := of.Fitting, deep*len(at.Names)
	if len(names) > room {
		names = append(names[:room-1:room-1], fmt.Sprintf("and %d more", len(names)-room+1))
	}
	for i, name := range names {
		c := at.Names[i/deep]
		s.Shrunk(name, image.Pt(c.X, c.TitleY+namePx/2+i%deep*step), c.Room, canvas.Sans, canvas.Start, namePx, atlas.LeastPx)
	}
	if of.None != "" {
		s.Label(of.None, image.Pt(at.Names[0].X, at.Names[0].TitleY+namePx/2), at.Fitting.Room, namePx, canvas.Sans, canvas.Start)
	}
	s.Pressed(s.g.Along(2), atlas.Button{Label: "Clear all", Act: ClearStructureChoices}, atlas.Button{Label: of.Show, Act: SeeChosenStructures, On: len(of.Fitting) > 0, Idle: len(of.Fitting) == 0})
	return s.Finish(h)
}
