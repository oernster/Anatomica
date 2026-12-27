package history

import "testing"

// FR-066, FR-070: a moment is found by who has a part in it and by its part of the world.
func TestMoments(t *testing.T) {
	t.Parallel()
	l := NewLine([]Moment{{ID: "a", People: []string{"galen"}, Region: "Europe"}, {ID: "b", Region: World}, {ID: "c", People: []string{"x", "galen"}, Region: World}})
	if got := l.Of("galen"); len(got) != 2 || got[0].ID != "a" || got[1].ID != "c" {
		t.Errorf("Galen has a part in %v", got)
	}
	if got := l.In("Europe"); len(got) != 1 || got[0].ID != "a" {
		t.Errorf("Europe has %v", got)
	}
}

// FR-070, FR-071: people are found by where they are from and plates by who made them.
func TestPeopleAndPlates(t *testing.T) {
	t.Parallel()
	if got := NewPeople([]Person{{ID: "a", Region: "Africa"}, {ID: "b", Region: "Europe"}}).From("Africa"); len(got) != 1 || got[0].ID != "a" {
		t.Errorf("Africa has %v", got)
	}
	p := NewPlates([]Plate{{ID: "a", Person: "vesalius"}, {ID: "b"}})
	if got := p.Of("vesalius"); len(got) != 1 || got[0].ID != "a" {
		t.Errorf("Vesalius made %v", got)
	}
	if got := p.Of(""); len(got) != 0 {
		t.Errorf("nobody made %v", got)
	}
}
