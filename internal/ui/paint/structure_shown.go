package paint

import (
	"image"
	"strings"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"anatomica/internal/application"
	"anatomica/internal/ui/layout"
	"anatomica/internal/ui/theme"
)

// How what is said under a picture is set.
const (
	huePx, keyTall, keyAir = atlas.AxisPx, 48, 40 // from line to line; between two colours
	keyBox, hueWords       = 36, 50               // a colour's box; from its edge to its words
	underPx, underStep     = 32, 42
	underDown              = 46 // from a picture to the first line under it
	underAir               = 12 // from the last line to what follows
)

// hueLine is one line of a colour's words in its place; the first has the colour.
type hueLine struct {
	at    image.Point
	hue   string
	words string
}

// hueLines are what the colours of a picture are, side by side as far as they have room; y is the
// first baseline. It answers the baseline after the last.
func (s *sheet) hueLines(of []application.Hued, c atlas.Column, y int) (out []hueLine, next int) {
	x := c.X
	for _, k := range of {
		lines := s.Broken(k.Words, c.Room-hueWords, huePx, canvas.Sans)
		wide := hueWords + s.WidthOf(lines[0], huePx, canvas.Sans)
		if x > c.X && x+wide > c.X+c.Room {
			x, y = c.X, y+keyTall
		}
		for i, l := range lines {
			hue := ""
			if i == 0 {
				hue = k.Hue
			}
			out = append(out, hueLine{image.Pt(x, y), hue, l})
			if i < len(lines)-1 {
				y += keyTall
			}
		}
		if x += wide + keyAir; len(lines) > 1 {
			x, y = c.X, y+keyTall
		}
	}
	if x > c.X {
		y += keyTall
	}
	return out, y
}

// underStructure draws what the colours of a picture are and what is said of it, from the baseline y; it
// answers the baseline after the last line. With draws false it only answers.
func (s *sheet) underStructure(of application.ThingShown, says []string, c atlas.Column, y int, draws bool) int {
	const edge, up = 3, 30
	keys, y := s.hueLines(of.Key, c, y)
	for _, k := range keys {
		if !draws {
			break
		}
		if col, ok := theme.Named(k.hue); ok {
			s.Panel(image.Rect(k.at.X, k.at.Y-up, k.at.X+keyBox, k.at.Y-up+keyBox), 0, edge, col, theme.Black)
		}
		s.Label(k.words, k.at.Add(image.Pt(hueWords, 0)), c.Room, huePx, canvas.Sans, canvas.Start)
	}
	for _, words := range append(of.Under[:len(of.Under):len(of.Under)], says...) {
		for _, l := range s.Broken(words, c.Room, underPx, canvas.SerifItalic) {
			if draws {
				s.Label(l, image.Pt(c.X, y), c.Room, underPx, canvas.SerifItalic, canvas.Start)
			}
			y += underStep
		}
	}
	return y
}

// underStructureTall is how much room that takes under a picture, down to where letters may start again.
func (s *sheet) underStructureTall(of application.ThingShown, says []string, c atlas.Column) int {
	return s.underStructure(of, says, c, 0, false) - underStep + underDown + underAir + underAir
}

// structurePicture draws one picture in its place, so tall, with its names beside it and what is said of it
// under it. second is another picture that stands beside it, if it has a Box. It answers where
// everything under the picture ends.
func (p *Painter) structurePicture(s *sheet, of application.ThingShown, says []string, at layout.Stage, tall, each int, second ...Placed) int {
	box := at.Box
	box.Max.Y = box.Min.Y + tall
	y := box.Max.Y
	switch {
	case of.Figure.View != "":
		p.Turned(s.Sheet, of.Figure, at.Turned)
		room := box
		if len(of.Names) > 0 {
			room.Min.X, room.Max.X = box.Min.X+at.Beside, box.Max.X-at.Beside
		}
		in := p.Modelled(s.Sheet, append([]Placed{{Of: of.Figure, Box: room}}, second...)...)
		p.structureNames(s, of.Figure.View, in[0], at.Turned, of.Names, each, false)
	case of.Micrograph != "":
		box.Min.Y = atlas.PageTop
		s.Photographs(p.photographs, false, false, atlas.Shown{Key: ofAMicrograph + of.Micrograph, Held: true, Box: box})
	default:
		y = s.keptApart(*of.Apart, at.Turned, false)
	}
	return s.underStructure(of, says, at.Turned, y+underDown, true) - underStep + underAir + underAir
}

// structureLinks draws some ways to other pages, so many across, from the top of a place under a heading;
// more is a last one of its own, if it has a label. It answers where they end.
func (s *sheet) structureLinks(title string, names []string, act atlas.Act, at atlas.Column, across int, more atlas.Button) int {
	all := len(names)
	if more.Label != "" {
		all++
	}
	s.Barred(image.Rect(at.X, at.TitleY, at.X+at.Room, at.TitleY+atlas.HeadBar), title)
	rows := (all + across - 1) / across
	top := at.TitleY + atlas.HeadBar + structureLinkAir
	places := atlas.Grid(image.Rect(at.X, top, at.X+at.Room, top+rows*(structureLinkTall+structureLinkAir)-structureLinkAir), across, rows, structureLinkAir)
	for i, name := range names {
		s.Linked(places[i], strings.ReplaceAll(name, enDash, "-"), act, i) // a long name parts at a hyphen
	}
	if more.Label != "" {
		s.Linked(places[len(names)], more.Label, more.Act, more.At)
	}
	return structureLinksTall(rows) + at.TitleY
}

// enDash is what some of the names from the sources are joined by.
const enDash = "\u2013"

// The sizes of those ways.
const structureLinkTall, structureLinkAir = 76, 12

// structureLinksTall is how much so many rows of them take with their heading.
func structureLinksTall(rows int) int {
	return atlas.HeadBar + rows*(structureLinkTall+structureLinkAir)
}
