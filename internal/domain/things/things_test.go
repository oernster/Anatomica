package things

import (
	"slices"
	"testing"
)

// Every kind has a word of its own; another has none.
func TestWords(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{"": true}
	for _, n := range Named {
		if w := n.Word; seen[w] || n.Kind.Word() != w {
			t.Errorf("%s is called %q", n.Kind, w)
		}
		seen[n.Word] = true
	}
	if w := Kind("none").Word(); w != "" {
		t.Errorf("no kind is called %q", w)
	}
}

// Those of one kind are picked in their order.
func TestOfAKind(t *testing.T) {
	t.Parallel()
	some := []Ref{{Cell, "b"}, {Tissue, "c"}, {Cell, "a"}}
	if got := Of(Cell, some); !slices.Equal(got, []string{"b", "a"}) {
		t.Errorf("the cells are %v", got)
	}
}
