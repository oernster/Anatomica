package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"anatomica/internal/application"
)

// What a tap on the pages of the systems and the lists asks for.
const (
	SeeSystem             = SystemsActs + iota // the system in a place
	SeeSystemList                              // the list of the structures of the one showing
	SeeSystemStructure                         // one of its structures on its page
	SeeSystemProcess                           // one of its processes there
	SeeUnplaced                                // the structures in no system
	SeeListedStructure                         // the structure in a place of the list
	ChooseAmongStructures                      // the page of the choices
	ChooseSystem                               // the choice in a place under a heading
	ChooseRegion                               //
	ChoosePicture                              //
	ClearStructureChoices                      //
	SeeChosenStructures                        // the list of what fits
	SeeHowBodiesDiffer                         // the list of how they differ
	ChooseDiffering                            // those of a sort in it
	SeeDiffering                               // the structure in a place of it
	unplacedLabel         = "In no system"
	chooseStructuresLabel = "Choose"
	bodyFromLabel         = "Where this body comes from"
	bodyFromBrief         = "Where from"
)

// legible is sentences with a sign for what the fonts have no letter for.
func (p *Painter) allLegible(of []string) (out []string) {
	for _, words := range of {
		out = append(out, atlas.Legible(words, p.has))
	}
	return out
}

// Systems draws all the systems (FR-035).
func (p *Painter) Systems(h worded.Head, of application.SystemsPage) atlas.Drawn {
	const (
		namePx, countPx = 42, atlas.AxisPx
		aside, countUp  = 16, 20
		most, notePx    = 3, atlas.AxisPx
		noteStep        = 42
	)
	s := p.head(h)
	var models []Placed
	var photographs []atlas.Shown
	for i, t := range of.Tiles {
		at := s.g.Systems.Tiles[i]
		s.Card(at.Box)
		if t.Shown.Figure.View != "" {
			models = append(models, Placed{Of: t.Shown.Figure, Box: at.Art})
		} else {
			photographs = append(photographs, atlas.Shown{Key: ofAMicrograph + t.Shown.Micrograph, Held: t.Shown.Micrograph != "", Box: at.Art})
		}
		mid := at.Box.Min.X + at.Box.Dx()/2
		s.InTwo(t.Name, image.Pt(mid, at.NameY), at.Box.Dx()-aside-aside, namePx, canvas.SansBold, canvas.Middle)
		s.Label(t.Count, image.Pt(mid, at.Box.Max.Y-countUp), at.Box.Dx()-aside, countPx, canvas.Sans, canvas.Middle)
		s.Spot(at.Box, SeeSystem, i)
	}
	p.Modelled(s.Sheet, models...)
	s.Photographs(p.photographs, true, false, photographs...)
	note := s.g.Systems.Note
	s.Para(of.Note, image.Pt(note.X, note.TitleY), note.Room, most, notePx, noteStep)
	s.Pressed(s.g.Along(3), atlas.Button{Label: chooseStructuresLabel, Act: ChooseAmongStructures}, atlas.Button{Label: howBodiesDiffer, Act: SeeHowBodiesDiffer}, atlas.Button{Label: unplacedLabel, Act: SeeUnplaced})
	return s.Finish(h)
}

// System draws one system (FR-036): what shows it, its sentences, then the ways to its structures
// and to how it works.
func (p *Painter) System(h worded.Head, of application.SystemPage, says string) atlas.Drawn {
	const (
		across, mostStructures, mostWorks = 2, 6, 6
		from, to                          = atlas.LabelPx, atlas.AxisPx
		least, under, between, foot       = 340, 10, 34, 16
		each                              = 3 // names at each side of the picture
	)
	s := p.head(h)
	at, told := s.g.Systems.Shown, s.g.Systems.Told
	structures := of.Structures.Names()
	structures = structures[:min(mostStructures, len(structures))]
	works := of.Processes.Names()
	works = works[:min(mostWorks, len(works))]
	rows := func(n int) int { return (n + across - 1) / across }
	top := s.g.End() - structureLinksTall(rows(len(structures)))
	if len(works) > 0 {
		top -= structureLinksTall(rows(len(works))) + under
	}
	sentences := p.allLegible(of.Sentences)
	tall, foots := at.Box.Dy(), top-foot
	need := s.underStructureTall(of.Shown, of.Says, at.Turned)
	if s.g.Wide() {
		tall = min(tall, s.g.End()-need-at.Box.Min.Y)
	} else { // the first sentence stands under the picture
		first := s.FlowEnd([]atlas.Said{{Words: sentences[0]}}, atlas.Flow{Beside: told}, to)
		tall = max(least, min(tall, foots-first-between-need-at.Box.Min.Y))
	}
	if of.Shown.Nothing() {
		of.Shown.Under, told.TitleY = nil, at.Turned.TitleY
	} else if end := p.structurePicture(s, of.Shown, of.Says, at, tall, each); !s.g.Wide() {
		told.TitleY = end + between
	}
	s.Told(sentences, 1, atlas.Flow{Beside: told, Foot: foots}, from, to)
	told.TitleY = top
	told.TitleY = s.structureLinks(of.Title, structures, SeeSystemStructure, told, across, atlas.Button{}) + under
	if len(works) > 0 {
		s.structureLinks("How it works", works, SeeSystemProcess, told, across, atlas.Button{})
	}
	strip := []atlas.Button{{Label: "All in a list", Act: SeeSystemList}}
	if of.Shown.Figure.View != "" {
		label := bodyFromBrief
		if s.g.Wide() {
			label = bodyFromLabel
		}
		strip = append(strip, atlas.Button{Label: label, Act: SeeOrigin})
	}
	places := s.g.Along(len(strip) + 1)
	s.Pressed(places, strip...)
	s.ReadIt(places[len(strip)], says)
	return s.Finish(h)
}
