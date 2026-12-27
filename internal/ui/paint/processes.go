package paint

import (
	"fmt"
	"image"
	"slices"
	"strconv"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"

	"anatomica/internal/application"
)

// What a tap on the pages of how the body works asks for.
const (
	OpenProcesses = ProcessesActs + iota // the group's place counted from 1; 0 for all of them
	OpenProcess                          // the place in the list
	FollowProcess                        // the place among what the process leads to
	FollowSense                          // the place among what all the senses lead to
	ListSenses
	SeeEyeAndEar
)

// Processes draws the groups, each with its first processes (FR-060).
func (p *Painter) Processes(h worded.Head, of application.ProcessesPage) atlas.Drawn {
	s := p.head(h)
	for i, g := range of.Groups {
		r := s.g.Processes.Groups[i]
		s.processGroup(r, g)
		s.Spot(r, OpenProcesses, i+1)
	}
	laboratory := atlas.Button{Label: application.Laboratory.String(), Act: atlas.Open, At: slices.Index(application.Subjects, application.Laboratory)}
	s.Pressed(s.g.Along(2), allProcesses(of.All), laboratory)
	return s.Finish(h)
}

func allProcesses(all int) atlas.Button {
	return atlas.Button{Label: fmt.Sprintf("All %d in a list", all), Act: OpenProcesses}
}

// barredWith draws a name in a bar along the top of r with a few words at the right end.
func (s *sheet) barredWith(r image.Rectangle, name, aside string, st canvas.Style) {
	const in, up, gap, px = 16, 16, 14, atlas.LeastPx + 2
	bar := r
	bar.Max.Y = r.Min.Y + atlas.HeadBar
	s.Barred(bar, name)
	room := bar.Dx() - s.WidthOf(name, atlas.SmallPx, canvas.SansBold) - in - in - gap
	size := s.Fitting(aside, room, st, px, atlas.LeastPx)
	if s.WidthOf(aside, size, st) > room {
		s.Cut = append(s.Cut, aside)
	}
	s.Say(aside, image.Pt(bar.Max.X-in, bar.Max.Y-up), size, st, theme.White, canvas.End)
}

// processGroup draws the card of a group: its name with how many it has, then as many of them as
// have room and how many more there are.
func (s *sheet) processGroup(r image.Rectangle, of application.ProcessGroup) {
	const (
		in, step, letters = 18, 46, 44
		px, morePx        = atlas.AsidePx, atlas.LeastPx + 2
	)
	s.Card(r)
	s.barredWith(r, of.Name, strconv.Itoa(len(of.Names)), canvas.SansBold)
	at := image.Pt(r.Min.X+in, r.Min.Y+atlas.HeadBar+letters)
	lines := (r.Max.Y-in/2-at.Y)/step + 1
	for i, name := range of.Names {
		if i == lines-1 && len(of.Names) > lines {
			s.Label(fmt.Sprintf("and %d more", len(of.Names)-i), at, r.Dx()-in-in, morePx, canvas.SerifItalic, canvas.Start)
			break
		}
		s.Shrunk(name, at, r.Dx()-in-in, canvas.Sans, canvas.Start, px, atlas.LeastPx)
		at.Y += step
	}
}

// ProcessList draws a page of a list of processes.
func (p *Painter) ProcessList(h worded.Head, of application.ProcessesListed, page int) atlas.Drawn {
	s := p.head(h)
	at := p.smallList(s, smallListPage{groups: of.Groups, columns: s.g.Processes.Lists, act: OpenProcess, at: of.At, page: page})
	var own []atlas.Button
	if of.All > 0 {
		own = append(own, allProcesses(of.All))
	}
	if at.Pages > 1 || len(own) > 0 {
		s.Turning(at, own...)
	}
	return s.Controls(h, atlas.Contents, atlas.Control{Label: "Groups", Nav: atlas.NavFirst})
}

// Process draws one process (FR-061): its sentences in their order, for the heartbeat stage by stage
// beside pictures of a model; then what it leads to.
func (p *Painter) Process(h worded.Head, of application.ProcessPage, article bool, says string) atlas.Drawn {
	s := p.head(h)
	r := s.g.Processes.Whole
	c := atlas.Column{X: r.Min.X, Room: r.Dx(), TitleY: r.Min.Y + alonePx}
	var own []atlas.Button
	if len(of.Stages) == 0 {
		p.toldOver(s, of.Told, of.Leads, c, alonePx, FollowProcess)
	} else {
		p.beating(s, of, c)
		own = []atlas.Button{{Label: of.Leads[0], Act: FollowProcess}, {Label: theModels, Act: SeeOrigin}}
	}
	s.Footed(own, article, says)
	return s.Finish(h)
}

// beating draws the stages of the heartbeat one under another: a picture with the chambers that
// each is about in colour and its sentences beside that.
func (p *Painter) beating(s *sheet, of application.ProcessPage, c atlas.Column) {
	const (
		letters, loose, in, side = 29, 12, 10, 84 // loose is more air over the words where there is room; side the room for a word beside a picture
		px, sidePx, step         = atlas.AxisPx, atlas.LeastPx + 2, 44
	)
	leads := s.g.Leads(c.X, c.Room)
	s.LeadOn(of.Leads, leads, FollowProcess)
	foot := s.Over(of.Leads, leads)
	c.TitleY -= alonePx - letters
	y := s.Told(p.readable(of.Told), len(of.Told), atlas.Flow{Beside: c, Foot: foot}, px, px)
	wide := s.g.Processes.Shown
	words := atlas.Column{X: c.X + wide + in, Room: c.Room - wide - in}
	// Each stage is as tall as its words ask, all with the same share of what is left over.
	talls, spare := make([]int, len(of.Stages)), foot-y
	for i, stage := range of.Stages {
		talls[i] = atlas.HeadBar + s.FlowEnd(toldAs(stage.Told), atlas.Flow{Beside: words}, px) + letters
		spare -= talls[i]
	}
	if spare < 0 {
		s.Cut = append(s.Cut, fmt.Sprintf("the stages by %d px", -spare))
	}
	more := max(0, spare/len(of.Stages))
	var models []Placed
	for i, stage := range of.Stages {
		tall := talls[i] + more
		s.barredWith(image.Rect(c.X, y, c.X+c.Room, y+tall), stage.Name, stage.Hued, canvas.SerifItalic)
		box := image.Rect(c.X+side, y+atlas.HeadBar+in, c.X+wide-side, y+tall-in)
		models = append(models, Placed{Of: stage.Model, Box: box})
		mid := box.Min.Y + box.Dy()/2
		s.Label(stage.Model.Right, image.Pt(c.X, mid), side, sidePx, canvas.SerifItalic, canvas.Start)
		s.Label(stage.Model.Left, image.Pt(c.X+wide, mid), side, sidePx, canvas.SerifItalic, canvas.End)
		words.TitleY = y + atlas.HeadBar + letters + min(more/2, loose)
		s.Told(p.readable(stage.Told), len(stage.Told), atlas.Flow{Beside: words, Foot: y + tall}, atlas.SmallPx, px)
		y += tall
	}
	p.Modelled(s.Sheet, models...)
}
