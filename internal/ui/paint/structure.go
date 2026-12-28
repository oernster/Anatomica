package paint

import (
	"fmt"
	"image"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"anatomica/internal/application"
	"anatomica/internal/ui/layout"
)

// What a tap on the pages of one structure and of some side by side asks for.
const (
	SeeStructurePicture = StructureActs + iota // the picture in a place among those of the structure
	SeeStructurePart                           // one of its parts on its page
	SeeStructureParts                          // all of them in a list
	SeeStructureFacts                          // every fact of it
	SeeStructureLead                           // what it leads to
	SeeStructureInside                         // it cut open
	SeeStructureWhole                          // from what is about it back to it
	SeeStructureProcess                        // how it works
	CompareStructure                           // it beside others
	SeeStructureBeside                         // the page of one of those side by side
	AskWhichChanges                            // asks which of them is to be another
	AskWhichGoes                               // asks which of them goes
	ChangeStructure                            // another in its place
	TakeOutStructure                           // goes
	AddStructure                               // one more
	TurnStructures                             // from their other side
	PickedStructure                            // the one in a place of those to pick from
	KeepStructures                             // back out of the question
)

// structureLeast are the smallest letters of the facts for which the picture is made lower before
// they are.
const structureLeast = atlas.AxisPx

// structureFactSets are the sizes the facts may have, the largest first.
var structureFactSets = []atlas.Set{{Px: 38, Step: 48, Air: 26}, {Px: 36, Step: 45, Air: 24}, {Px: structureLeast, Step: 42, Air: 22}, {Px: 32, Step: 39, Air: 20}, {Px: atlas.LeastPx, Step: 37, Air: 20}}

// structureTold is what goes down a column under or beside the picture of a structure: its facts, its
// sentences, then the ways to its parts. leads says that the facts come before the sentences, bare
// that the sentences stand elsewhere.
type structureTold struct {
	of          application.StructurePage
	sentences   []string
	leads, bare bool
	across      int // the ways to its parts
}

// structurePlan is how that fits a column: so many of the facts in one size, the ways to the parts in so
// many rows. whole says that no fact is left out.
type structurePlan struct {
	set         atlas.Set
	facts, rows int
	whole       bool
}

// The spaces of such a column.
const (
	toStructureWords = 40 // from the foot of what is over them to the first line of the sentences
	afterWords       = 14 // under them
	toStructureFacts = 24 // over the letters of the first fact and under the last one's rule
	mostParts        = 4  // rows of ways to the parts
	saysLeast        = atlas.AxisPx
	saysMost         = atlas.LabelPx
)

// factNames is how much of a column the names of the facts take.
func (s *sheet) structureFactNames(rows []worded.Row, px int) int {
	const least, air = 170, 22
	names := least
	for _, r := range rows {
		names = max(names, s.WidthOf(r.Label, px, canvas.SansBold)+air)
	}
	return names
}

// factsTall is how much room some facts take with what stands between them and the rest.
func (s *sheet) structureFactsTall(rows []worded.Row, room int, set atlas.Set) int {
	return s.RecordEnd(rows, atlas.Column{Room: room}, s.structureFactNames(rows, set.Px), set) - set.Air + toStructureFacts
}

// firstTold is how much room the least of the sentences takes.
func (s *sheet) firstStructureWords(t structureTold, room int) int {
	if t.bare {
		return 0
	}
	return s.FlowEnd([]atlas.Said{{Words: t.sentences[0]}}, atlas.Flow{Beside: atlas.Column{Room: room}}, saysLeast) + toStructureWords + afterWords
}

func (t structureTold) partRows() int { return min(mostParts, (len(t.of.Parts)+t.across-1)/t.across) }

func structurePartsTall(rows int) int {
	if rows == 0 {
		return 0
	}
	return structureLinksTall(rows)
}

// planStructure fits a column so wide into so much room, in letters no smaller than least: the ways to the
// parts take fewer rows before the letters are smaller. In the smallest letters facts are left out,
// never the first two.
func (s *sheet) planStructure(t structureTold, room, tall, least int) structurePlan {
	const always = 2
	all, first := t.of.Rows, s.firstStructureWords(t, room)
	fewest := min(1, t.partRows())
	for rows := t.partRows(); rows >= fewest; rows-- {
		for _, set := range structureFactSets {
			if set.Px >= least && first+s.structureFactsTall(all, room, set)+structurePartsTall(rows) <= tall {
				return structurePlan{set, len(all), rows, true}
			}
		}
	}
	p := structurePlan{set: structureFactSets[len(structureFactSets)-1], facts: len(all) - 1, rows: fewest}
	for p.facts > always && first+s.structureFactsTall(all[:p.facts], room, p.set)+structureLinkTall+structureLinkAir+structurePartsTall(p.rows) > tall {
		p.facts--
	}
	return p
}

// structureDown draws that column from its top to its foot.
func (s *sheet) structureDown(t structureTold, p structurePlan, c atlas.Column, foot int) {
	top := c.TitleY
	facts := func() {
		at := c
		at.TitleY = top + p.set.Px
		rows := t.of.Rows[:p.facts]
		s.Record(rows, at, s.structureFactNames(rows, p.set.Px), p.set)
		top += s.structureFactsTall(rows, c.Room, p.set)
		if !p.whole {
			s.Linked(image.Rect(c.X, top, c.X+c.Room, top+structureLinkTall), "All that is held of it", SeeStructureFacts, 0)
			top += structureLinkTall + structureLinkAir
		}
	}
	says := func(below int) {
		at := c
		at.TitleY = top + toStructureWords
		top = s.Told(t.sentences, 1, atlas.Flow{Beside: at, Foot: foot - below - afterWords}, saysMost, saysLeast) + afterWords
	}
	parts := structurePartsTall(p.rows)
	switch {
	case t.bare:
		facts()
	case t.leads:
		facts()
		says(parts)
	default:
		after := s.structureFactsTall(t.of.Rows[:p.facts], c.Room, p.set) + parts
		if !p.whole {
			after += structureLinkTall + structureLinkAir
		}
		says(after)
		facts()
	}
	if p.rows == 0 {
		return
	}
	names, more := t.of.Parts, atlas.Button{}
	if room := p.rows * t.across; len(names) > room {
		names, more = names[:room-1], atlas.Button{Label: fmt.Sprintf("All %d", len(names)), Act: SeeStructureParts}
	}
	c.TitleY = top
	if t.leads {
		c.TitleY = foot - parts + structureLinkAir
	}
	s.structureLinks(structurePartsTitle(len(t.of.Parts)), names, SeeStructurePart, c, t.across, more)
}

func structurePartsTitle(n int) string {
	if n == 1 {
		return "A part of it"
	}
	return fmt.Sprintf("%d parts of it", n)
}

// Structure draws the page of one structure (FR-041) or of a muscle, whose facts lead (FR-042).
func (p *Painter) Structure(h worded.Head, of application.StructurePage, says string) atlas.Drawn {
	const each = 4 // names at each side of the picture
	s := p.head(h)
	sentences := p.allLegible(of.Sentences)
	if of.None != "" {
		sentences = []string{of.None}
	}
	t := structureTold{of: of, sentences: sentences, leads: of.Muscle, across: 3}
	at, c := s.g.Structure.Shown, s.g.Structure.Facts
	if of.Muscle {
		at, c = s.g.Structure.Muscle, s.g.Structure.MuscleFacts
	}
	x, w := s.g.Across()
	leads := s.g.Leads(x, w)
	if s.g.Wide() && of.Muscle {
		leads = s.g.Leads(c.X, c.Room)
	}
	names := of.Leads.Names()
	foot := s.bodiesDiffer(of.Differs, leads.X, leads.Room, s.Over(names, leads))
	if s.g.Wide() {
		t.across, t.bare = 2, !of.Muscle
		p.structureWide(s, t, at, c, foot, each)
	} else {
		p.structureTall(s, t, at, c, foot, each)
	}
	s.LeadOn(names, leads, SeeStructureLead)
	s.Footed(structureStrip(of), of.Article, says)
	return s.Controls(h, atlas.Contents, atlas.ToList)
}

// structureStrip are the buttons of the page of a structure: to another picture of it or to it cut
// open, to others beside it and to where the body it is shown on comes from.
func structureStrip(of application.StructurePage) (strip []atlas.Button) {
	switch n := len(of.Pictures); {
	case of.Cut:
		strip = append(strip, atlas.Button{Label: "Cut open", Act: SeeStructureInside})
	case n > 1:
		next := (of.Now + 1) % n
		strip = append(strip, atlas.Button{Label: of.Pictures[next].Label, Act: SeeStructurePicture, At: next})
	}
	if of.Compares {
		strip = append(strip, atlas.Button{Label: "Compare", Act: CompareStructure})
	}
	if len(of.Pictures) > 0 && of.Pictures[of.Now].Figure.View != "" {
		strip = append(strip, atlas.Button{Label: bodyFromBrief, Act: SeeOrigin})
	}
	return strip
}

// structureWide draws a structure with its picture at the left: its facts and its parts beside it,
// its sentences under it, for a muscle under the facts.
func (p *Painter) structureWide(s *sheet, t structureTold, at layout.Stage, c atlas.Column, foot, each int) {
	c.TitleY = atlas.PageTop
	plan := s.planStructure(t, c.Room, foot-c.TitleY, structureLeast)
	if !plan.whole {
		plan = s.planStructure(t, c.Room, foot-c.TitleY, atlas.LeastPx)
	}
	s.structureDown(t, plan, c, foot)
	left := foot
	if !t.bare {
		left = s.g.End()
	}
	end := atlas.PageTop
	if len(t.of.Pictures) > 0 {
		shown := t.of.Pictures[t.of.Now]
		need := s.underStructureTall(shown, t.of.Says, at.Turned)
		if t.bare {
			need += s.firstStructureWords(structureTold{sentences: t.sentences}, at.Turned.Room)
		}
		end = p.structurePicture(s, shown, t.of.Says, at, min(at.Box.Dy(), left-need-at.Box.Min.Y), each)
	} else {
		end = s.underStructure(application.ThingShown{}, t.of.Says, at.Turned, end+toStructureWords, true) - underStep + underAir + underAir
	}
	if t.bare {
		beside := at.Turned
		beside.TitleY = end + toStructureWords
		s.Told(t.sentences, 1, atlas.Flow{Beside: beside, Foot: foot}, saysMost, saysLeast)
	}
}

// structureTall draws a structure with everything under its picture, which is lower where the words
// ask for the room. A muscle has a second picture beside the first.
func (p *Painter) structureTall(s *sheet, t structureTold, at layout.Stage, c atlas.Column, foot, each int) {
	if len(t.of.Pictures) == 0 {
		c.TitleY = s.underStructure(application.ThingShown{}, t.of.Says, at.Turned, atlas.PageTop+toStructureWords, true) - underStep + underAir + underAir
		s.structureDown(t, s.planStructure(t, c.Room, foot-c.TitleY, atlas.LeastPx), c, foot)
		return
	}
	const step = 20
	shown := t.of.Pictures[t.of.Now]
	var second []Placed
	if n := len(t.of.Pictures); t.of.Muscle && n > 1 && t.of.Pictures[(t.of.Now+1)%n].Figure.View != "" {
		second = []Placed{{Of: t.of.Pictures[(t.of.Now+1)%n].Figure}}
	} else if t.of.Muscle {
		at = s.g.Structure.Shown
	}
	need := s.underStructureTall(shown, t.of.Says, at.Turned)
	tall, plan := at.Box.Dy(), structurePlan{}
	for _, least := range []int{structureLeast, atlas.LeastPx} {
		for tall = at.Box.Dy(); ; tall -= step {
			if plan = s.planStructure(t, c.Room, foot-at.Box.Min.Y-tall-need, least); plan.whole || tall-step < s.g.Structure.Least {
				break
			}
		}
		if plan.whole {
			break
		}
	}
	if len(second) > 0 {
		const named = 50 // under it
		box := s.g.Structure.Second
		box.Max.Y = at.Box.Min.Y + tall - named
		second[0].Box = box
		label := t.of.Pictures[(t.of.Now+1)%len(t.of.Pictures)].Label
		s.Shrunk(strings.ToLower(label), image.Pt(box.Min.X+box.Dx()/2, box.Max.Y+named-underAir), box.Dx(), canvas.SerifItalic, canvas.Middle, atlas.AxisPx, atlas.LeastPx)
	}
	c.TitleY = p.structurePicture(s, shown, t.of.Says, at, tall, each, second...)
	s.structureDown(t, plan, c, foot)
}

// StructureHeld draws a page of everything held of a structure, with the way back to it.
func (p *Painter) StructureHeld(h worded.Head, of []worded.Group, page int) atlas.Drawn {
	s := p.head(h)
	s.Turning(s.Sheets(of, s.g.Structure.Held, s.g.End(), page), atlas.Button{Label: "Back to it", Act: SeeStructureWhole})
	return s.Controls(h, atlas.Contents, atlas.ToList)
}
