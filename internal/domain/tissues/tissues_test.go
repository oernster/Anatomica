package tissues

import (
	"testing"

	"anatomica/internal/domain/things"
)

// FR-051: each kind is listed by itself, cells by the groups they work in.
func TestOfAKind(t *testing.T) {
	t.Parallel()
	l := New([]Entry{{ID: "late", Kind: things.Cell, Group: 3}, {ID: "bone", Kind: things.Tissue}, {ID: "early", Kind: things.Cell, Group: 1}, {ID: "next", Kind: things.Cell, Group: 3}}, nil, nil)
	got := ""
	for _, e := range l.Of(things.Cell) {
		got += e.ID + " "
	}
	if got != "early late next " {
		t.Errorf("the cells are %s", got)
	}
}

// A micrograph is found by its structure; one of none is shown for nothing.
func TestShowing(t *testing.T) {
	t.Parallel()
	l := New(nil, []Micrograph{{ID: "a", Structure: "skin"}, {ID: "b"}}, []Step{{ID: "body"}})
	if got := l.Showing("skin"); len(got) != 1 || got[0].ID != "a" {
		t.Errorf("the skin is shown by %v", got)
	}
	if got := l.Showing(""); len(got) != 0 {
		t.Errorf("nothing is shown by %v", got)
	}
}
