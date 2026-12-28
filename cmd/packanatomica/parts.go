package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"os"
	"path/filepath"

	shared "remarkablepro-common/infrastructure/sources"
	"remarkablepro-common/ui/canvas"

	"anatomica/internal/infrastructure/packed"
	"anatomica/internal/infrastructure/sources"
	"anatomica/internal/ui/layout"
)

// articles holds every sentence of Wikipedia to its article's revision (FR-014).
func (p packer) articles(ctx context.Context) (string, error) {
	of, _ := sources.Passages(p.all)
	return p.Articles(ctx, of)
}

// pages holds every sentence of any other page to it (FR-014).
func (p packer) pages(ctx context.Context) (string, error) {
	_, of := sources.Passages(p.all)
	return p.Pages(ctx, of, shared.Reading{})
}

// photographs makes the two pictures of each thing that has one and takes away those of nothing
// (FR-053, FR-070, FR-075).
func (p packer) photographs(ctx context.Context) (string, error) {
	return p.Photographs(ctx, canvas.Whole, packed.Photographs, shared.Shots(sources.Shots(p.all)))
}

const readable = 0o644

// quiz writes which structures have room for a finger in both layouts, a line for each (FR-103).
func (p packer) quiz(context.Context) (string, error) {
	var rooms []image.Point
	for _, g := range []layout.Geometry{layout.Landscape, layout.Portrait} {
		rooms = append(rooms, g.Body.Quiz.Figure.Size())
	}
	asks, err := sources.Touchable(p.all.Body, packed.View, rooms, layout.LeastTouch)
	if err != nil {
		return "", err
	}
	var out bytes.Buffer
	for i, a := range asks {
		line, err := json.Marshal(a)
		if err != nil {
			return "", err
		}
		out.WriteString(map[bool]string{true: "[", false: ",\n"}[i == 0])
		out.Write(line)
	}
	if len(asks) == 0 {
		out.WriteString("[")
	}
	out.WriteString("]\n")
	return fmt.Sprintf("%d structures may be asked for", len(asks)), os.WriteFile(filepath.Join(p.Folder, packed.QuizFile), out.Bytes(), readable)
}

// writeCredits writes who made what (FR-004).
func (p packer) writeCredits(context.Context) (string, error) {
	return p.WriteCredits(sources.Credits(p.all))
}
