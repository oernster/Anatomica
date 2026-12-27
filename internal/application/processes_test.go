package application_test

import (
	"slices"
	"strings"
	"testing"

	. "anatomica/internal/application"
	"anatomica/internal/domain/things"
)

func process(id string) things.Ref { return things.Ref{Kind: things.Process, ID: id} }

// FR-060: 104 processes in eleven groups, each in the list once; the list of a group has its own.
func TestTheProcesses(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Processes)
	of := d.TheProcesses()
	same(t, "all of them", of.All, 104)
	same(t, "the groups", len(of.Groups), 11)
	d.ListProcesses(0)
	same(t, "the title", d.Head().Title, "All processes")
	all := d.TheProcessList()
	same(t, "all are shown", all.All, 0)
	seen := map[string]int{}
	place := 0
	for i, g := range of.Groups {
		same(t, "a heading", all.Groups[i].Name, g.Name)
		d.ListProcesses(i + 1)
		same(t, "the title", d.Head().Title, g.Name)
		own := d.TheProcessList()
		same(t, "the way to all", own.All, 104)
		for n, r := range own.Groups[0].Rows {
			same(t, "on its card", g.Names[n], r.Name)
			same(t, "in the list of all", all.Groups[i].Rows[n].Name, r.Name)
			d.ListProcesses(0)
			d.SeeProcess(place)
			same(t, "the one opened", d.Head().Title, r.Name)
			seen[d.Page().Processes.Process]++
			d.First()
			same(t, "the way back is its group", d.Head().Title, g.Name)
			same(t, "and its place there", d.TheProcessList().At, n)
			place++
		}
	}
	for id, n := range seen {
		same(t, id, n, 1)
	}
	same(t, "each once", len(seen), 104)
	d.First()
	same(t, "to the groups", d.Page().Processes.View, AllProcesses)
}

// FR-061: every process has all its sentences in the order of its source; the heartbeat tells them
// stage by stage beside pictures and leads to the heart and to the cardiac muscle cell.
func TestOneProcess(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, p := range d.Processes.All() {
		d.See(process(p.ID))
		of := d.TheProcess()
		told := slices.Clone(of.Told)
		for _, s := range of.Stages {
			told = append(told, s.Told...)
		}
		var want []string
		for _, w := range p.Words {
			want = append(want, w.Sentences...)
		}
		same(t, p.ID, strings.Join(told, "\n"), strings.Join(want, "\n"))
		same(t, p.ID+" has pictures", len(of.Stages) > 0, p.ID == "the-heartbeat")
	}
	d.See(process("the-heartbeat"))
	same(t, "the word for it", d.Head().Kind, "Model")
	same(t, "its credit", d.Head().Credit, "Model: BodyParts3D, © DBCLS, CC BY 4.0. Words: Wikipedia, CC BY-SA 4.0.")
	of := d.TheProcess()
	for i, want := range []string{"ventricles", "right atrium", "ventricles"} {
		s := of.Stages[i]
		same(t, s.Name, s.Hued, "the heart cut open, from the front; in colour: "+want)
		for n := range s.Model.Hues {
			name := d.Body.Views.One(s.Model.View).Part(n).Name
			same(t, "what is in colour", strings.Contains(name, "ventricle") == (want == "ventricles"), true)
		}
		same(t, "something is in colour", len(s.Model.Hues) > 0, true)
	}
	for _, name := range []string{"Heart", "Cardiac muscle cell"} {
		d.See(process("the-heartbeat"))
		d.FollowProcess(slices.Index(of.Leads, name))
		same(t, "where it leads", d.Head().Title, name)
	}
}

// FR-060: the arrows go through all of them, round at both ends; on a list they go nowhere.
func TestTheArrowsOfAProcess(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Processes)
	d.ListProcesses(1)
	before := d.Page()
	d.Move(1)
	same(t, "on a list", d.Page(), before)
	d.SeeProcess(0)
	d.Move(1)
	same(t, "the second", d.Head().Title, "Heart's conduction")
	d.Move(-1)
	d.Move(-1)
	same(t, "the last", d.Head().Title, d.Processes.All()[103].Name)
}

// FR-062: the page of the senses says in the words of the source that more than five are
// recognised; seeing leads to the eye, the rod cell and visual perception.
func TestTheSenses(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeSenses()
	same(t, "the title", d.Head().Title, "Senses")
	same(t, "more than five", strings.HasSuffix(d.MoreSenses(), "many more are now recognized."), true)
	of := d.EverySense()
	same(t, "how many are shown", len(of), 6)
	same(t, "seeing", strings.Join(of[0].Leads, ", "), "Visual perception, Eye, Rod cell")
	same(t, "its photograph", of[0].Photo.ID+", "+of[0].Photographed, "retina, photograph: the retina")
	same(t, "the makers", strings.HasPrefix(d.Head().Credit, "Photographs: Librepath"), true)
	n := 0
	for _, s := range of {
		same(t, s.Name+" has words", s.Told != "", true)
		for _, name := range s.Leads {
			d.SeeSenses()
			d.FollowSense(n)
			same(t, s.Name+" leads to", d.Head().Title, name)
			n++
		}
	}
	d.ListSenses()
	same(t, "the list", len(d.TheProcessList().Groups[0].Rows), d.HowManySenses())
	d.SeeEyeAndEar()
	same(t, "the system", d.Page().Subject, Systems)
	same(t, "its name", d.Head().Title, "Eye and ear")
}

// FR-062: the organ and the cell of each sense are joined to it by the sources, not by us: the
// process leads to them; else they lead to the process, to one it leads to or to one that names it.
func TestTheSensesAreJoinedByTheSources(t *testing.T) {
	t.Parallel()
	d := opened()
	leads := func(of things.Ref) []things.Ref {
		if p := d.Processes.One(of.ID); p != nil && of.Kind == things.Process {
			return p.Leads
		}
		return d.Tissues.One(of.ID).Leads
	}
	near := func(a, b things.Ref) bool {
		return slices.Contains(leads(a), b) || slices.ContainsFunc(leads(a), func(r things.Ref) bool {
			return b.Kind == things.Cell && slices.Contains(leads(b), r)
		})
	}
	n := 0
	for _, s := range d.EverySense() {
		var of []things.Ref
		for range s.Leads {
			d.SeeSenses()
			d.FollowSense(n)
			shown, _ := d.Page().Shown()
			of = append(of, shown)
			n++
		}
		for _, r := range of[1:] {
			same(t, s.Name+": "+r.ID, near(of[0], r), true)
		}
	}
}

// FR-006, FR-009: a kept page of this subject shows itself again; what it does not have is mended.
func TestKeptPagesOfProcesses(t *testing.T) {
	t.Parallel()
	d := opened(Page{Subject: Processes, Processes: ProcessesAt{View: ProcessList, Listed: 3}}, Page{Subject: Processes, Processes: ProcessesAt{View: ProcessList, Listed: 99}})
	d.Return(0)
	same(t, "the group", d.Head().Title, "Nerves")
	d.See(process("osmosis"))
	same(t, "the choice stays", d.Page().Processes.Listed, 3)
	d.Return(1)
	same(t, "a group there is none of", d.Head().Title, "All processes")
}
