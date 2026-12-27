package paint

import (
	"image"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/screens"

	"anatomica/internal/application"
)

// sentencePx is the size from which the sentences of these pages go down to the least one.
const sentencePx, alonePx = atlas.LabelPx, atlas.ReadPx

// Entry draws a tissue, a cell, a part of one or a molecule (FR-052): its photograph with all that
// stands beside it, its words and what it leads to. Where there is no photograph the words take the
// room; where it is kept apart, the way to see it stands there. says is what came of asking for the
// article.
func (p *Painter) Entry(h worded.Head, of application.EntryPage, hidden *application.HiddenPage, article bool, says string) atlas.Drawn {
	s := p.head(h)
	at := s.g.Tissues
	switch {
	case hidden != nil:
		r := at.Photo
		if at.Beside {
			r = shareOf(r, at.Beside, at.Shares[0])
		}
		end := s.keptApart(*hidden, atlas.Column{X: r.Min.X, Room: r.Dx(), TitleY: r.Min.Y + alonePx}, false)
		p.wordsBeside(s, of, r, end)
	case of.Photo != nil:
		r := at.Photo
		for i, share := range at.Shares {
			r = shareOf(at.Photo, at.Beside, share)
			if i == len(at.Shares)-1 || s.holdsWords(of, r) {
				break
			}
		}
		_, _, end := p.microscoped(s, *of.Photo, r, false)
		p.wordsBeside(s, of, r, end)
	default:
		const wider = 30 // the label is longer than those beside a photograph, the words are larger
		c := atlas.Column{X: at.Whole.Min.X, Room: at.Whole.Dx(), TitleY: at.Whole.Min.Y + factStep}
		c.TitleY = s.Record(of.Without, c, factNames+wider, factSet) + wider
		p.toldOver(s, of.Told, of.Leads, c, alonePx, FollowEntry)
	}
	var own []atlas.Button
	if of.Photo != nil {
		own = append(own, atlas.Button{Label: "Closer", Act: CloserPhoto})
	}
	s.Footed(append(own, atlas.Button{Label: "Compare", Act: CompareEntry}), article, says)
	return s.Controls(h, atlas.Contents, entryList)
}

// shareOf is the part of a page that a photograph has: so many hundredths of its width where the
// words go beside it, else of its height.
func shareOf(r image.Rectangle, beside bool, share int) image.Rectangle {
	const all = 100
	if beside {
		r.Max.X = r.Min.X + r.Dx()*share/all
	} else {
		r.Max.Y = r.Min.Y + r.Dy()*share/all
	}
	return r
}

// columnOf is where the words go on a page whose photograph, with what is told of it, takes r and
// ends at end.
func (s *sheet) columnOf(r image.Rectangle, end int) atlas.Column {
	const air = 44
	at := s.g.Tissues
	if at.Beside {
		return atlas.Column{X: r.Max.X + air, Room: at.Whole.Max.X - r.Max.X - air, TitleY: r.Min.Y + sentencePx}
	}
	return atlas.Column{X: at.Whole.Min.X, Room: at.Whole.Dx(), TitleY: end + factAir}
}

// holdsWords reports whether every word has room beside a photograph that takes r.
func (s *sheet) holdsWords(of application.EntryPage, r image.Rectangle) bool {
	c := s.columnOf(r, r.Max.Y+factStep)
	return s.FlowEnd(toldAs(of.Told), atlas.Flow{Beside: c}, atlas.AxisPx) <= s.Over(of.Leads, s.g.Leads(c.X, c.Room))
}

func toldAs(of []string) []atlas.Said { return []atlas.Said{{Words: strings.Join(of, " ")}} }

func (p *Painter) wordsBeside(s *sheet, of application.EntryPage, r image.Rectangle, end int) {
	p.toldOver(s, of.Told, of.Leads, s.columnOf(r, end), sentencePx, FollowEntry)
}

// toldOver draws whole sentences down a column, all of them, as large as from lets them be, over the
// ways to other pages.
func (p *Painter) toldOver(s *sheet, of, leads []string, c atlas.Column, from int, act atlas.Act) {
	at := s.g.Leads(c.X, c.Room)
	s.LeadOn(leads, at, act)
	s.Told(p.readable(of), len(of), atlas.Flow{Beside: c, Foot: s.Over(leads, at)}, from, atlas.AxisPx)
}

// readable are sentences with a sign in place of the letters the fonts have not.
func (p *Painter) readable(of []string) (out []string) {
	for _, words := range of {
		out = append(out, atlas.Legible(words, p.has))
	}
	return out
}

// Closer draws the middle of a photograph as large as the page holds it, with all that stands
// beside it; its bar is worked out for the part it shows.
func (p *Painter) Closer(h worded.Head, of application.MicroPhoto) atlas.Drawn {
	s := p.head(h)
	p.microscoped(s, of, s.g.Tissues.Whole, true)
	s.Pressed(s.g.Along(1), atlas.Button{Label: "The whole picture", Act: WholePhoto})
	return s.Controls(h, atlas.Contents, entryList)
}

// SideBySide draws two entries beside each other: their photographs, what is told of those and as
// many of their sentences as have room.
func (p *Painter) SideBySide(h worded.Head, of application.EntriesCompared) atlas.Drawn {
	const air = 14
	s := p.head(h)
	var each []atlas.Standing
	photo := 0
	for _, e := range of.Of {
		one := atlas.Standing{Name: e.Name}
		if e.Photo != nil {
			one.Shown = atlas.Shown{Key: ofAMicrograph + e.Photo.ID, Held: true}
			photo = s.g.Tissues.Pair
		}
		each = append(each, one)
	}
	s.Abreast(p.photographs, each, of.Rows, s.g.Abreast(len(each), photo, air), OpenOneOfTwo, "", atlas.Button{})
	s.Pressed(s.g.Along(2), atlas.Button{Label: "Another beside it", Act: CompareEntry}, atlas.Button{Label: screens.BackLabel, Act: WholePhoto})
	return s.Controls(h, atlas.Contents, entryList)
}
