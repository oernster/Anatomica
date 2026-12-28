package paint

import (
	"image"
	"strconv"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"anatomica/internal/application"
	"anatomica/internal/ui/theme"
)

// Region draws one region of the body (FR-038): its layers in their order, what is told and some of its
// structures.
func (p *Painter) Region(h worded.Head, of application.RegionPage) atlas.Drawn {
	const (
		inside, numberX, numberY  = 14, 18, 46
		over, under               = 60, 130 // from the edges of a card to its picture
		namePx, nameUp, namesAir  = 42, 74, 28
		inColour, colourUp, keyUp = "in colour: ", 26, 58
		linkMost, linkAir         = 96, 12
	)
	s, g := p.head(h), p.g.Body.Region
	most := 1 // lines of a key, the same in every card so that all pictures are as tall
	for _, l := range of.Layers {
		if len(l.Keys) > 1 {
			most = max(most, len(s.keyLines(l.Keys, g.Cards[0].Dx()-inside-inside)))
		}
	}
	up := (most - 1) * keyStep
	var models []Placed
	for i, l := range of.Layers {
		r := g.Cards[i]
		models = append(models, Placed{Of: l.Figure, Box: image.Rect(r.Min.X+inside, r.Min.Y+over, r.Max.X-inside, r.Max.Y-under-up)})
		s.Card(r)
		s.Say(strconv.Itoa(i+1), image.Pt(r.Min.X+numberX, r.Min.Y+numberY), atlas.SmallPx, canvas.SansBold, theme.Black, canvas.Start)
		mid := r.Min.X + r.Dx()/2
		s.Shrunk(l.Name, image.Pt(mid, r.Max.Y-nameUp-up), r.Dx()-namesAir, canvas.SansBold, canvas.Middle, namePx, atlas.LeastPx)
		if len(l.Keys) == 1 {
			s.Shrunk(inColour+l.Keys[0].Words, image.Pt(mid, r.Max.Y-colourUp-up), r.Dx()-namesAir, canvas.SerifItalic, canvas.Middle, atlas.AxisPx, atlas.LeastPx)
		} else if len(l.Keys) > 1 {
			s.keys(l.Keys, atlas.Column{X: r.Min.X + inside, Room: r.Dx() - inside - inside, TitleY: r.Max.Y - keyUp - up}, true)
		}
	}
	for i, at := range p.Modelled(s.Sheet, models...) {
		if !at.Empty() {
			s.Spot(at, TouchRegion, i)
		}
	}
	x, room := g.Cards[0].Min.X, g.Cards[len(g.Cards)-1].Max.X-g.Cards[0].Min.X
	s.Shrunk(of.Seen, image.Pt(x, g.SeenY), room, canvas.Sans, canvas.Start, atlas.AppNamePx, atlas.LeastPx)
	p.told(s, of.Chosen, g.Told, g.ToldFoot)
	s.Barred(image.Rect(g.Some.X, g.Some.TitleY, g.Some.X+g.Some.Room, g.Some.TitleY+atlas.HeadBar), of.Counted)
	top := g.Some.TitleY + atlas.HeadBar + linkAir
	places := atlas.Grid(image.Rect(g.Some.X, top, g.Some.X+g.Some.Room, p.g.End()), g.Across, g.Down, inside)
	for i, name := range of.Names[:min(len(of.Names), g.Shown)] {
		r := places[i]
		r.Max.Y = min(r.Max.Y, r.Min.Y+linkMost)
		s.Linked(r, name, OpenOfRegion, i)
	}

	from, opens := whereFrom, of.Touched && of.Chosen.Opens()
	if s.g.Wide() && !opens {
		from = "Where this body comes from"
	}
	strip := []atlas.Button{{Label: "Another region", Act: ListRegions}, {Label: from, Act: SeeOrigin}}
	if opens {
		strip = append(strip, atlas.Button{Label: "Open " + of.Chosen.Name, Act: OpenChosen})
	}
	s.Pressed(p.g.Along(len(strip)+1), append(strip, atlas.Button{Label: allInAList, Act: ListBody})...)
	return s.Controls(h, atlas.Contents, listed(ListRegions))
}

// listed is the control along the foot that opens a list by an act of the app's own.
func listed(act atlas.Act) atlas.Control {
	c := atlas.ToList
	c.Act = act
	return c
}

// BodyList draws a page of a list in the place of a picture (FR-028).
func (p *Painter) BodyList(h worded.Head, of application.BodyListing, page int) atlas.Drawn {
	h.Title, h.Kind, h.Credit = of.Title, of.Kind, of.Credit
	s, g := p.head(h), p.g.Body.List
	x, w := p.g.Across()
	s.Shrunk(of.Says, image.Pt(x, g.SaysY), w, canvas.Sans, canvas.Start, atlas.AxisPx, atlas.LeastPx)
	at := atlas.PlaceIn(len(of.Names), len(g.Rows), page, 0)
	for i := at.From; i < at.To; i++ {
		s.Linked(g.Rows[i-at.From], of.Names[i], OpenListed, i)
	}
	s.Turning(at, atlas.Button{Label: of.Back, Act: LeaveList})
	return s.Finish(h)
}

// Origin draws where the two bodies come from (FR-032) and that neither stands for all (FR-034).
func (p *Painter) Origin(h worded.Head, of application.OriginPage) atlas.Drawn {
	const (
		from, to           = 38, atlas.AxisPx
		seenDown, sideDown = 36, 72
		wordsDown, large   = 50, 42
	)
	s, g := p.head(h), p.g.Body
	var models []Placed
	for i, b := range of.Bodies {
		o := g.Origin[i]
		s.Card(o.Box)
		s.Barred(image.Rect(o.Box.Min.X, o.Box.Min.Y, o.Box.Max.X, o.Box.Min.Y+atlas.HeadBar), b.Name)
		models = append(models, Placed{Of: b.Figure, Box: o.Picture})
		s.Label(b.Seen, image.Pt(o.Picture.Min.X+o.Picture.Dx()/2, o.Picture.Max.Y+seenDown), o.Picture.Dx(), atlas.LeastPx, canvas.Sans, canvas.Middle)
		y := o.Picture.Max.Y + sideDown
		s.Say(b.Figure.Right, image.Pt(o.Picture.Min.X, y), atlas.LeastPx, canvas.SerifItalic, theme.Black, canvas.Start)
		s.Say(b.Figure.Left, image.Pt(o.Picture.Max.X, y), atlas.LeastPx, canvas.SerifItalic, theme.Black, canvas.End)
		var said []atlas.Said
		for _, words := range b.Says {
			said = append(said, atlas.Said{Words: words})
		}
		s.Flowed(said, atlas.Flow{Beside: o.Words, Foot: o.Foot}, from, to)
		if b.Leads != "" {
			s.Linked(o.Lead, b.Leads, SeeHuman, 0)
		}
	}
	p.Modelled(s.Sheet, models...)
	c := g.All
	s.Barred(image.Rect(c.X, c.TitleY, c.X+c.Room, c.TitleY+atlas.HeadBar), of.All)
	c.TitleY += atlas.HeadBar + wordsDown
	s.Flowed([]atlas.Said{{Words: of.Words}}, atlas.Flow{Beside: c, Foot: p.g.End()}, large, to)
	s.Pressed(p.g.Along(3), atlas.Button{Label: "BodyParts3D’s licence", Act: atlas.Behind}, atlas.Button{Label: howBodiesDiffer, Act: SeeHowBodiesDiffer}, atlas.Button{Label: "The timeline", Act: atlas.Open, At: placeOf(application.Timeline)})
	return s.Finish(h)
}
