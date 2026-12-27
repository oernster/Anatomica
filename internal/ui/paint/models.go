package paint

import (
	"fmt"
	"image"
	"image/color"
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"

	"remarkablepro-common/application/logging"
	"remarkablepro-common/ui/album"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"anatomica/internal/application"
	"anatomica/internal/ui/theme"
)

// Models reads a picture of a body model by its ID: the grey one and its map, which has the number
// of the part at each point, 0 for the paper.
type Models struct {
	Read func(id string) (*image.Gray, *image.Gray16, error)
	Log  logging.Logger
}

// How many are held ready: some as they were drawn, few as they were read.
const (
	drawnHeld = 12
	readHeld  = 4
)

// outlined is the grey up to which a point is part of a line, which no colour covers.
const outlined = 60

// hued is a picture in the colours of some of its parts, written as numbers with their hues; only
// the piece of it where that is not empty.
type hued struct {
	view, hues string
	piece      image.Rectangle
}

// read is a picture as it was read.
type read struct {
	id    string
	grey  *image.Gray
	parts *image.Gray16
}

// bodies are the pictures of the body models last shown.
type bodies struct {
	from  Models
	drawn *album.Album[hued]
	mu    sync.Mutex // the pictures of a page are made side by side
	read  []reading  // the oldest first
}

// reading is a picture that one asks for first and all who ask for it get.
type reading struct {
	id  string
	get func() (read, error)
}

func newBodies(from Models) *bodies {
	b := &bodies{from: from}
	b.drawn = album.New(func(of hued) (image.Image, error) {
		r, err := b.whole(of.view)
		if err != nil {
			return nil, err
		}
		return coloured(r, of.hues, of.piece)
	}, drawnHeld, from.Log)
	return b
}

// whole is a picture as it was read, once; several are read side by side. One that cannot be read
// is asked for again the next time.
func (b *bodies) whole(id string) (read, error) {
	of, err := b.reading(id).get()
	if err != nil {
		b.mu.Lock()
		defer b.mu.Unlock()
		b.read = slices.DeleteFunc(b.read, func(r reading) bool { return r.id == id })
	}
	return of, err
}

func (b *bodies) reading(id string) reading {
	b.mu.Lock()
	defer b.mu.Unlock()
	if i := slices.IndexFunc(b.read, func(r reading) bool { return r.id == id }); i >= 0 {
		return b.read[i]
	}
	if len(b.read) == readHeld {
		b.read = slices.Delete(b.read, 0, 1)
	}
	fresh := reading{id, sync.OnceValues(func() (read, error) {
		grey, parts, err := b.from.Read(id)
		return read{id, grey, parts}, err
	})}
	b.read = append(b.read, fresh)
	return fresh
}

// The marks in the text of some hues.
const (
	nextHue = ","
	hueOf   = "="
)

// written are the hues of some parts as a text, the same for the same ones.
func written(hues map[int]string) string {
	var out []string
	for _, n := range slices.Sorted(maps.Keys(hues)) {
		out = append(out, strconv.Itoa(n)+hueOf+hues[n])
	}
	return strings.Join(out, nextHue)
}

// coloured is a picture with a flat colour on each part that has a hue, its lines left as they are;
// of a piece alone where that is not empty.
func coloured(r read, hues string, piece image.Rectangle) (image.Image, error) {
	of := make(map[uint16]color.RGBA)
	for _, part := range strings.FieldsFunc(hues, func(l rune) bool { return string(l) == nextHue }) {
		number, hue, _ := strings.Cut(part, hueOf)
		n, err := strconv.ParseUint(number, 10, 16)
		if err != nil {
			return nil, fmt.Errorf("the hue of a part: %w", err)
		}
		col, known := theme.Named(hue)
		if !known {
			return nil, fmt.Errorf("part %d: no hue is called %q", n, hue)
		}
		of[uint16(n)] = col
	}
	size := r.grey.Rect.Size()
	out := image.NewRGBA(image.Rectangle{Max: size})
	for y := range size.Y {
		grey, parts := r.grey.Pix[y*r.grey.Stride:][:size.X], r.parts.Pix[y*r.parts.Stride:]
		row := out.Pix[y*out.Stride:]
		var last uint16
		var col color.RGBA
		has := false
		for x, g := range grey {
			red, green, blue := g, g, g
			if n := uint16(parts[2*x])<<8 | uint16(parts[2*x+1]); n != last {
				col, has = of[n]
				last = n
			}
			if has && g > outlined {
				red, green, blue = col.R, col.G, col.B
			}
			row[4*x], row[4*x+1], row[4*x+2], row[4*x+3] = red, green, blue, 0xff
		}
	}
	if !piece.Empty() {
		return out.SubImage(piece), nil
	}
	return out, nil
}

// Placed is a picture of a body model with the room it has. Piece is what is shown of it, in its own
// points; empty for the whole.
type Placed struct {
	Of    application.Figure
	Box   image.Rectangle
	Piece image.Rectangle
}

// Modelled draws pictures of the body models, each whole in the middle of its box. It answers where
// each stands: the place in which PartAt finds the part under a tap; empty for one that cannot be
// shown.
func (p *Painter) Modelled(s *atlas.Sheet, of ...Placed) []image.Rectangle {
	at := make([]image.Rectangle, len(of))
	if p.bodies == nil {
		return at
	}
	var page []album.Want[hued]
	for _, f := range of {
		page = append(page, album.Want[hued]{Key: hued{f.Of.View, written(f.Of.Hues), f.Piece}, Room: f.Box.Size()})
	}
	for i, img := range p.bodies.drawn.All(page) {
		if img == nil {
			s.Word(atlas.NoPicture, of[i].Box)
			continue
		}
		s.Middled(img, of[i].Box)
		size := img.Bounds().Size()
		at[i] = image.Rectangle{Max: size}.Add(of[i].Box.Min.Add(of[i].Box.Size().Sub(size).Div(2)))
	}
	return at
}

// Reach is how far from a tap a part may be to be the one meant (FR-027).
const Reach = 30

// PartAt is the number of the part of a picture that a tap means, the picture standing at in: the
// one under it, else the nearest within Reach. named says which parts have a name. It answers 0
// where there is none.
func (p *Painter) PartAt(view string, in image.Rectangle, tap image.Point, named func(number int) bool) int {
	if p.bodies == nil || in.Empty() {
		return 0
	}
	r, err := p.bodies.whole(view)
	if err != nil {
		p.bodies.from.Log.Printf("the parts of %s: %v", view, err)
		return 0
	}
	scale := float64(r.grey.Rect.Dx()) / float64(in.Dx())
	mid := image.Pt(int(float64(tap.X-in.Min.X)*scale), int(float64(tap.Y-in.Min.Y)*scale))
	reach := int(Reach * scale)
	best, nearest := 0, reach*reach+1
	for y := max(0, mid.Y-reach); y <= min(mid.Y+reach, r.parts.Rect.Dy()-1); y++ {
		for x := max(0, mid.X-reach); x <= min(mid.X+reach, r.parts.Rect.Dx()-1); x++ {
			off := image.Pt(x, y).Sub(mid)
			if away := off.X*off.X + off.Y*off.Y; away < nearest {
				if n := int(r.parts.Gray16At(x, y).Y); n > 0 && named(n) {
					best, nearest = n, away
				}
			}
		}
	}
	return best
}

// Turned writes over a picture of a model what it shows and from where, between the words for the
// side of the body at each of its edges (FR-029); c.TitleY is the line they stand on.
func (p *Painter) Turned(s *atlas.Sheet, of application.Figure, c atlas.Column) {
	const px, sidePx, air = atlas.AxisPx, atlas.LeastPx + 2, 20
	const up = 14 // from that line to the middle of a long caption's two
	mid, aside := image.Pt(c.X+c.Room/2, c.TitleY), max(s.WidthOf(of.Right, sidePx, canvas.SerifItalic), s.WidthOf(of.Left, sidePx, canvas.SerifItalic))+air
	s.Label(of.Right, image.Pt(c.X, c.TitleY), aside, sidePx, canvas.SerifItalic, canvas.Start)
	if room := c.Room - aside - aside; s.WidthOf(of.Caption, atlas.LeastPx, canvas.SansBold) <= room {
		s.Shrunk(of.Caption, mid, room, canvas.SansBold, canvas.Middle, px, atlas.LeastPx)
	} else {
		s.InTwo(of.Caption, mid.Sub(image.Pt(0, up)), room, px, canvas.SansBold, canvas.Middle)
	}
	s.Label(of.Left, image.Pt(c.X+c.Room, c.TitleY), aside, sidePx, canvas.SerifItalic, canvas.End)
}
