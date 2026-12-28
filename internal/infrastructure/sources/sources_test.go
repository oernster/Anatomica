package sources

import (
	"strconv"
	"strings"
	"testing"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/infrastructure/sources"

	"anatomica/internal/domain/body"
	"anatomica/internal/domain/history"
	"anatomica/internal/domain/laboratory"
	"anatomica/internal/domain/processes"
	"anatomica/internal/domain/seeing"
	"anatomica/internal/domain/tissues"
	"anatomica/internal/infrastructure/packed"
)

const wikiAt = "https://en.wikipedia.org/w/index.php?oldid=7"

var (
	wiki  = cited.Source{Name: cited.FromWiki + "Heart", Address: wikiAt, Licence: "CC BY-SA 4.0", Revision: 7}
	page  = cited.Source{Name: "NIBIB: ultrasound", Address: "https://www.nibib.nih.gov/", Licence: "Public domain"}
	table = cited.Source{Name: "NSRDS-NBS 29", Address: "https://nvlpubs.nist.gov/", Licence: "Public domain"}
	shot  = cited.Picture{File: "A|b.jpg", Address: "https://commons.wikimedia.org/wiki/File:A", Maker: "Somebody", Licence: "CC0", LicenceAddress: "https://creativecommons.org/publicdomain/zero/1.0/"}
)

// built is a small app with one of each. Every place a sentence may stand has one, by its
// number; every tells how many.
func built() (all packed.All, every int) {
	next := func() cited.Words {
		every++
		return cited.Words{Sentences: []string{strconv.Itoa(every) + "."}, From: wiki}
	}
	some := func() []cited.Words { return []cited.Words{next()} }
	joins, said := next(), next()
	said.From = page
	box := wiki
	box.Name, box.Address = cited.FromWiki+"Femur", wikiAt+"1"
	free := shot
	free.Licence, free.LicenceAddress = "Public domain", ""
	return packed.All{
		Body: body.New([]body.Structure{{ID: "heart", Words: some(), FactsFrom: &box}, {ID: "bare"}}, []body.System{{ID: "circulation", Words: some(), Divisions: []body.Division{{Name: "a", Words: some()}}}}, nil, nil, []body.Difference{{Of: "heart", Words: next()}}, nil),
		Tissues: tissues.New([]tissues.Entry{{ID: "blood", Words: some()}}, []tissues.Micrograph{{ID: "smear", Shows: "Blood", Picture: shot}},
			[]tissues.Step{{ID: "body", Joins: &joins}, {ID: "last"}}),
		Processes:  processes.New([]processes.Process{{ID: "beat", Words: some()}}),
		Moments:    history.NewLine([]history.Moment{{ID: "first", Words: some()}}),
		People:     history.NewPeople([]history.Person{{ID: "harvey", Name: "Harvey", Words: some(), Portrait: &history.Portrait{Picture: free}}, {ID: "nobody", Name: "Nobody"}}),
		Plates:     history.NewPlates([]history.Plate{{ID: "arm", Shows: "An arm", Words: some(), Wrong: []history.Wrong{{Words: next()}}, Picture: shot}}),
		Seeing:     seeing.New([]seeing.Way{{ID: "echo", Says: []seeing.Says{{Words: said}}}}, []seeing.Term{{ID: "dorsal", Words: some()}}),
		Laboratory: laboratory.NewBench([]laboratory.Explained{{ID: "tube", Sources: []cited.Source{table}}}, []laboratory.Attenuation{{From: table}}),
	}, every
}

// FR-014: every sentence built in is one that is checked, wherever it stands.
func TestEverythingBuiltInIsChecked(t *testing.T) {
	t.Parallel()
	all, every := built()
	articles, pages := Passages(all)
	if n := sources.Sentences(articles); n != every-1 || len(pages) != 1 {
		t.Errorf("%d sentences of articles and %d of pages, of %d", n, len(pages), every)
	}
	for who, p := range articles {
		if p.Article != "Heart" || p.Revision != 7 {
			t.Errorf("%s is held to %v", who, p)
		}
	}
}

// FR-003, FR-004: every photograph is made; the credits name each with its maker and licence, then
// every article, page and table once.
func TestTheCreditsNameEverySource(t *testing.T) {
	t.Parallel()
	all, _ := built()
	var keys []string
	for _, s := range Shots(all) {
		keys = append(keys, s.Key)
	}
	if got := strings.Join(keys, " "); got != "micrograph-smear portrait-harvey plate-arm" {
		t.Errorf("the photographs are %s", got)
	}
	text := Credits(all)
	for _, want := range []string{
		`| Blood | [A\|b.jpg](https://commons.wikimedia.org/wiki/File:A) | Somebody | [CC0](https://creativecommons.org/publicdomain/zero/1.0/) |`,
		"| Harvey |", "| Somebody | Public domain |", "- [Heart](" + wikiAt + ")\n", "- [Femur](" + wikiAt + "1)\n", "| [NIBIB: ultrasound](https://www.nibib.nih.gov/) | Public domain |",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the credits lack %q", want)
		}
	}
	if strings.Contains(text, "| Nobody") || strings.Count(text, "NSRDS-NBS 29") != 1 {
		t.Error("a source is named twice or somebody with no portrait is listed")
	}
}
