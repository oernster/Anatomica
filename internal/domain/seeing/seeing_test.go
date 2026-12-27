package seeing

import "testing"

// FR-080: each way and each term is found by its ID.
func TestFinding(t *testing.T) {
	t.Parallel()
	l := New([]Way{{ID: "ct"}}, []Term{{ID: "dorsal"}})
	if l.One("ct") == nil || l.Terms.One("dorsal") == nil || l.One("dorsal") != nil {
		t.Error("a way or a term is not where it belongs")
	}
}
