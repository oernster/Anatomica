package paint

import (
	"fmt"
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"anatomica/internal/application"
	"anatomica/internal/ui/theme"
)

const howBodiesDiffer = "How bodies differ" // the button to the list

// The parts of the bar that shows a share.
const (
	shareWords = 130 // what its figure takes at its right
	shareEdge  = 3
	sharePx    = atlas.AxisPx
)

// shared draws how large a share a sentence gives, on a bar from none to all.
func (s *sheet) shared(of application.Differing, r image.Rectangle) {
	bar := r
	bar.Max.X -= shareWords
	s.Panel(bar, 0, shareEdge, theme.White, theme.Black)
	bar.Max.X = bar.Min.X + max(shareEdge+shareEdge, int(of.Share*float64(bar.Dx())))
	s.Panel(bar, 0, shareEdge, theme.Share, theme.Black)
	s.Say(of.Percent, image.Pt(r.Max.X, r.Min.Y+r.Dy()/2+screens.LabelDrop(sharePx)), sharePx, canvas.SansBold, theme.Black, canvas.End)
}

// The parts of the card of a difference.
const (
	differPicture, differIn = 226, 14
	differText              = 262 // from the card's edge beside a picture
	differBare              = 24  // the same where there is none
	differRight             = 20
	differPx, differStep    = atlas.AxisPx, 43
	differTop               = 60 // to the top of the sentence's letters
	differShare, differBar  = 64, 26
	differFoot              = 20
)

// differRoom is where the words of a card start and how wide they may be.
func differRoom(of application.Differing, wide int) (from, room int) {
	from = differBare
	if of.Figure.View != "" {
		from = differText
	}
	return from, wide - from - differRight
}

// differTall is how much a card needs for its whole sentence.
func (s *sheet) differTall(of application.Differing, wide int) int {
	_, room := differRoom(of, wide)
	tall := differTop + differStep*len(s.Broken(of.Says, room, differPx, canvas.Sans))
	if of.Share > 0 {
		return tall + differShare
	}
	return tall + differFoot
}

// differCard draws one: its picture, its name, its sentence and the share that gives.
func (s *sheet) differCard(of application.Differing, r image.Rectangle) {
	const (
		namePx, nameLeast, nameDown = atlas.LabelPx, atlas.AxisPx, 52
		sign, reach, signDown       = 24, 14, 38
		thick                       = 5
		barUp                       = 48
	)
	s.Card(r)
	from, room := differRoom(of, r.Dx())
	x := r.Min.X + from
	s.Shrunk(of.Name, image.Pt(x, r.Min.Y+nameDown), room-sign-reach, canvas.SansBold, canvas.Start, namePx, nameLeast)
	tip := pointAt(r.Max.X-sign, r.Min.Y+signDown)
	for _, side := range []float64{-reach, reach} {
		s.Line(tip[0]-reach, tip[1]+side, tip[0], tip[1], thick, theme.Black)
	}
	s.Para(of.Says, image.Pt(x, r.Min.Y+differTop+differPx), room, r.Dy()/differStep, differPx, differStep)
	if of.Share > 0 {
		s.shared(of, image.Rect(x, r.Max.Y-barUp, x+room, r.Max.Y-barUp+differBar))
	}
}

// HowTheyDiffer draws a page of the structures whose source tells how they differ (FR-101); a page
// below 0 is that with the one last looked at.
func (p *Painter) HowTheyDiffer(h worded.Head, of application.DifferPage, page int) atlas.Drawn {
	const tellPx, tellStep, tellDown, tellLines, air, foot, most = atlas.AxisPx, 42, 32, 3, 18, 6, 40
	s, at := p.head(h), p.g.Systems.Differ
	first := 0
	for i, row := range at.Sorts {
		n := min(at.InSorts[i], len(of.Sorts)-first)
		s.sorts(of.Sorts[first:first+n], row, at.SortPx)
		first += n
	}
	x, w := s.g.Across()
	y := s.Para(of.Tell, image.Pt(x, at.Tell+tellDown), w, tellLines, tellPx, tellStep) - air
	place := atlas.PlaceIn(len(of.Of), at.Across*at.Down, page, of.First)
	here := of.Of[place.From:place.To]
	wide := (w - at.Gap*(at.Across-1)) / at.Across
	var lines []int // how tall each is
	spare := s.g.End() - foot - y - at.Gap*(at.Down-1)
	for i := 0; i < len(here); i += at.Across {
		tall := 0
		for _, one := range here[i:min(i+at.Across, len(here))] {
			tall = max(tall, s.differTall(one, wide))
		}
		lines, spare = append(lines, tall), spare-tall
	}
	if spare < 0 {
		s.Cut = append(s.Cut, fmt.Sprintf("page %d of %s by %d", place.Page+1, h.Title, -spare))
	}
	more := most // a page that is not full is not spread out
	if len(lines) == at.Down {
		more = max(0, spare) / at.Down
	}
	var models []Placed
	for i, one := range here {
		line, column := i/at.Across, i%at.Across
		r := image.Rect(x+(wide+at.Gap)*column, y, x+(wide+at.Gap)*column+wide, y+lines[line]+more)
		s.differCard(one, r)
		if one.Figure.View != "" {
			models = append(models, Placed{Of: one.Figure, Box: image.Rect(r.Min.X+differIn, r.Min.Y+differIn, r.Min.X+differIn+differPicture, r.Max.Y-differIn)})
		}
		s.Spot(r, SeeDiffering, place.From+i)
		if column == at.Across-1 {
			y = r.Max.Y + at.Gap
		}
	}
	p.Modelled(s.Sheet, models...)
	s.Turning(place)
	return s.Finish(h)
}

// sorts draws the sorts to choose from along a line, each as wide as its words, that which is on
// white on black.
func (s *sheet) sorts(of []worded.Option, r image.Rectangle, px int) {
	const gap = 14
	names, spare := make([]string, len(of)), r.Dx()-gap*(len(of)-1)
	for i, o := range of {
		names[i] = fmt.Sprintf("%s %d", o.Name, o.Count)
		spare -= s.WidthOf(names[i], px, canvas.SansBold)
	}
	if spare < 0 {
		s.Cut = append(s.Cut, "the sorts from "+names[0])
	}
	x := r.Min.X
	for i, o := range of {
		at := image.Rect(x, r.Min.Y, x+s.WidthOf(names[i], px, canvas.SansBold)+spare/len(of), r.Max.Y)
		if i == len(of)-1 {
			at.Max.X = r.Max.X
		}
		if o.On {
			screens.ButtonOn(s.Canvas, at, names[i], px)
		} else {
			screens.Button(s.Canvas, at, names[i], px)
		}
		s.Spot(at, ChooseDiffering, o.At)
		x = at.Max.X + gap
	}
}

// The part of a structure's page that says how it differs.
const (
	toDiffer           = 14 // from what is over it
	differLinkTall     = 74
	differBoxIn        = 20
	differBoxGap       = 16
	differBesideRoom   = 1400 // so wide a box has the button beside the sentence
	differLinkWide     = 460
	differBoxBar       = 32
	wideDiffer, wideAt = 36, 47
	tallDiffer, tallAt = 40, 52
)

// bodiesDiffer draws how a structure differs over a foot with the way to all of them; it answers the
// foot of what stands over it. One of which nothing is told has no such part.
func (s *sheet) bodiesDiffer(of *application.Differing, x, wide, foot int) int {
	if of == nil {
		return foot
	}
	px, step := tallDiffer, tallAt
	if s.g.Wide() {
		px, step = wideDiffer, wideAt
	}
	beside := s.g.Wide() && wide > differBesideRoom
	room := wide - 2*differBoxIn
	if beside {
		room -= differLinkWide + differBoxGap
	}
	lines := len(s.Broken(of.Says, room, px, canvas.Sans))
	words := differBoxGap + step*lines
	tall := words + differBoxGap + differLinkTall + differBoxGap
	if beside {
		tall = words + differBoxGap
		if of.Share > 0 {
			tall += differBoxBar + differBoxGap
		}
		tall = max(tall, differLinkTall+2*differBoxGap)
	}
	box := image.Rect(x, foot-tall, x+wide, foot)
	s.Barred(image.Rect(x, box.Min.Y-atlas.HeadBar, x+wide, box.Min.Y), "Bodies differ")
	s.Card(box)
	s.Para(of.Says, image.Pt(x+differBoxIn, box.Min.Y+differBoxGap+px), room, lines, px, step)
	link := image.Rect(box.Max.X-differBoxGap-differLinkWide, box.Max.Y-differBoxGap-differLinkTall, box.Max.X-differBoxGap, box.Max.Y-differBoxGap)
	bar := image.Rect(x+differBoxIn, box.Max.Y-differBoxGap-differBoxBar, x+differBoxIn+room, box.Max.Y-differBoxGap)
	if !beside {
		middle := x + wide/2
		link.Min.X = middle + differBoxGap/2
		bar = image.Rect(bar.Min.X, link.Min.Y+(differLinkTall-differBoxBar)/2, middle-differBoxGap/2, link.Min.Y+(differLinkTall+differBoxBar)/2)
	}
	if of.Share > 0 {
		s.shared(*of, bar)
	}
	s.Linked(link, howBodiesDiffer, SeeHowBodiesDiffer, 0)
	return box.Min.Y - atlas.HeadBar - toDiffer
}
