package paint

import (
	"fmt"
	"image"
	"slices"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"anatomica/internal/application"
	"anatomica/internal/ui/layout"
)

// How many times its own size a picture may be drawn: an old plate no larger than it is held
// (FR-077), a portrait, some of which are held very small, somewhat larger.
const (
	ownSize  = 1
	enlarged = 2
)

// story is the page of one moment, person or plate: a picture with its caption, whose own page a
// tap on it opens, then what is told and the blocks under that. Any of it may be missing; without a
// picture the words take its room.
type story struct {
	key, caption string
	opens        atlas.Act
	at           int
	most         int // times its own size

	title string
	lead  string // a sentence of the app's own over the facts
	marks []string
	facts []worded.Row
	told  []application.Passage

	blocks, tight []block // tight is for a page with no room for all of blocks
}

// block is a part of a page under a heading: how tall it is in a room so wide and what draws it
// from a place on.
type block struct {
	title string
	tall  func(room int) int
	draws func(at image.Point, room int)
}

// The sizes of a block: from what is over it, from its heading to what is under that and between
// two of its rows.
const (
	overBlock  = 20
	underBar   = 14
	betweenTwo = 14
)

// story draws one in its places. It answers where its picture stands (empty for none) with how large
// that is held.
func (p *Painter) story(s *sheet, at layout.Story, of story) (picture image.Rectangle, own image.Point) {
	const (
		captionDown, captionPx, captionStep, captionEnd, underPicture = 44, 34, 42, 14, 40
		least                                                         = 480 // the room of the caption under a narrow picture
	)
	text, rest := at.Whole, at.Whole
	rest.TitleY = 0
	if of.key != "" {
		var img image.Image
		if img, own = p.photographs.Whole(of.key, at.Picture.Size(), of.most); img != nil {
			size := img.Bounds().Size()
			room := max(size.X, least)
			x := at.Picture.Min.X + (room-size.X)/2
			picture = image.Rectangle{Min: image.Pt(x, at.Picture.Min.Y), Max: image.Pt(x, at.Picture.Min.Y).Add(size)}
			s.Picture(img, picture)
			if of.opens != 0 {
				s.Spot(picture, of.opens, of.at)
			}
			end := picture.Max.Y
			if of.caption != "" {
				c := atlas.Legible(of.caption, p.has)
				end = s.Para(c, image.Pt(at.Picture.Min.X, end+captionDown), room, at.Foot, captionPx, captionStep) - captionStep + captionEnd
			}
			// What a narrower picture leaves goes to the words beside it.
			text, rest = at.Beside, at.Under
			text.X -= at.Picture.Dx() - room
			text.Room += at.Picture.Dx() - room
			rest.TitleY = end + underPicture
		}
	}
	s.tellIt(p, text, rest, at.Foot, of)
	return picture, own
}

// tellIt draws the words of a story in the column text, then those left over in rest from its
// top on; then its blocks, one under another, over foot.
func (s *sheet) tellIt(p *Painter, text, rest atlas.Column, foot int, of story) {
	const from, to, over = 48, 34, 46 // the sizes of sentences; from what is over them to the first line
	y := s.heads(text, of)
	turned := rest.Room > 0 && rest.TitleY > 0
	wide, floor := text, y
	if turned {
		wide, floor = rest, max(y, rest.TitleY)
	}
	tallOf := func(blocks []block) (tall int) {
		for _, b := range blocks {
			tall += overBlock + b.tall(wide.Room)
		}
		return tall
	}
	some := func(blocks []block) []block {
		return slices.DeleteFunc(blocks, func(b block) bool { return b.tall == nil })
	}
	blocks := some(of.blocks)
	flow := atlas.Flow{Beside: text}
	flow.Beside.TitleY = y + over
	if turned {
		flow.Under, flow.Turn = rest, rest.TitleY-over
	}
	said := s.sourced(p, of.told)
	ends := func(px int) int {
		if len(said) == 0 {
			return floor
		}
		return max(floor, s.FlowEnd(said, flow, px))
	}
	if ends(to)+tallOf(blocks) > foot {
		blocks = some(of.tight)
	}
	if flow.Foot = foot - tallOf(blocks); len(said) > 0 {
		floor = max(floor, s.Flowed(said, flow, from, to))
	}
	for _, b := range blocks {
		floor += overBlock
		s.Barred(image.Rect(wide.X, floor, wide.X+wide.Room, floor+atlas.HeadBar), b.title)
		b.draws(image.Pt(wide.X, floor+atlas.HeadBar+underBar), wide.Room)
		floor += b.tall(wide.Room)
	}
	if floor > foot {
		s.Cut = append(s.Cut, fmt.Sprintf("the blocks by %d px", floor-foot))
	}
}

// sourced are passages, each over the name of its source; one with no source is the app's own.
func (s *sheet) sourced(p *Painter, told []application.Passage) (said []atlas.Said) {
	for _, t := range told {
		said = append(said, atlas.Said{Words: atlas.Legible(t.Words, p.has)})
		if t.From != "" {
			said = append(said, atlas.Said{Words: t.From, Aside: true})
		}
	}
	return said
}

// heads draws what stands over the words: the title, the marks, the app's own sentence and the
// facts. It answers where they end.
func (s *sheet) heads(c atlas.Column, of story) int {
	const (
		titlePx, titleLeast, lines  = 84, 50, 2
		markPx, markDown, markTall  = 34, 50, 66
		leadPx, leadStep, leadDown  = 46, 58, 46
		factPx, factStep, factAir   = 40, 50, 22
		factDown, factsUp           = 48, 44 // the first baseline from the top; from the last to what is under
		names, namesMost, afterName = 170, 2, 24
	)
	y := c.TitleY
	if of.title != "" {
		rows, px := s.InLines(of.title, c.Room, titlePx, titleLeast, lines)
		for _, row := range rows {
			y += px
			s.Label(row, image.Pt(c.X, y), c.Room, px, canvas.SansBold, canvas.Start)
		}
		y += afterName
	}
	for _, mark := range of.marks {
		s.Tag(mark, image.Pt(c.X, y+markDown), markPx)
		y += markTall
	}
	if of.lead != "" {
		y = s.Para(of.lead, image.Pt(c.X, y+leadDown), c.Room, len(of.lead), leadPx, leadStep) - leadStep + afterName
	}
	if len(of.facts) > 0 {
		wide := names
		for _, f := range of.facts {
			wide = max(wide, s.WidthOf(f.Label, factPx, canvas.SansBold)+afterName)
		}
		y = s.Record(of.facts, atlas.Column{X: c.X, Room: c.Room, TitleY: y + factDown}, wide, atlas.Set{Px: factPx, Step: factStep, Air: factAir}) - factsUp
	}
	return y
}

// lead is a way to another page: its name and what a tap on it asks for.
type lead struct {
	name string
	act  atlas.Act
	at   int
}

// leadsOf are the ways to some pages, each asking for act with its place among them.
func leadsOf(names []string, act atlas.Act) (out []lead) {
	for i, name := range names {
		out = append(out, lead{name, act, i})
	}
	return out
}

// leads is a block of ways to other pages: as many abreast as have room for their names on two
// lines. One with no ways is none.
func (s *sheet) leads(title string, to []lead) block {
	const inside, most, least = 78, 2, 420 // what a button takes beside its name; how narrow it may be
	if len(to) == 0 {
		return block{}
	}
	across := func(room int) int {
		for n := min(len(to), (room+betweenTwo)/least); n > 1; n-- {
			each, fits := (room-(n-1)*betweenTwo)/n-inside, true
			for _, l := range to {
				fits = fits && len(s.Parted(l.name, each, atlas.LeastPx, canvas.Sans)) <= most
			}
			if fits {
				return n
			}
		}
		return 1
	}
	rows := func(n int) int { return (len(to) + n - 1) / n }
	return block{
		title: title,
		tall: func(room int) int {
			return atlas.HeadBar + underBar + rows(across(room))*(atlas.LeadTall+betweenTwo) - betweenTwo
		},
		draws: func(at image.Point, room int) {
			n := across(room)
			r := image.Rect(at.X, at.Y, at.X+room, at.Y+rows(n)*(atlas.LeadTall+betweenTwo)-betweenTwo)
			for i, box := range atlas.Grid(r, n, rows(n), betweenTwo)[:len(to)] {
				s.Linked(box, to[i].name, to[i].act, to[i].at)
			}
		},
	}
}

// words is a block of sentences with their sources in one size.
func (s *sheet) words(p *Painter, title string, told []application.Passage) block {
	const px, over = 38, 34 // from the heading to the first line
	said := s.sourced(p, told)
	flow := func(at image.Point, room int) atlas.Flow {
		return atlas.Flow{Beside: atlas.Column{X: at.X, Room: room, TitleY: at.Y + over}, Foot: s.g.Height}
	}
	return block{
		title: title,
		tall: func(room int) int {
			return atlas.HeadBar + underBar + s.FlowEnd(said, flow(image.Point{}, room), px)
		},
		draws: func(at image.Point, room int) { s.Flowed(said, flow(at, room), px, px) },
	}
}
