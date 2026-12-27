package paint

import (
	"fmt"
	"image"
	"slices"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"anatomica/internal/application"
	"anatomica/internal/ui/theme"
)

// What the pages of the ways of seeing ask for. The comment says what a Spot's At is.
const (
	SeeWay       = SeeingActs + iota // the place of the way among all
	SeeWayLead                       // the place of what the way leads to
	SeeOldPlate                      // nothing
	SeeOtherTerm                     // the place of the word among those the page leads to
	SeeTerms                         // nothing
	OpenTerm                         // the place of the word in their list
)

// timelineAt is the place of that subject among all.
var timelineAt = slices.Index(application.Subjects, application.Timeline)

// Seeing draws the page of the ways of seeing, a card for each (FR-080).
func (p *Painter) Seeing(h worded.Head, of application.SeeingPage) atlas.Drawn {
	const (
		inside, first, apart = 16, 40, 14 // from a card's edge and its top to the words; from its count to them
		most, countUp        = 40, 20
		signIn, signUp, sign = 26, 32, 14
	)
	s, l := p.head(h), p.g.Seeing
	s.Shrunk(of.Lead, image.Pt(l.Lead.X, l.Lead.TitleY), l.Lead.Room, canvas.Sans, canvas.Start, atlas.KeyPx, atlas.AxisPx)
	for i, c := range of.Cards {
		if i == len(l.Cards) {
			break
		}
		r := l.Cards[i]
		s.Card(r)
		s.Barred(image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+atlas.HeadBar), c.Name)
		words := atlas.Column{X: r.Min.X + inside, Room: r.Dx() - inside - inside, TitleY: r.Min.Y + atlas.HeadBar + first}
		s.Flowed([]atlas.Said{{Words: c.Says}}, atlas.Flow{Beside: words, Turn: r.Max.Y, Foot: r.Max.Y - countUp - atlas.LeastPx - apart}, most, atlas.AxisPx)
		s.Label(c.Count, image.Pt(words.X, r.Max.Y-countUp), words.Room, atlas.LeastPx, canvas.Sans, canvas.Start)
		x, y := float64(r.Max.X-signIn), float64(r.Max.Y-signUp)
		screens.Strokes(s.Canvas, theme.Black, spanLine, points{{x - sign, y - sign}, {x, y}, {x - sign, y + sign}})
		s.Spot(r, SeeWay, i)
	}
	s.Pressed(l.Buttons, atlas.Button{Label: application.ScannerBench.Name(), Act: SeeExperiment, At: int(application.ScannerBench)},
		atlas.Button{Label: "Hounsfield numbers", Act: SeeExperiment, At: int(application.HounsfieldChart)}, atlas.Button{Label: "Timeline", Act: atlas.Open, At: timelineAt},
		atlas.Button{Label: fmt.Sprintf("All %d words", of.Terms), Act: SeeTerms})
	return s.Finish(h)
}

// Method draws the page of one way of seeing: how its picture comes about in a drawing of our own
// with every sentence of its sources, beside an old photograph where it leads to one (FR-081).
func (p *Painter) Method(h worded.Head, of application.WayPage) atlas.Drawn {
	const (
		captionDown, noteDown = 42, 40
		toWords, toGiven, up  = 26, 20, 6
		drawn                 = "Our own drawing, not to scale."
	)
	s, l := p.head(h), p.g.Seeing.Way
	low := 0 // what stands under the plate ends here
	if of.Plate.ID != "" {
		l = p.g.Seeing.Plated
		s.Photographs(p.photographs, false, false, atlas.Shown{Key: ofAPlate + of.Plate.ID, Held: true, Box: l.Plate})
		low = s.Note(of.Plate.Name, image.Pt(l.Caption.X, l.Plate.Max.Y+captionDown), l.Caption.Room, benchLines, atlas.AxisPx)
	}
	s.Label("How the picture comes about", image.Pt(l.Head.X, l.Head.TitleY), l.Head.Room, atlas.KeyPx, canvas.SansBold, canvas.Start)
	note := drawn
	if draw, ok := methods[of.ID]; ok {
		note = draw.says + " " + drawn
		draw.draw(s, l.Drawing)
	} else {
		s.Word("No drawing is held of this way.", l.Drawing)
	}
	y := l.Drawing.Max.Y + noteDown
	for _, line := range s.Broken(note, l.Head.Room, atlas.LeastPx+2, canvas.Sans) {
		s.Say(line, image.Pt(l.Head.X, y), atlas.LeastPx+2, canvas.Sans, theme.Black, canvas.Start)
		y += noteDown
	}
	names, foot := of.Leads.Names(), s.g.End()
	over := s.Over(names, l.Leads)
	words := l.Words
	switch {
	case l.Clear:
		s.Para(of.Given, image.Pt(l.Head.X, y+toGiven), l.Head.Room, benchLines, benchPx, benchStep)
	case l.Under:
		s.Para(of.Given, image.Pt(l.Caption.X, low+toGiven), l.Caption.Room, benchLines, benchPx, benchStep)
		foot, words.TitleY = over, y+toWords
	default:
		foot = over
		words.TitleY = max(y, low) + toWords
	}
	said := of.Says
	if !l.Clear && !l.Under {
		said = append(said[:len(said):len(said)], application.WaySays{Tells: "Its colours", Words: of.Given})
	}
	s.told(said, words, foot-up)
	s.LeadOn(names, l.Leads, SeeWayLead)
	own := []atlas.Button{{Label: "Ways of seeing", Act: SeeWays}}
	if of.Plate.ID != "" {
		own = append(own, atlas.Button{Label: "The old photograph", Act: SeeOldPlate})
	}
	s.Pressed(s.Between(len(own)), own...)
	return s.Finish(h)
}

// told draws whole passages in a column, each after a bold word of what it tells of, as large as
// they may be over foot.
func (s *sheet) told(of []application.WaySays, at atlas.Column, foot int) {
	const from, to, leads, air = 40, atlas.AxisPx, 1.22, 16
	px := from
	lines, step := [][]string(nil), 0
	for ; ; px-- {
		lines, step = lines[:0], int(leads*float64(px))
		y := at.TitleY
		for _, one := range of {
			lines = append(lines, s.runIn(one, at.Room, px))
			y += step*len(lines[len(lines)-1]) + air
		}
		if y-air-step <= foot {
			break
		}
		if px == to {
			s.Cut = append(s.Cut, of[len(of)-1].Words)
			break
		}
	}
	y := at.TitleY
	for i, one := range of {
		for n, l := range lines[i] {
			x := at.X
			if n == 0 {
				x += s.Label(one.Tells+": ", image.Pt(x, y), at.Room, px, canvas.SansBold, canvas.Start) - at.X
			}
			s.Say(l, image.Pt(x, y), px, canvas.Sans, theme.Black, canvas.Start)
			y += step
		}
		y += air
	}
}

// runIn are the lines of a passage that starts on the line of its bold word.
func (s *sheet) runIn(of application.WaySays, room, px int) []string {
	left := room - s.WidthOf(of.Tells+": ", px, canvas.SansBold)
	first := s.Broken(of.Words, left, px, canvas.Sans)[0]
	if s.WidthOf(first, px, canvas.Sans) > left { // not one word of it fits there
		first = ""
	}
	rest := strings.TrimSpace(strings.TrimPrefix(of.Words, first))
	if rest == "" {
		return []string{first}
	}
	return append([]string{first}, s.Broken(rest, room, px, canvas.Sans)...)
}

// Term draws the page of a word of anatomists. says is what came of asking for its article.
func (p *Painter) Term(h worded.Head, of application.TermPage, says string) atlas.Drawn {
	const most, least = 56, 40
	s, l := p.head(h), p.g.Seeing.Term
	s.Label(of.Sort, image.Pt(l.Tag.X, l.Tag.TitleY), l.Tag.Room, atlas.KeyPx, canvas.SansBold, canvas.Start)
	names := of.Others.Names()
	var said []atlas.Said
	for _, w := range of.Said {
		said = append(said, atlas.Said{Words: atlas.Legible(w, p.has)})
	}
	s.Flowed(said, atlas.Flow{Beside: l.Words, Turn: s.g.End(), Foot: s.Over(names, l.Leads)}, most, least)
	s.LeadOn(names, l.Leads, SeeOtherTerm)
	s.Footed([]atlas.Button{{Label: "Ways of seeing", Act: SeeWays}, {Label: "All words", Act: SeeTerms}}, of.Reads, says)
	return s.Finish(h)
}

// Terms draws a page of the list of the words of anatomists.
func (p *Painter) Terms(h worded.Head, of application.TermsListed, page int) atlas.Drawn {
	s := p.head(h)
	at := p.smallList(s, smallListPage{groups: of.Groups, columns: s.g.Processes.Lists, act: OpenTerm, at: of.At, page: page})
	s.Turning(at, atlas.Button{Label: "Ways of seeing", Act: SeeWays})
	return s.Finish(h)
}

// method is how the picture of a way comes about: our own drawing with what is said of it.
type method struct {
	says string
	draw func(*sheet, image.Rectangle)
}

// methods are those of the ways by their IDs. Each shows what the sentences of its page say and no
// more.
var methods = map[string]method{
	"x-ray":      {"Black on the detector: the shadow of the bone.", (*sheet).xRayDrawn},
	"ct":         {"The source goes round the body; a computer works out the slice.", (*sheet).ctDrawn},
	"mri":        {"Each disc is a proton, the arrow its axis.", (*sheet).mriDrawn},
	"ultrasound": {"The longer the way back, the deeper what threw the sound back.", (*sheet).ultrasoundDrawn},
	"pet-spect":  {"The photons come from a tracer within the body.", (*sheet).petDrawn},
	"microscopy": {"In a microscope for light the lenses are of glass.", (*sheet).microscopeDrawn},
}
