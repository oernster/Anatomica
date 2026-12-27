package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"

	"anatomica/internal/application"
	"anatomica/internal/ui/layout"
)

// smallListPage is a page of a list whose rows each open something.
type smallListPage struct {
	groups  []application.SmallGroup
	columns []image.Rectangle
	act     atlas.Act
	at      int // the row last looked at among all of them
	page    int // the page asked for; loop.LastLookedAt is that with the row last looked at
}

// How tall the rows of a list are: with a photograph, with a second line and with a name alone;
// then the bar with the name of a group.
const (
	photoRow = 138
	linesRow = 112
	namedRow = 92
	groupRow = atlas.HeadBar + 16
	groupAir = 9 // over the bar where a row stands before it
)

func smallRowTall(of application.SmallRow) int {
	switch {
	case of.Photo != nil:
		return photoRow
	case of.Under != "":
		return linesRow
	}
	return namedRow
}

// smallList draws a page of a list. It answers which one it is.
func (p *Painter) smallList(s *sheet, of smallListPage) atlas.Place {
	talls, named := make([][]int, len(of.groups)), 0
	for i, g := range of.groups {
		for _, r := range g.Rows {
			talls[i] = append(talls[i], smallRowTall(r))
		}
		if g.Name != "" {
			named = groupRow
		}
	}
	places := layout.List(talls, named, of.columns)
	at := atlas.Place{Page: of.page, Pages: places[len(places)-1].Page + 1, Onward: "Later"}
	n := 0
	for _, l := range places {
		if l.Row == layout.Named {
			continue
		}
		if of.page < 0 && n == of.at {
			at.Page = l.Page
		}
		n++
	}
	at.Page = min(at.Page, at.Pages-1)
	var photos []atlas.Shown
	n = 0
	for _, l := range places {
		if l.Row == layout.Named {
			if l.Page == at.Page {
				if l.Box.Min.Y > of.columns[0].Min.Y {
					l.Box.Min.Y += groupAir
				}
				l.Box.Max.Y = l.Box.Min.Y + atlas.HeadBar
				s.Barred(l.Box, of.groups[l.Group].Name)
			}
			continue
		}
		if l.Page == at.Page {
			row := of.groups[l.Group].Rows[l.Row]
			if box := s.smallRow(l.Box, row); row.Photo != nil {
				photos = append(photos, atlas.Shown{Key: ofAMicrograph + row.Photo.ID, Held: true, Box: box})
			}
			s.Spot(l.Box, of.act, n)
		}
		n++
	}
	s.Photographs(p.photographs, true, true, photos...)
	return at
}

// smallRow draws a row but its photograph, whose place it answers: the name, the line under it and
// a sign that it leads on, with a rule under all. A row with no photograph starts at the edge.
func (s *sheet) smallRow(r image.Rectangle, of application.SmallRow) (photo image.Rectangle) {
	const (
		wide, inset, beside     = 200, 6, 20
		sign, reach, thick      = 40, 14, 5
		namePx, underPx         = atlas.LabelPx, atlas.AxisPx
		nameUp, underDown, edge = 4, 38, 4
	)
	x, mid := r.Min.X+edge, r.Min.Y+r.Dy()/2
	if of.Photo != nil {
		photo = image.Rect(r.Min.X, r.Min.Y+inset, r.Min.X+wide, r.Max.Y-inset)
		x = photo.Max.X + beside
	}
	room := r.Max.X - sign - beside - x
	if of.Under == "" {
		s.InTwo(of.Name, image.Pt(x, mid), room, namePx, canvas.SansBold, canvas.Start)
	} else {
		s.Shrunk(of.Name, image.Pt(x, mid-nameUp), room, canvas.SansBold, canvas.Start, namePx, atlas.LeastPx)
		s.Shrunk(of.Under, image.Pt(x, mid+underDown), room, canvas.Sans, canvas.Start, underPx, atlas.LeastPx)
	}
	tip := [2]float64{float64(r.Max.X - sign + reach + reach), float64(mid)}
	for _, side := range []float64{-reach, reach} {
		s.Line(tip[0]-reach, tip[1]+side, tip[0], tip[1], thick, theme.Black)
	}
	s.Ruled(r.Min.X, r.Max.X, r.Max.Y)
	return photo
}

// Entries draws a page of the list of one size (FR-051); page is the one asked for.
func (p *Painter) Entries(h worded.Head, of application.EntriesPage, page int) atlas.Drawn {
	s := p.head(h)
	at := p.smallList(s, smallListPage{groups: of.Groups, columns: s.g.Tissues.Lists, act: OpenEntry, at: of.At, page: page})
	own := []atlas.Button{{Label: "With a photograph", Act: OnlyPictured, On: of.Pictured}}
	if of.Picks {
		own = append(own, atlas.Button{Label: screens.BackLabel, Act: WholePhoto})
	}
	s.Turning(at, own...)
	switch {
	case of.Picks:
		return s.Controls(h, atlas.Contents, entryList)
	case of.Next < 0:
		return s.Finish(h)
	}
	return s.Controls(h, atlas.Contents, atlas.Control{Label: application.Sizes[of.Next], Act: OpenSize, At: of.Next})
}
