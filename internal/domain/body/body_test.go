package body

import (
	"maps"
	"slices"
	"testing"

	"remarkablepro-common/domain/cited"

	"anatomica/internal/domain/things"
)

func told(n int) []cited.Words {
	return []cited.Words{{Sentences: slices.Repeat([]string{"It is so."}, n)}}
}

func ids(some []*Structure) (out []string) {
	for _, s := range some {
		out = append(out, s.ID)
	}
	return out
}

var sample = New([]Structure{
	{ID: "arm", Systems: []string{"skeletal"}, Regions: []string{"upper-limb"}, Alone: "one_arm", Words: told(2), Leads: []things.Ref{{Kind: things.Structure, ID: "hand"}}},
	{ID: "hand", Systems: []string{"skeletal", "muscular"}, PartOf: []string{"arm"}, Alone: "one_hand", Words: told(1)},
	{ID: "womb", Systems: []string{Reproductive}, Alone: "one_womb", Words: told(3)},
	{ID: "fold", Words: told(3)},
}, []System{{ID: "skeletal"}}, []Region{{ID: "upper-limb"}}, []View{{ID: "bones"}}, nil, nil)

// FR-037, FR-038: each belongs where its sources put it; one they put nowhere is in no system.
func TestWhereTheyBelong(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		got  []*Structure
		want []string
	}{
		"skeletal": {sample.In("skeletal"), []string{"arm", "hand"}}, "the upper limb": {sample.At("upper-limb"), []string{"arm"}},
		"no system": {sample.InNoSystem(), []string{"fold"}}, "parts of the arm": {sample.PartsOf("arm"), []string{"hand"}},
	} {
		if got := ids(c.got); !slices.Equal(got, c.want) {
			t.Errorf("%s has %v, not %v", name, got, c.want)
		}
	}
	if sample.Systems.One("skeletal") == nil || sample.Regions.One("upper-limb") == nil || sample.Views.One("bones") == nil {
		t.Error("a system, a region or a picture is not found")
	}
}

// FR-022: the day's has a picture and two sentences and is none of the reproductive system.
func TestForADay(t *testing.T) {
	t.Parallel()
	if got := ids(sample.ForADay()); !slices.Equal(got, []string{"arm"}) {
		t.Errorf("the day takes one of %v", got)
	}
}

// FR-026: a part is found by its number; the paper is none.
func TestPartsOfAPicture(t *testing.T) {
	t.Parallel()
	v := View{Parts: []Part{{Name: "Left hand", Of: []string{"hand", "arm"}, Hue: "red"}, {Name: "Left arm", Of: []string{"arm"}}}}
	if got := v.Holding("arm"); !slices.Equal(got, []int{1, 2}) {
		t.Errorf("the arm is %v", got)
	}
	if v.Part(0) != nil || v.Part(3) != nil || v.Part(2).Name != "Left arm" {
		t.Error("a part is not that of its number")
	}
	if got := v.Hues(); !maps.Equal(got, map[int]string{1: "red"}) {
		t.Errorf("the colours are %v", got)
	}
	if got := BackOf("one_arm"); got != "one_arm_back" {
		t.Errorf("the back of it is %s", got)
	}
}
