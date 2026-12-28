package packed

import (
	"encoding/json"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/domain/cited"

	"anatomica/internal/domain/history"
	"anatomica/internal/domain/processes"
	"anatomica/internal/domain/things"
	"anatomica/internal/domain/tissues"
)

// wordless are the structures that no source held has a free sentence about: their pages say so
// (FR-005).
var wordless = []string{"brocas-area", "greater-omentum", "breast"}

// told are the words of everything that has a page, by what it is.
func told(all All) map[string][]cited.Words {
	out := map[string][]cited.Words{}
	for _, v := range all.Body.Systems.All() {
		out["system "+v.ID] = v.Words
	}
	for _, v := range all.Body.All() {
		out["structure "+v.ID] = v.Words
	}
	for _, v := range all.Body.Differing("") {
		out["difference "+v.Of] = []cited.Words{v.Words}
	}
	for _, v := range all.Tissues.All() {
		out["entry "+v.ID] = v.Words
	}
	for _, v := range all.Processes.All() {
		out["process "+v.ID] = v.Words
	}
	for _, v := range all.Moments.All() {
		out["moment "+v.ID] = v.Words
	}
	for _, v := range all.People.All() {
		out["person "+v.ID] = v.Words
	}
	for _, v := range all.Seeing.Terms.All() {
		out["term "+v.ID] = v.Words
	}
	for _, v := range all.Seeing.All() {
		for _, s := range v.Says {
			out["way "+v.ID] = append(out["way "+v.ID], s.Words)
		}
	}
	return out
}

// FR-005, FR-024, FR-051, FR-060, FR-065, FR-070, FR-080: whatever has a page has something told on it with
// its source. A plate may have what it shows, its maker and its work alone.
func TestWhateverHasAPageIsToldOf(t *testing.T) {
	t.Parallel()
	all := load(t)
	for who, words := range told(all) {
		id := strings.TrimPrefix(who, "structure ")
		if (len(words) == 0) != slices.Contains(wordless, id) {
			t.Errorf("%s: %d passages", who, len(words))
		}
	}
	for g := range processes.Groups {
		if len(all.Processes.Of(g)) == 0 {
			t.Errorf("no process is one of %q", g)
		}
	}
	in := map[int]bool{}
	for _, c := range all.Tissues.Of(things.Cell) {
		in[c.Group] = true
	}
	if len(in) != len(tissues.Groups) {
		t.Errorf("the cells are in %d of %d groups", len(in), len(tissues.Groups))
	}
}

// ofHealth are the words that tell of anybody's health: a sentence with one is shown only where a
// person has read it, which testdata/read.json lists.
var ofHealth = regexp.MustCompile(`(?i)\b(patients?|diagnos\w*|symptoms?|treat(s|ed|ment|ments)|therap\w*|dos(e|es|age)|surg\w*|syndrome|patholog\w*|cancer\w*|carcinoma|tumou?rs?|disorders?|diseases?|fractur\w*|injur\w*|lesions?|clinical\w*|drugs?|medications?|abnormal\w*|normal (range|value|level)s?|palsy|paralys\w*|transplant\w*|infarct\w*|prescri\w*|obes\w*|overweight|hypertension|diabet\w*|asthma|arthritis|osteopor\w*|hepatitis|vaccin\w*|autoimmun\w*|allerg\w*|HIV|AIDS|epilep\w*|dementia|Alzheimer\w*|Parkinson\w*|leuk(a)?emia|an(a)?emia)\b`)

// FR-013, FR-082: no sentence tells of illness, of treatment, of a dose or of a normal range, save
// where a person has read it and found that it tells of history or of how the body is made.
func TestNothingTellsOfAnybodysHealth(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("testdata/read.json")
	var read []string
	if err == nil {
		err = json.Unmarshal(raw, &read)
	}
	if err != nil {
		t.Fatal(err)
	}
	for who, words := range told(load(t)) {
		for _, w := range words {
			for _, s := range w.Sentences {
				if ofHealth.MatchString(s) && !slices.Contains(read, s) {
					t.Errorf("%s says %q", who, s)
				}
			}
		}
	}
	for _, planted := range []string{"The normal range is 60 to 100 beats a minute.", "Patients are treated with a dose of it."} {
		if !ofHealth.MatchString(planted) || slices.Contains(read, planted) {
			t.Errorf("%q goes unseen", planted)
		}
	}
}

// FR-011: 22 moments, 11 plates and 5 micrographs stand behind the reader's choice.
func TestWhatIsKeptApart(t *testing.T) {
	t.Parallel()
	all := load(t)
	moments := all.Moments.Where(func(m *history.Moment) bool { return m.Apart })
	plates := all.Plates.Where(func(p *history.Plate) bool { return p.Apart })
	shots := all.Tissues.Micrographs.Where(func(m *tissues.Micrograph) bool { return m.Apart })
	if len(moments) != 22 || len(plates) != 11 || len(shots) != 5 {
		t.Errorf("%d moments, %d plates and %d micrographs", len(moments), len(plates), len(shots))
	}
	for _, id := range []string{"hela", "astrocyte", "egg", "placenta", "leydig"} {
		if m := all.Tissues.Micrographs.One(id); m == nil || !m.Apart {
			t.Errorf("%s is not kept apart", id)
		}
	}
}

// FR-053, FR-054, FR-055: every micrograph says whose it is or that its source does not; a bar and a
// width are given only where they are known.
func TestTheMicrographs(t *testing.T) {
	t.Parallel()
	silent, sized := 0, 0
	for _, m := range load(t).Tissues.Micrographs.All() {
		if m.Shows == "" || m.Microscope == "" || m.Micrometres < 0 {
			t.Errorf("%+v", m)
		}
		if m.Whose == "a mouse" || m.Whose == "a rat" {
			t.Errorf("%s is of another animal", m.ID)
		}
		if m.Whose == "the source does not say whose" {
			silent++
		}
		if m.Bar != "" || m.Micrometres > 0 {
			sized++
		}
	}
	if silent != 46 || sized == 0 {
		t.Errorf("%d do not say whose, %d have a size", silent, sized)
	}
}

// FR-065, FR-068: the moments stand by date, each sort has one and eight have a contested date.
func TestTheMoments(t *testing.T) {
	t.Parallel()
	all := load(t).Moments
	seen, contested, last := map[string]bool{}, 0, -10000
	for _, m := range all.All() {
		if m.Year < last || m.Label == "" {
			t.Errorf("%s is of %q in %d, after %d", m.ID, m.Date, m.Year, last)
		}
		if last, seen[m.Sort] = m.Year, true; m.Contested {
			contested++
		}
	}
	if len(seen) != len(history.Sorts) || contested != 8 {
		t.Errorf("%d sorts, %d contested", len(seen), contested)
	}
	if n := len(all.In("Europe")); n != 60 {
		t.Errorf("%d are in Europe", n)
	}
}

// FR-033: what sources differ on is not given; the biceps shows no roots of its nerve.
func TestWhereSourcesDiffer(t *testing.T) {
	t.Parallel()
	l := load(t).Body
	n := 0
	for _, s := range l.All() {
		n += len(s.Differs)
	}
	if n == 0 {
		t.Error("nothing is in dispute: FR-033 is about what is")
	}
	b := l.One("biceps-brachii")
	if b == nil || !slices.Contains(b.Differs, "Roots of the nerve") {
		t.Errorf("the biceps differs on %v", b)
	}
}

// FR-072, FR-075, FR-078, FR-079: nine have no portrait and ten were imagined later; an undated plate
// has no date; what is known to be wrong is said; a plate of an animal says so.
func TestThePeopleAndThePlates(t *testing.T) {
	t.Parallel()
	all := load(t)
	none, later := 0, 0
	for _, p := range all.People.All() {
		if p.Portrait == nil {
			none++
		} else if p.Portrait.Later {
			later++
		}
	}
	if none != 9 || later != 10 {
		t.Errorf("%d have no portrait, %d were imagined later", none, later)
	}
	undated, wrong := 0, 0
	for _, p := range all.Plates.All() {
		if p.Shows == "" || p.Maker == "" || p.Work == "" && p.ID != "willis" {
			t.Errorf("%s shows %q by %q in %q", p.ID, p.Shows, p.Maker, p.Work)
		}
		if p.Date == "" {
			undated++
		}
		if len(p.Wrong) > 0 {
			wrong++
		}
	}
	if undated != 3 || wrong != 9 {
		t.Errorf("%d plates have no date, %d are known to be wrong", undated, wrong)
	}
	for id, animal := range map[string]string{"aselli": "dog", "malpighi": "frog"} {
		if p := all.Plates.One(id); p == nil || p.Animal != animal {
			t.Errorf("%s is of %v", id, p)
		}
	}
}
