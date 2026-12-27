package paint

import (
	"fmt"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"anatomica/internal/application"
)

// Senses draws the page of the senses (FR-062): what is said of how many there are, then six of
// them, each with the ways to its process, its organ and its cell. all is how many processes stand
// in their group.
func (p *Painter) Senses(h worded.Head, more string, of []application.SenseCard, all int) atlas.Drawn {
	const wayGap = 8
	s := p.head(h)
	at := s.g.Processes
	s.Told(p.readable([]string{more}), 1, atlas.Flow{Beside: at.More.Column, Foot: at.More.Foot}, at.More.Px, atlas.AxisPx)
	var photos []atlas.Shown
	way := 0
	for i, card := range of {
		place := at.Senses[i]
		s.Card(place.Box)
		s.barredWith(place.Box, card.Name, card.Photographed, canvas.SerifItalic)
		words := place.Bare
		if card.Photo != nil {
			words = place.Words
			photos = append(photos, atlas.Shown{Key: ofAMicrograph + card.Photo.ID, Held: true, Box: place.Photo})
		}
		s.Told(p.readable([]string{card.Told}), 1, atlas.Flow{Beside: words.Column, Foot: words.Foot}, words.Px, atlas.AxisPx)
		// The longest name has a row for itself, over the others.
		rows, longest := atlas.Grid(place.Ways, 1, 2, wayGap), 0
		for n, name := range card.Leads {
			if len(name) > len(card.Leads[longest]) {
				longest = n
			}
		}
		others := atlas.Grid(rows[1], len(card.Leads)-1, 1, wayGap)
		for n, name := range card.Leads {
			if n == longest {
				s.Linked(rows[0], name, FollowSense, way+n)
				continue
			}
			s.Linked(others[0], name, FollowSense, way+n)
			others = others[1:]
		}
		way += len(card.Leads)
	}
	s.Photographs(p.photographs, true, true, photos...)
	s.Pressed(s.g.Along(2), atlas.Button{Label: fmt.Sprintf("All %d in a list", all), Act: ListSenses}, atlas.Button{Label: "Eye and ear", Act: SeeEyeAndEar})
	systems := firsts.Onward[int(application.Processes)]
	return s.Controls(h, atlas.Contents, systems)
}
