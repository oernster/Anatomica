package sources

import (
	"cmp"
	"fmt"
	"image"
	"slices"
	"strings"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/infrastructure/freepicture"
	"remarkablepro-common/infrastructure/sources"

	"anatomica/internal/infrastructure/packed"
)

// Shot is a photograph to be made with the name of what is on it.
type Shot struct {
	sources.Shot
	Name string
}

// plateRoom is the room of an old plate, whose lines are looked at closely (FR-077).
var plateRoom = image.Pt(1600, 1600)

// Shots are the photographs: those through a microscope, the portraits, then the plates.
func Shots(all packed.All) (out []Shot) {
	add := func(key, name string, p cited.Picture, room image.Point) {
		out = append(out, Shot{sources.Shot{Key: key, Picture: p, Room: room}, name})
	}
	for _, m := range all.Tissues.Micrographs.All() {
		add(packed.OfAMicrograph+m.ID, m.Shows, m.Picture, sources.WholeRoom)
	}
	for _, p := range all.People.All() {
		if p.Portrait != nil {
			add(packed.OfAPerson+p.ID, p.Name, p.Portrait.Picture, sources.WholeRoom)
		}
	}
	for _, p := range all.Plates.All() {
		add(packed.OfAPlate+p.ID, p.Shows, p.Picture, plateRoom)
	}
	return out
}

const (
	photographsHead = `# Sources of what is built in

` + "`cmd/packanatomica`" + ` writes this file from the lists built into Anatomica, so the two always
agree. [NOTICE.md](NOTICE.md) says what each licence covers and names the makers of the body models.

## Photographs, portraits and plates

Each is made smaller and is otherwise unchanged. Each is linked to the page that publishes it and to
its licence. A picture in the public domain has no licence to link: its page says why it is free.
Those behind the reader's choice in the app are named here by what they show, as the others are.

| What | Picture | Maker | Licence |
|---|---|---|---|
`
	articlesHead = `
## Articles

The words are whole sentences of these articles of the English Wikipedia, under
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/), each from the revision linked. The
figures and names in the boxes of the structures are from the revisions linked as well.

`
	pagesHead = `
## Other pages, papers and tables

| Source | Licence or terms |
|---|---|
`
)

// link is a name in a table with the address it leads to; the name alone without one.
func link(name, address string) string {
	if name = freepicture.Cell(name); address != "" {
		name = "[" + name + "](" + address + ")"
	}
	return name
}

// named are the sources of everything built in but the pictures, each once and by name.
func named(all packed.All) (out []cited.Source) {
	for _, w := range Words(all) {
		out = append(out, w.From)
	}
	for _, s := range all.Body.All() {
		if s.FactsFrom != nil {
			out = append(out, *s.FactsFrom)
		}
	}
	for _, e := range all.Laboratory.All() {
		out = append(out, e.Sources...)
	}
	for _, b := range all.Laboratory.Beams {
		out = append(out, b.From)
	}
	slices.SortFunc(out, func(a, b cited.Source) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.Address, b.Address))
	})
	return slices.CompactFunc(out, func(a, b cited.Source) bool { return a.Name == b.Name && a.Address == b.Address })
}

// Credits are the sources of everything built in with whoever made the pictures, as SOURCES.md
// says it (FR-003, FR-004).
func Credits(all packed.All) string {
	var shots, articles, pages strings.Builder
	for _, s := range Shots(all) {
		fmt.Fprintf(&shots, "| %s | %s | %s | %s |\n", freepicture.Cell(s.Name), link(s.File, s.Address), freepicture.Cell(s.Maker), link(s.Licence, s.LicenceAddress))
	}
	for _, s := range named(all) {
		if title, ok := strings.CutPrefix(s.Name, cited.FromWiki); ok {
			fmt.Fprintf(&articles, "- %s\n", link(title, s.Address))
			continue
		}
		at, _ := freepicture.Licence(s.Licence)
		fmt.Fprintf(&pages, "| %s | %s |\n", link(s.Name, s.Address), link(s.Licence, at))
	}
	return photographsHead + shots.String() + articlesHead + articles.String() + pagesHead + pages.String()
}
