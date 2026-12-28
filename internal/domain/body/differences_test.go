package body

import "testing"

// FR-101: the differences are listed by their sorts and found by the structure they are of.
func TestWhatDiffers(t *testing.T) {
	t.Parallel()
	l := New(nil, nil, nil, nil, []Difference{{Of: "sternum", Sort: Sorts[0], Share: 5}, {Of: "kidney", Sort: Sorts[3]}, {Of: "femur", Sort: Sorts[0]}}, nil)
	for sort, want := range map[string]int{"": 3, Sorts[0]: 2, Sorts[3]: 1, Sorts[1]: 0} {
		if got := len(l.Differing(sort)); got != want {
			t.Errorf("%q has %d, not %d", sort, got, want)
		}
	}
	if one := l.DifferenceOf("sternum"); one == nil || one.Share != 5 {
		t.Errorf("the sternum's is %v", one)
	}
	if one := l.DifferenceOf("heart"); one != nil {
		t.Errorf("the heart's is %v", one)
	}
}
