package main

import (
	"os"
	"strings"
	"testing"

	"remarkablepro-common/infrastructure/pinned"
	shared "remarkablepro-common/infrastructure/sources"
	"remarkablepro-common/testkit/sourcekit"

	"anatomica/internal/infrastructure/packed"
)

const (
	aPage    = "https://example.com/ultrasound"
	aPicture = "https://example.com/arm.jpg"
)

// bench is a packer of a plate and a way of seeing, written as the files of the data are. Each
// plant is a pair of words, the first replaced by the second.
func bench(t *testing.T, plant ...string) packer {
	t.Helper()
	shot := sourcekit.Photograph(t)
	has := sourcekit.Site{Article: shared.Page{Title: "Arm", Plain: "Thearmbends."}, At: map[string]string{aPage: "<p>Sound comes back.</p>", aPicture: shot}}
	set := strings.NewReplacer(append(plant, "SHOT", pinned.Sum([]byte(shot)))...)
	lists := map[string]string{
		packed.PlatesFile: `[{"ID": "arm", "Shows": "An arm",
"Words": [{"Sentences": ["The arm bends."], "From": {"Name": "Wikipedia: Arm", "Address": "https://en.wikipedia.org/w/index.php?oldid=7", "Licence": "CC BY-SA 4.0", "Revision": 7}}],
"Picture": {"File": "Arm.jpg", "Maker": "Somebody", "Licence": "Public domain", "Copy": "` + aPicture + `", "Sum": "SHOT"}}]`,
		packed.WaysFile: `[{"ID": "echo", "Says": [{"Tells": "what it is", "Words": {"Sentences": ["Sound comes back."], "From": {"Name": "A page", "Address": "` + aPage + `", "Licence": "CC0"}}}]}]`,
	}
	files := map[string]string{}
	for _, name := range packed.Lists {
		body := lists[name]
		if body == "" {
			body = "[]"
		}
		files[name] = set.Replace(body)
	}
	all, err := packed.Read(os.DirFS(sourcekit.Files(t, files)))
	if err != nil {
		t.Fatal(err)
	}
	return packer{Holding: sourcekit.Holding(t, has), all: all}
}

// FR-004, FR-014: a good list passes each part, makes its photographs alone and writes its
// credits.
func TestAGoodListPasses(t *testing.T) {
	t.Parallel()
	p := bench(t)
	sourcekit.Good{In: packed.Photographs, Key: "plate-arm", Credit: "| An arm | "}.Passes(t, p.Holding, p.parts())
}

// Whatever its source does not have stops the part that checks it, with the name of what it is of.
func TestEachPartFindsItsFault(t *testing.T) {
	t.Parallel()
	sourcekit.Found(t, func(plant ...string) []shared.Part { return bench(t, plant...).parts() }, map[string]sourcekit.Fault{
		"a sentence":          {Part: "articles", Of: "arm", Plant: []string{"The arm bends.", "The arm sings."}},
		"a revision":          {Part: "articles", Of: "arm", Plant: []string{`"Revision": 7`, `"Revision": 8`}},
		"a page's sentence":   {Part: "pages", Of: "echo", Plant: []string{"Sound comes back.", "Light comes back."}},
		"a page":              {Part: "pages", Of: "nothing is at", Plant: []string{aPage, aPage + "2"}},
		"a picture's sum":     {Part: "photographs", Of: "arm", Plant: []string{"SHOT", pinned.Sum([]byte("another"))}},
		"a picture's licence": {Part: "photographs", Of: "arm", Plant: []string{"Public domain", "CC BY-NC 4.0"}},
	})
}
