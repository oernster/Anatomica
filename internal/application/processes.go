package application

import (
	"anatomica/internal/domain/processes"
	"anatomica/internal/domain/things"
)

// ProcessesView is a page of this subject. What is kept has its number, so a new one goes at the
// end.
type ProcessesView int

const (
	AllProcesses ProcessesView = iota // the groups, each with its first ones
	OneProcess
	TheSenses // FR-062
	ProcessList
	processesViews
)

// ProcessesAt is where the reader is in how the body works. Process is the ID of the one last
// looked at; Listed is the group that the list shows, counted from 1; 0 shows all of them.
type ProcessesAt struct {
	View    ProcessesView
	Process string
	Listed  int
}

func (at ProcessesAt) shown() things.Ref {
	if at.View == OneProcess {
		return things.Ref{Kind: things.Process, ID: at.Process}
	}
	return things.Ref{}
}

func (at ProcessesAt) with(from ProcessesAt) ProcessesAt {
	switch at.View = from.View; at.View {
	case OneProcess:
		at.Process = from.Process
	case ProcessList:
		at.Listed = from.Listed
	}
	return at
}

// processesTopic is the desk as this subject uses it.
type processesTopic struct{ ofSubject }

// Basis is the word for what is showing: the heartbeat stands beside pictures of a model.
func (t processesTopic) Basis() string {
	if t.beats() {
		return modelled
	}
	return sourced
}

func (t processesTopic) Heading() string {
	switch at := t.page.Processes; {
	case at.View == TheSenses:
		return "Senses"
	case at.View == ProcessList && at.Listed > 0:
		return processes.Group(at.Listed - 1).String()
	case at.View == ProcessList:
		return "All processes"
	}
	return t.ofSubject.Heading()
}

func (t processesTopic) Called() string { return t.Heading() }

func (t processesTopic) Credits() string {
	switch {
	case t.beats():
		return "Model: " + teachingCredit + ". " + t.wordsFrom(wordsAre)
	case t.page.Processes.View == TheSenses:
		var of []*MicroPhoto
		for _, s := range t.EverySense() {
			of = append(of, s.Photo)
		}
		return microPhotosBy(of) + wordsAre
	}
	return t.wordsFrom(wordsAre + " The headings are our own.")
}

func (t processesTopic) Mend(p *Page) {
	at := &p.Processes
	if at.View < 0 || at.View >= processesViews || at.View == OneProcess && t.Desk.Processes.One(at.Process) == nil {
		at.View = AllProcesses
	}
	if at.Listed < 0 || at.Listed > int(processes.Groups) {
		at.Listed = 0
	}
}

func (t processesTopic) Enter() { t.page.Processes.View = AllProcesses }

// Lead goes from a process to the list of its group, from a list to the groups.
func (t processesTopic) Lead() {
	at := &t.page.Processes
	if at.View != OneProcess {
		t.Enter()
		return
	}
	at.View, at.Listed = ProcessList, int(t.Desk.Processes.One(at.Process).Group)+1
}

// Step goes to the process before or after, group after group.
func (t processesTopic) Step(n int) {
	if at := &t.page.Processes; at.View == OneProcess {
		at.Process = t.Desk.Processes.Beside(at.Process, n)
	}
}

func (t processesTopic) Behind() (heading string, words []string) {
	return t.behind(t.told(), wholeSentences, "The models beside them: "+teachingCredit+".")
}

// ProcessGroup is a group on its card: how many it has and their names.
type ProcessGroup struct {
	Name  string
	Names []string
}

// ProcessesPage is the page this subject opens on: the groups (FR-060) and how many processes
// there are.
type ProcessesPage struct {
	Groups []ProcessGroup
	All    int
}

// TheProcesses is that page.
func (d *Desk) TheProcesses() ProcessesPage {
	of := ProcessesPage{All: len(d.Processes.All())}
	for g := range processes.Groups {
		group := ProcessGroup{Name: g.String()}
		for _, p := range d.Processes.Of(g) {
			group.Names = append(group.Names, p.Name)
		}
		of.Groups = append(of.Groups, group)
	}
	return of
}

// listedProcesses are those of the list showing.
func (d *Desk) listedProcesses() (out []*processes.Process) {
	listed := d.page.Processes.Listed
	return d.Processes.Where(func(p *processes.Process) bool { return listed == 0 || int(p.Group) == listed-1 })
}

// ProcessesListed is the list showing: one group or all of them under their headings. At is the
// place of the one last looked at among the rows.
type ProcessesListed struct {
	Groups []SmallGroup
	At     int
	All    int // how many processes there are; 0 on the list of all of them
}

// TheProcessList is that list.
func (d *Desk) TheProcessList() (of ProcessesListed) {
	if d.page.Processes.Listed > 0 {
		of.All = len(d.Processes.All())
	}
	for i, p := range d.listedProcesses() {
		name := ""
		if of.All == 0 {
			name = p.Group.String()
		}
		if last := len(of.Groups) - 1; last < 0 || of.Groups[last].Name != name {
			of.Groups = append(of.Groups, SmallGroup{Name: name})
		}
		if p.ID == d.page.Processes.Process {
			of.At = i
		}
		into := &of.Groups[len(of.Groups)-1]
		into.Rows = append(into.Rows, SmallRow{Name: p.Name})
	}
	return of
}

// ListProcesses shows the list of a group by its place counted from 1; 0 is all of them;
// SeeProcess the one in a place of it.
func (d *Desk) ListProcesses(listed int) {
	d.page.Processes.View, d.page.Processes.Listed = ProcessList, listed
}

func (d *Desk) SeeProcess(i int) {
	d.page.Processes.View, d.page.Processes.Process = OneProcess, d.listedProcesses()[i].ID
}
