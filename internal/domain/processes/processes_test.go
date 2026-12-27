package processes

import "testing"

// FR-060: every process stands in one group and every group has a heading of its own.
func TestGroups(t *testing.T) {
	t.Parallel()
	l := New([]Process{{ID: "a", Group: Senses}, {ID: "b", Group: Food}, {ID: "c", Group: Senses}})
	if got := l.Of(Senses); len(got) != 2 || got[0].ID != "a" || got[1].ID != "c" {
		t.Errorf("the senses are %v", got)
	}
	seen := map[string]bool{"": true}
	for g := range Groups {
		if seen[g.String()] {
			t.Errorf("group %d is called %q", g, g)
		}
		seen[g.String()] = true
	}
}
