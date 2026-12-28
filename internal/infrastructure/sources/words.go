// Package sources is what the app has built in, by the sources it names. Only
// cmd/packanatomica uses it, never the app.
package sources

import (
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/passage"
	"remarkablepro-common/infrastructure/sources"

	"anatomica/internal/infrastructure/packed"
)

// Words are all the sentences built in, wherever they stand.
func Words(all packed.All) (out []sources.Told) {
	add := func(of string, some ...cited.Words) {
		for _, w := range some {
			out = append(out, sources.Told{Of: of, Words: w})
		}
	}
	for _, s := range all.Body.Systems.All() {
		add(s.ID, s.Words...)
		for _, d := range s.Divisions {
			add(s.ID+": "+d.Name, d.Words...)
		}
	}
	for _, s := range all.Body.All() {
		add(s.ID, s.Words...)
	}
	for _, d := range all.Body.Differing("") {
		add(d.Of+" differs", d.Words)
	}
	for _, e := range all.Tissues.All() {
		add(e.ID, e.Words...)
	}
	for _, s := range all.Tissues.Steps {
		if s.Joins != nil {
			add(s.ID, *s.Joins)
		}
	}
	for _, p := range all.Processes.All() {
		add(p.ID, p.Words...)
	}
	for _, m := range all.Moments.All() {
		add(m.ID, m.Words...)
	}
	for _, p := range all.People.All() {
		add(p.ID, p.Words...)
	}
	for _, p := range all.Plates.All() {
		add(p.ID, p.Words...)
		for _, w := range p.Wrong {
			add(p.ID, w.Words)
		}
	}
	for _, w := range all.Seeing.All() {
		for _, s := range w.Says {
			add(w.ID, s.Words)
		}
	}
	for _, t := range all.Seeing.Terms.All() {
		add(t.ID, t.Words...)
	}
	return out
}

// Passages are the sentences built in, by what each is of: those of Wikipedia's articles, then
// those of other pages.
func Passages(all packed.All) (articles map[string]passage.Passage, pages map[string]cited.Words) {
	return sources.Passages(Words(all))
}
