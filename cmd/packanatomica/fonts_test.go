package main

import (
	"strings"
	"testing"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"anatomica/internal/infrastructure/packed"
	"anatomica/internal/infrastructure/sources"
)

// FR-021: the fonts have every letter of the words built in, so none is drawn as a box.
func TestTheFontsHaveEveryLetter(t *testing.T) {
	t.Parallel()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	has := atlas.Has(fonts)
	lacks := func(words string) bool { return strings.ContainsFunc(words, func(r rune) bool { return !has(r) }) }
	if !lacks("a brush (筆)") {
		t.Error("a letter no font has goes unseen")
	}
	all, err := packed.Load()
	if err != nil {
		t.Fatal(err)
	}
	held := func(who string, words ...string) {
		for _, w := range words {
			if lacks(w) {
				t.Errorf("%s: %q cannot be drawn", who, w)
			}
		}
	}
	for _, w := range sources.Words(all) {
		held(w.Of, append(w.Sentences, w.From.Name)...)
	}
	for _, s := range all.Body.Systems.All() {
		held(s.ID, s.Name, s.Lacks)
	}
	for _, s := range all.Body.All() {
		held(s.ID, append(s.Also, s.Name, s.Unshown)...)
		for _, f := range s.Facts {
			held(s.ID, f.Name, f.Says)
		}
	}
	for _, v := range all.Body.Views.All() {
		held(v.ID, v.Shows)
		for _, p := range v.Parts {
			held(v.ID, p.Name)
		}
	}
	for _, e := range all.Tissues.All() {
		held(e.ID, append(e.Also, e.Name)...)
	}
	for _, m := range all.Tissues.Micrographs.All() {
		held(m.ID, m.Shows, m.Whose, m.Stain, m.Microscope, m.Bar)
	}
	for _, p := range all.Processes.All() {
		held(p.ID, p.Name)
	}
	for _, m := range all.Moments.All() {
		held(m.ID, m.Label, m.Date, m.Place)
	}
	for _, p := range all.People.All() {
		held(p.ID, p.Name, p.Role, p.Life)
	}
	for _, p := range all.Plates.All() {
		held(p.ID, p.Shows, p.Title, p.Work, p.Maker, p.Place, p.Date, p.Animal, p.Writing)
	}
	for _, t := range all.Seeing.Terms.All() {
		held(t.ID, t.Name)
	}
	for _, e := range all.Laboratory.All() {
		held(e.ID, append(append(append(e.Formulas, e.Granted...), e.Silent...), e.Title)...)
		for _, l := range e.Letters {
			held(e.ID, l.Letter, l.Means, l.Unit)
		}
	}
	for _, s := range sources.Shots(all) {
		held(s.Key, s.Maker, s.Licence)
	}
}
