package main

import (
	"image"
	"reflect"
	"testing"

	"anatomica/internal/infrastructure/packed"
	"anatomica/internal/infrastructure/sources"
	"anatomica/internal/ui/layout"
)

// FR-103: what is built in is what the pictures and the pages of today have room for.
func TestTheQuizIsUpToDate(t *testing.T) {
	t.Parallel()
	all, err := packed.Load()
	if err != nil {
		t.Fatal(err)
	}
	got, err := sources.Touchable(all.Body, packed.View, []image.Point{layout.Landscape.Body.Quiz.Figure.Size(), layout.Portrait.Body.Quiz.Figure.Size()}, layout.LeastTouch)
	if err != nil || !reflect.DeepEqual(got, all.Body.Asks()) {
		t.Errorf("run: go run ./cmd/packanatomica -only quiz (%v)", err)
	}
}
