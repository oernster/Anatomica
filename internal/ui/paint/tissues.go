package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"anatomica/internal/application"
)

// What a tap on the pages of tissues, cells and molecules asks for.
const (
	OpenStep     = TissuesActs + iota // the step's place on the scale
	OpenSize                          // the size's place among the four
	OnlyPictured                      // to list all of them or only those with a photograph
	OpenEntry                         // the place in the list
	FollowEntry                       // the place among what the entry leads to
	CloserPhoto
	WholePhoto   // back from closer
	CompareEntry // to pick one to stand beside it
	OpenOneOfTwo // the place of one of two side by side
)

// theModels leads from a picture of a model to where the bodies come from (FR-032).
const theModels = "The models"

// entryList is the foot's control from an entry to the list of its size (the drawings call it List).
var entryList = atlas.ToList

// Tissues draws the way from the body to the molecule (FR-050).
func (p *Painter) Tissues(h worded.Head, of application.TissuesPage) atlas.Drawn {
	s := p.head(h)
	at := s.g.Tissues
	var models []Placed
	var photos []atlas.Shown
	for i, step := range of.Steps {
		box := s.step(at.Steps[i], step, i)
		switch {
		case step.Model != nil:
			const turned, up = 44, 12
			box.Max.Y -= turned
			models = append(models, Placed{Of: *step.Model, Box: box})
			p.Turned(s.Sheet, *step.Model, atlas.Column{X: box.Min.X, Room: box.Dx(), TitleY: box.Max.Y + turned - up})
		case step.Photo != nil:
			photos = append(photos, atlas.Shown{Key: ofAMicrograph + step.Photo.ID, Held: true, Box: box})
		}
	}
	p.Modelled(s.Sheet, models...)
	s.Photographs(p.photographs, false, false, photos...)
	s.joins(of.Aside)
	var own []atlas.Button
	for i, size := range application.Sizes {
		own = append(own, atlas.Button{Label: size, Act: OpenSize, At: i})
	}
	s.Pressed(s.g.Along(len(own)), own...)
	return s.Finish(h)
}

// step draws the tile of a step without what shows it, whose place it answers: its size, the
// example and how many the app has along the foot, over them what is told there. Where nothing
// shows the example the words take the room.
func (s *sheet) step(r image.Rectangle, of application.ScaleStep, i int) (room image.Rectangle) {
	const (
		in, up, air               = 14, 16, 12
		namePx, herePx, countPx   = atlas.LongPx, atlas.AxisPx, atlas.LeastPx + 2
		nameUp, hereUp            = 78, 38 // of the baselines over that of the count
		toldPx, toldStep, toldAir = atlas.AxisPx, 44, 14
		toldMost, letters         = 8, 34
		beside, all               = 63, 100 // what the picture has of a low tile whose words go beside it
	)
	s.Card(r)
	s.Spot(r, OpenStep, i)
	mid, wide, foot := r.Min.X+r.Dx()/2, r.Dx()-in-in, r.Max.Y-up
	up1, up2 := nameUp, hereUp
	if of.Here == "" {
		up1 = hereUp + air
	}
	s.Shrunk(of.Name, image.Pt(mid, foot-up1), wide, canvas.SansBold, canvas.Middle, namePx, atlas.LeastPx)
	s.Shrunk(of.Here, image.Pt(mid, foot-up2), wide, canvas.Sans, canvas.Middle, herePx, atlas.LeastPx)
	s.Label(of.Count, image.Pt(mid, foot), wide, countPx, canvas.SerifItalic, canvas.Middle)
	room = image.Rect(r.Min.X+in, r.Min.Y+in, r.Max.X-in, foot-up1-namePx-air)
	switch {
	case of.Told == "":
	case of.Model == nil && of.Photo == nil:
		said := []string{of.Told}
		s.Told(said, len(said), atlas.Flow{Beside: atlas.Column{X: room.Min.X, Room: room.Dx(), TitleY: room.Min.Y + letters}, Foot: room.Max.Y}, atlas.LongPx, atlas.AxisPx)
	case !s.g.Wide():
		words := room
		room.Max.X = room.Min.X + room.Dx()*beside/all
		words.Min.X = room.Max.X + toldAir
		s.Para(of.Told, image.Pt(words.Min.X, words.Min.Y+letters), words.Dx(), toldMost, toldPx, toldStep)
	default:
		lines := s.Broken(of.Told, room.Dx(), toldPx, canvas.Sans)
		y := room.Max.Y - (len(lines)-1)*toldStep
		s.Para(of.Told, image.Pt(room.Min.X, y), room.Dx(), toldMost, toldPx, toldStep)
		room.Max.Y = y - letters - toldAir
	}
	return room
}

// joins draws the sentences that lead from step to step and that no tile holds: the first in the
// place after the last tile, over the way to where the models come from; the rest under the tiles.
func (s *sheet) joins(of []application.ScaleJoin) {
	const headPx, headStep, letters, air = atlas.LongPx, 50, 34, 14
	at := s.g.Tissues
	r := at.Rest
	from := image.Rect(r.Min.X, r.Max.Y-atlas.LeadTall, r.Max.X, r.Max.Y)
	s.Linked(from, theModels, SeeOrigin, 0)
	told := func(j application.ScaleJoin, c atlas.Passage) {
		s.Label(j.Steps, image.Pt(c.X, c.TitleY), c.Room, headPx, canvas.SansBold, canvas.Start)
		c.TitleY += headStep
		s.Told([]string{j.Told}, 1, atlas.Flow{Beside: c.Column, Foot: c.Foot}, c.Px, atlas.AxisPx)
	}
	for i, j := range of {
		c := at.Joins
		if i == 0 {
			c = atlas.Passage{Column: atlas.Column{X: r.Min.X, Room: r.Dx(), TitleY: r.Min.Y + letters}, Foot: from.Min.Y - air, Px: atlas.SmallPx}
		}
		told(j, c)
	}
}
