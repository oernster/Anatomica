package sources

import (
	"errors"
	"image"
	"image/color"
	"reflect"
	"testing"

	"anatomica/internal/domain/body"
)

// FR-103: the largest square within a part is found wherever it is, not one across two parts.
func TestTheLargestSquares(t *testing.T) {
	t.Parallel()
	m := image.NewGray16(image.Rect(0, 0, 7, 4))
	for _, r := range []struct {
		at image.Rectangle
		n  uint16
	}{{image.Rect(0, 0, 3, 3), 1}, {image.Rect(3, 0, 7, 4), 2}, {image.Rect(0, 3, 3, 4), 3}} {
		for y := r.at.Min.Y; y < r.at.Max.Y; y++ {
			for x := r.at.Min.X; x < r.at.Max.X; x++ {
				m.SetGray16(x, y, color.Gray16{Y: r.n})
			}
		}
	}
	if got := squares(m); !reflect.DeepEqual(got, map[int]int{1: 3, 2: 4, 3: 1}) {
		t.Errorf("%v", got)
	}
}

// FR-103: a structure too small in a room, alone in its picture or of the reproductive system is not
// asked for; a picture that cannot be read is told.
func TestWhatMayBeTouched(t *testing.T) {
	t.Parallel()
	const wide, high, least = 8, 4, 20
	m := image.NewGray16(image.Rect(0, 0, wide, high))
	for y := range high {
		for x := range high {
			m.SetGray16(x, y, color.Gray16{Y: 1})
		}
	}
	m.SetGray16(wide-1, 0, color.Gray16{Y: 2})
	m.SetGray16(wide-1, high-1, color.Gray16{Y: 3}) // on no list
	read := func(string) (*image.Gray, *image.Gray16, error) { return nil, m, nil }
	list := func(system string, parts ...body.Part) *body.List {
		return body.New([]body.Structure{{ID: "a", Alone: "one_a", Systems: []string{system}}, {ID: "b"}}, nil, nil, []body.View{{ID: "one_a", Parts: parts}, {ID: "v", Parts: parts}}, nil, nil)
	}
	a, b := body.Part{Name: "A", Of: []string{"a"}}, body.Part{Name: "B", Of: []string{"b"}}
	roomy, tight := image.Pt(80, 80), image.Pt(8, 80)
	for what, c := range map[string]struct {
		of    *body.List
		rooms []image.Point
		want  int
	}{
		"large enough": {list("", a, b), []image.Point{roomy}, 1}, "too small in one room": {list("", a, b), []image.Point{roomy, tight}, 0},
		"no other to touch": {list("", a), []image.Point{roomy}, 0}, "kept apart": {list(body.Reproductive, a, b), []image.Point{roomy}, 0},
	} {
		got, err := Touchable(c.of, read, c.rooms, least)
		if err != nil || len(got) != c.want || c.want > 0 && got[0] != (body.Ask{Structure: "a", View: "v"}) {
			t.Errorf("%s: %v, %v", what, got, err)
		}
	}
	gone := errors.New("gone")
	if _, err := Touchable(list("", a, b), func(string) (*image.Gray, *image.Gray16, error) { return nil, nil, gone }, []image.Point{roomy}, least); !errors.Is(err, gone) {
		t.Errorf("a picture that cannot be read: %v", err)
	}
}
