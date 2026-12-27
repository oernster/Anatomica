package main

import (
	"strings"
	"testing"

	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/screens"

	"anatomica"
	"anatomica/internal/ui/paint"
	"anatomica/internal/ui/shot"
	"anatomica/testkit"
)

// Every screen in both layouts over what is built in, each inspected against
// its drawing before it was kept (FR-001 to FR-003, FR-034, NFR-COLOUR-004).
func TestTheScreensMatchTheirGoldens(t *testing.T) {
	about, err := screens.NewAbout(anatomica.Manifest, anatomica.Logo)
	if err != nil {
		t.Fatal(err)
	}
	log := &commonkit.Log{}
	shots, err := shot.Draw(testkit.Sources(), shot.Sample(), about, atlas.Pictures{Read: testkit.Picture, Log: log}, paint.Models{Read: testkit.Model, Log: log}, log)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range shots {
		t.Run(s.Name, func(t *testing.T) {
			t.Parallel()
			commonkit.Golden(t, strings.TrimSuffix(s.Name, ".png"), s.Image)
		})
	}
}
