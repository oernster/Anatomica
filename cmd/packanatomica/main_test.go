package main

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"remarkablepro-common/infrastructure/pinned"
	shared "remarkablepro-common/infrastructure/sources"

	"anatomica/internal/infrastructure/packed"
)

const (
	aPage    = "https://example.com/ultrasound"
	aPicture = "https://example.com/arm.jpg"
)

// site holds an article at revision 7 with what is at each address.
type site map[string]string

// Page answers shared.Pages.
func (site) Page(_ context.Context, revision int64) (shared.Page, error) {
	if revision != 7 {
		return shared.Page{}, errors.New("no such revision")
	}
	return shared.Page{Title: "Arm", Plain: "Thearmbends."}, nil
}

// Bytes answers shared.Bytes.
func (s site) Bytes(_ context.Context, link string) ([]byte, error) {
	if body, ok := s[link]; ok {
		return []byte(body), nil
	}
	return nil, errors.New("nothing is at " + link)
}

// bench is a packer of a plate and a way of seeing, written as the files of the data are. Each
// plant is a pair of words, the first replaced by the second.
func bench(t *testing.T, plant ...string) packer {
	t.Helper()
	var shot bytes.Buffer
	if err := jpeg.Encode(&shot, image.NewRGBA(image.Rect(0, 0, 30, 20)), nil); err != nil {
		t.Fatal(err)
	}
	has := site{aPage: "<p>Sound comes back.</p>", aPicture: shot.String()}
	set := strings.NewReplacer(append(plant, "SHOT", pinned.Sum(shot.Bytes()))...)
	lists := map[string]string{
		packed.PlatesFile: `[{"ID": "arm", "Shows": "An arm",
"Words": [{"Sentences": ["The arm bends."], "From": {"Name": "Wikipedia: Arm", "Address": "https://en.wikipedia.org/w/index.php?oldid=7", "Licence": "CC BY-SA 4.0", "Revision": 7}}],
"Picture": {"File": "Arm.jpg", "Maker": "Somebody", "Licence": "Public domain", "Copy": "` + aPicture + `", "Sum": "SHOT"}}]`,
		packed.WaysFile: `[{"ID": "echo", "Says": [{"Tells": "what it is", "Words": {"Sentences": ["Sound comes back."], "From": {"Name": "A page", "Address": "` + aPage + `", "Licence": "CC0"}}}]}]`,
	}
	in := t.TempDir()
	for _, name := range packed.Lists {
		body := lists[name]
		if body == "" {
			body = "[]"
		}
		if err := os.WriteFile(filepath.Join(in, name), []byte(set.Replace(body)), readable); err != nil {
			t.Fatal(err)
		}
	}
	all, err := packed.Read(os.DirFS(in))
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	return packer{all: all, wiki: has, from: has, folder: out, credits: filepath.Join(out, "SOURCES.md")}
}

// FR-004, FR-014: a good list passes each part, makes its photographs alone and writes its
// credits.
func TestAGoodListPasses(t *testing.T) {
	t.Parallel()
	p := bench(t)
	stale := filepath.Join(p.folder, packed.Photographs, "gone.jpg")
	if err := errors.Join(os.MkdirAll(filepath.Dir(stale), 0o755), os.WriteFile(stale, nil, readable)); err != nil {
		t.Fatal(err)
	}
	if err := p.run(context.Background(), ""); err != nil {
		t.Error(err)
	}
	there, err := os.ReadDir(filepath.Dir(stale))
	if err != nil || len(there) != 2 || there[0].Name() != "plate-arm-small.jpg" || there[1].Name() != "plate-arm.jpg" {
		t.Errorf("the photographs are %v, %v", there, err)
	}
	if text, err := os.ReadFile(p.credits); err != nil || !strings.Contains(string(text), "| An arm | ") {
		t.Errorf("the credits are not written: %v", err)
	}
}

// Whatever its source does not have stops the part that checks it, with the name of what it is of.
func TestEachPartFindsItsFault(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		part, of string
		plant    []string
	}{
		"a sentence":          {"articles", "arm", []string{"The arm bends.", "The arm sings."}},
		"a revision":          {"articles", "arm", []string{`"Revision": 7`, `"Revision": 8`}},
		"a page's sentence":   {"pages", "echo", []string{"Sound comes back.", "Light comes back."}},
		"a page":              {"pages", "nothing is at", []string{aPage, aPage + "2"}},
		"a picture's sum":     {"photographs", "arm", []string{"SHOT", pinned.Sum([]byte("another"))}},
		"a picture's licence": {"photographs", "arm", []string{"Public domain", "CC BY-NC 4.0"}},
	} {
		if err := bench(t, c.plant...).run(context.Background(), c.part); err == nil || !strings.Contains(err.Error(), c.of) || !strings.HasPrefix(err.Error(), c.part) {
			t.Errorf("%s is answered with %v", name, err)
		}
	}
	if err := bench(t).run(context.Background(), "none"); err == nil || !strings.Contains(err.Error(), "photographs") {
		t.Errorf("a part that is none is answered with %v", err)
	}
}
