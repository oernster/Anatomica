package packed

import (
	"errors"
	"testing"
	"testing/fstest"

	"remarkablepro-common/domain/figures"

	"anatomica/internal/domain/body"
	"anatomica/internal/domain/things"
	"anatomica/internal/domain/tissues"
)

// load is what is built in.
func load(t *testing.T) All {
	t.Helper()
	all, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	return all
}

// FR-035, FR-038, FR-051, FR-060, FR-065, FR-070, FR-075, FR-080: what is built in reads and holds
// together, with as many of each as the research has.
func TestWhatIsBuiltIn(t *testing.T) {
	t.Parallel()
	all := load(t)
	for what, c := range map[string]struct{ got, want int }{
		"systems": {len(all.Body.Systems.All()), 12}, "regions": {len(all.Body.Regions.All()), 7}, "structures": {len(all.Body.All()), 399},
		"tissues": {len(all.Tissues.Of(things.Tissue)), 40}, "cells": {len(all.Tissues.Of(things.Cell)), 78}, "parts of cells": {len(all.Tissues.Of(things.Part)), 29},
		"molecules": {len(all.Tissues.Of(things.Molecule)), 16}, "micrographs": {len(all.Tissues.Micrographs.All()), 109}, "steps": {len(all.Tissues.Steps), 7},
		"processes": {len(all.Processes.All()), 104}, "moments": {len(all.Moments.All()), 89}, "people": {len(all.People.All()), 48}, "plates": {len(all.Plates.All()), 40},
		"ways": {len(all.Seeing.All()), 6}, "terms": {len(all.Seeing.Terms.All()), 129}, "experiments": {len(all.Laboratory.All()), 12}, "differences": {len(all.Body.Differing("")), 41}, "energies": {len(all.Laboratory.Beams), 6},
		"in no system": {len(all.Body.InNoSystem()), 11},
	} {
		if c.got != c.want {
			t.Errorf("%d %s, not %d", c.got, what, c.want)
		}
	}
}

// FR-003, FR-053, FR-070, FR-075: whatever is said to be photographed is, whole and small.
func TestEveryPhotographIsThere(t *testing.T) {
	t.Parallel()
	all := load(t)
	var keys []string
	for _, m := range all.Tissues.Micrographs.All() {
		keys = append(keys, OfAMicrograph+m.ID)
	}
	for _, p := range all.People.All() {
		if p.Portrait != nil {
			keys = append(keys, OfAPerson+p.ID)
		}
	}
	for _, p := range all.Plates.All() {
		keys = append(keys, OfAPlate+p.ID)
	}
	for _, key := range keys {
		for _, small := range []bool{true, false} {
			if _, err := Picture(key, small); err != nil {
				t.Errorf("%s: %v", key, err)
			}
		}
	}
	if _, err := Picture("none", true); err == nil {
		t.Error("a photograph of nothing")
	}
}

// folder is a whole set of empty lists with one file in the place of its own.
func folder(name, body string) fstest.MapFS {
	in := fstest.MapFS{}
	for _, f := range Lists {
		in[f] = &fstest.MapFile{Data: []byte("[]")}
	}
	in[name] = &fstest.MapFile{Data: []byte(body)}
	return in
}

// Files that are missing, no data or name what is not there are refused.
func TestBadDataIsRefused(t *testing.T) {
	t.Parallel()
	if _, err := Read(folder(MomentsFile, `[{"ID": "a", "Region": "Europe", "Sort": "law", "Date": "1832"}]`)); err != nil {
		t.Errorf("good data: %v", err)
	}
	for what, in := range map[string]fstest.MapFS{
		"no files": {}, "no data": folder(StructuresFile, "{"), "two of one name": folder(TermsFile, `[{"ID": "a"}, {"ID": "a"}]`), "no name": folder(TermsFile, `[{}]`),
		"a system": folder(StructuresFile, `[{"ID": "a", "Systems": ["b"]}]`), "a region": folder(StructuresFile, `[{"ID": "a", "Regions": ["b"]}]`),
		"a whole": folder(StructuresFile, `[{"ID": "a", "PartOf": ["b"]}]`), "a picture": folder(StructuresFile, `[{"ID": "a", "Alone": "one_a"}]`),
		"facts of no source": folder(StructuresFile, `[{"ID": "a", "Facts": [{"Name": "Vein", "Says": "x"}]}]`),
		"a fact in dispute":  folder(StructuresFile, `[{"ID": "a", "Facts": [{"Name": "Vein", "Says": "x"}], "FactsFrom": {}, "Differs": ["Vein"]}]`),
		"a lead":             folder(StructuresFile, `[{"ID": "a", "Leads": [{"Kind": "process", "ID": "b"}]}]`), "a kind": folder(ProcessesFile, `[{"ID": "a", "Leads": [{"Kind": "tail", "ID": "b"}]}]`),
		"a difference of nothing": folder(DifferencesFile, `[{"Of": "a", "Sort": "Muscles", "Words": {"Sentences": ["x"]}}]`),
		"a question of nothing":   folder(QuizFile, `[{"Structure": "a", "View": "b"}]`),
		"a view of nobody":        folder(ViewsFile, `[{"ID": "a", "Seen": "front", "MM": 1, "Parts": [{}]}]`),
		"a side":                  folder(ViewsFile, `[{"ID": "a", "Body": "man", "Seen": "under", "MM": 1, "Parts": [{}]}]`), "no scale": folder(ViewsFile, `[{"ID": "a", "Body": "man", "Seen": "front", "Parts": [{}]}]`),
		"a part of nothing": folder(ViewsFile, `[{"ID": "a", "Body": "man", "Seen": "front", "MM": 1, "Parts": [{"Of": ["b"]}]}]`),
		"a layer":           folder(RegionsFile, `[{"ID": "a", "Layers": [{"Name": "Bones", "View": "b"}]}]`), "a micrograph": folder(EntriesFile, `[{"ID": "a", "Kind": "cell", "Micrograph": "b"}]`),
		"a sort of entry": folder(EntriesFile, `[{"ID": "a", "Kind": "person"}]`), "whose": folder(MicrographsFile, `[{"ID": "a"}]`), "a step alone": folder(StepsFile, `[{"ID": "a", "Joins": {}}]`),
		"a group": folder(ProcessesFile, `[{"ID": "a", "Group": 11}]`), "a sort of moment": folder(MomentsFile, `[{"ID": "a", "Region": "Europe", "Sort": "dreamt", "Date": "1"}]`),
		"no date": folder(MomentsFile, `[{"ID": "a", "Region": "Europe", "Sort": "law"}]`), "a home": folder(PeopleFile, `[{"ID": "a", "Region": "Atlantis"}]`), "no home": folder(PeopleFile, `[{"ID": "a"}]`),
		"a maker": folder(PlatesFile, `[{"ID": "a", "Person": "b"}]`), "a lead of a way": folder(WaysFile, `[{"ID": "a", "Leads": [{"Kind": "moment", "ID": "b"}]}]`), "an experiment": folder(ExperimentsFile, `[{"ID": "a"}]`),
	} {
		if _, err := Read(in); !errors.Is(err, ErrData) {
			t.Errorf("%s: answered %v", what, err)
		}
	}
}

// FR-024, FR-025, FR-026, FR-045: every picture of a model reads, is as large as its list says and has no
// point whose part is not on the list; each of the largest parts shows somewhere.
func TestThePicturesOfTheModels(t *testing.T) {
	t.Parallel()
	for _, v := range load(t).Body.Views.All() {
		grey, numbers, err := View(v.ID)
		if err != nil || grey.Rect.Dx() != v.Wide || grey.Rect.Dy() != v.High {
			t.Errorf("%s: %v", v.ID, err)
			continue
		}
		most := 0
		for y := range v.High {
			for x := range v.Wide {
				most = max(most, int(numbers.Gray16At(x, y).Y))
			}
		}
		if most == 0 || most > len(v.Parts) {
			t.Errorf("%s: its map goes to %d of %d", v.ID, most, len(v.Parts))
		}
	}
	if _, _, err := View("none"); err == nil {
		t.Error("a picture of nothing")
	}
}

// across is where the middle of a structure is in a picture, as a share of its width.
func across(t *testing.T, l *body.List, view, structure string) float64 {
	t.Helper()
	v := l.Views.One(view)
	_, numbers, err := View(view)
	if v == nil || err != nil {
		t.Fatalf("%s: %v", view, err)
	}
	its := map[uint16]bool{}
	for _, n := range v.Holding(structure) {
		its[uint16(n)] = true
	}
	sum, n := 0, 0
	for y := range v.High {
		for x := range v.Wide {
			if its[numbers.Gray16At(x, y).Y] {
				sum, n = sum+x, n+1
			}
		}
	}
	if n == 0 {
		t.Fatalf("%s does not show %s", view, structure)
	}
	return float64(sum) / float64(n) / float64(v.Wide)
}

// FR-029, NFR-GEOMETRY-001: from the front the liver is on the left of the picture, which is the body's
// right, the spleen on the other side; from the back it is the other way round. The left
// ventricle, whose tip is the heart's, is nearer the body's left than the right atrium.
func TestTheSidesOfTheBody(t *testing.T) {
	t.Parallel()
	l := load(t).Body
	for _, c := range []struct{ view, left, right string }{
		{"organs_front", "liver", "spleen"}, {"organs_back", "spleen", "liver"}, {"region_abdomen_organs", "liver", "spleen"},
		{"bp_heart_section", "right-cardiac-atrium", "heart-left-ventricle"},
	} {
		if a, b := across(t, l, c.view, c.left), across(t, l, c.view, c.right); a >= b {
			t.Errorf("%s: %s at %.2f is not left of %s at %.2f", c.view, c.left, a, c.right, b)
		}
	}
}

// FR-096: the weakening of beams stands with the digits its source prints, by energy.
func TestTheBeams(t *testing.T) {
	t.Parallel()
	last := 0
	for _, b := range load(t).Laboratory.Beams {
		if b.KeV <= last || b.Water.Digits <= 0 || b.Air.Digits <= 0 || b.Bone.Digits <= 0 || b.From.Name == "" {
			t.Errorf("%d keV: %+v", b.KeV, b)
		}
		last = b.KeV
	}
	if got := load(t).Laboratory.Beams[0].Water; got != (figures.Decimal{Digits: 267, Places: 3}) {
		t.Errorf("water at 40 keV is %v", got)
	}
}

// FR-050, FR-052: the seven steps go from the body to a molecule, each of a thing there is and each
// but the last joined to the next; the red blood cell shows the smear.
func TestTheSteps(t *testing.T) {
	t.Parallel()
	l := load(t).Tissues
	want := []things.Kind{"", things.System, things.Structure, things.Tissue, things.Cell, things.Part, things.Molecule}
	for i, s := range l.Steps {
		if kind := (&tissues.Step{Of: s.Of}).Of; (kind == nil) != (i == 0) || kind != nil && kind.Kind != want[i] {
			t.Errorf("step %d is %+v", i+1, s)
		}
	}
	if e := l.One("red-blood-cell"); e == nil || e.Micrograph != "blood" {
		t.Errorf("the red blood cell shows %v", e)
	}
}
