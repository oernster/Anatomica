package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"maps"
	"os"
	"path/filepath"
	"slices"

	shared "remarkablepro-common/infrastructure/sources"
	"remarkablepro-common/ui/canvas"

	"anatomica/internal/infrastructure/packed"
	"anatomica/internal/infrastructure/sources"
	"anatomica/internal/ui/layout"
)

const (
	readable = 0o644
	// megabyte is a million bytes.
	megabyte = 1e6
)

// articles holds every sentence of Wikipedia to its article's revision (FR-014).
func (p packer) articles(ctx context.Context) (string, error) {
	of, _ := sources.Passages(p.all)
	return fmt.Sprintf("%d sentences stand in their articles as they were read", shared.Sentences(of)), shared.Check(ctx, p.wiki, of)
}

// pages holds every sentence of any other page to it (FR-014).
func (p packer) pages(ctx context.Context) (string, error) {
	_, of := sources.Passages(p.all)
	stand, byEye := 0, 0
	var faults error
	for _, key := range slices.Sorted(maps.Keys(of)) {
		switch lacks, err := p.lacks(ctx, of[key].From.Address, of[key].Sentences); {
		case errors.Is(err, shared.ErrNoWords):
			byEye += len(of[key].Sentences)
		case err != nil:
			faults = errors.Join(faults, fmt.Errorf("%s: %w", key, err))
		default:
			stand += len(of[key].Sentences) - len(lacks)
			for _, s := range lacks {
				faults = errors.Join(faults, fmt.Errorf("%s: %w: %s: %q", key, shared.ErrSource, of[key].From.Address, s))
			}
		}
	}
	return fmt.Sprintf("%d sentences stand in their pages; %d are for an eye to read", stand, byEye), faults
}

// lacks are the sentences that the page at an address does not have.
func (p packer) lacks(ctx context.Context, address string, sentences []string) (out []string, err error) {
	body, err := p.from.Bytes(ctx, address)
	if err != nil {
		return nil, err
	}
	plain, err := shared.Plain(body)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(slices.Clone(sentences), func(s string) bool { return shared.Stands(plain, s) }), nil
}

// photographs makes the two pictures of each thing that has one and takes away those of nothing
// (FR-053, FR-070, FR-075).
func (p packer) photographs(ctx context.Context) (string, error) {
	var shots []shared.Shot
	for _, s := range sources.Shots(p.all) {
		shots = append(shots, s.Shot)
	}
	size, err := shared.Shoot(ctx, p.from, originals, canvas.Whole, filepath.Join(p.folder, packed.Photographs), shots)
	return fmt.Sprintf("%d photographs made, %.1f MB", len(shots), float64(size)/megabyte), err
}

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
	return fmt.Sprintf("%d structures may be asked for", len(asks)), os.WriteFile(filepath.Join(p.folder, packed.QuizFile), out.Bytes(), readable)
}

// writeCredits writes who made what (FR-004).
func (p packer) writeCredits(context.Context) (string, error) {
	text := sources.Credits(p.all)
	return fmt.Sprintf("%s written, %d bytes", p.credits, len(text)), os.WriteFile(p.credits, []byte(text), readable)
}
