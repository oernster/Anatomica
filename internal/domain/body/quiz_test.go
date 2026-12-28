package body

import "testing"

// FR-103: what is asked for is of one sort beside all; a muscle that is of the skeleton too counts there.
func TestWhatAQuizAsksFor(t *testing.T) {
	t.Parallel()
	asks := []Ask{{"skull", "a"}, {"biceps", "a"}, {"heart", "b"}, {"both", "b"}}
	l := New([]Structure{{ID: "skull", Systems: []string{Skeletal}}, {ID: "biceps", Systems: []string{Muscular}}, {ID: "heart"}, {ID: "both", Systems: []string{Muscular, Skeletal}}}, nil, nil, nil, nil, asks)
	for sort, want := range map[Sort][]Ask{Any: asks, Bones: {asks[0], asks[3]}, Muscles: {asks[1]}, Rest: {asks[2]}} {
		got := l.AsksOf(sort)
		if len(got) != len(want) {
			t.Errorf("%d: %v", sort, got)
			continue
		}
		for i := range got {
			if got[i] != want[i] {
				t.Errorf("%d: %v", sort, got)
			}
		}
	}
	if len(l.Asks()) != len(asks) {
		t.Errorf("all are %v", l.Asks())
	}
}
