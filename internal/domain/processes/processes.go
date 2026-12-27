// Package processes is how the body works.
package processes

import (
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/keyed"

	"anatomica/internal/domain/things"
)

// Group is the one a process stands in; the headings are this app's own (FR-060).
type Group int

// The groups, in the order they are listed.
const (
	HeartAndVessels Group = iota
	Breathing
	Nerves
	MuscleAndBone
	Food
	Kidneys
	Hormones
	Defence
	Cells
	Growth
	Senses
	Groups // how many there are
)

// String is the group's heading.
func (g Group) String() string {
	return [Groups]string{
		"Heart and vessels", "Breathing", "Nerves", "Muscle and bone", "Food", "Kidneys and balance", "Hormones", "Defence and repair", "Cells at work", "From egg to age", "Senses",
	}[g]
}

// Process is something the body does.
type Process struct {
	ID, Name string
	Group    Group
	Words    []cited.Words
	Article  string
	Leads    []things.Ref
}

// List is all of them.
type List struct{ *keyed.List[Process] }

// New is a list of them.
func New(all []Process) *List {
	return &List{keyed.New(all, func(p *Process) string { return p.ID })}
}

// Of are those of a group.
func (l *List) Of(g Group) []*Process {
	return l.Where(func(p *Process) bool { return p.Group == g })
}
