package application

import (
	"strings"

	"remarkablepro-common/application/logging"
	"remarkablepro-common/application/story"

	"anatomica/internal/domain/things"
	"anatomica/internal/domain/tissues"
)

// Choice is what the reader has chosen for good. ShowsAll says that everything kept apart may be
// shown (FR-012); Told that what the app is not for has been read (FR-013).
type Choice struct{ ShowsAll, Told bool }

// Choices keeps it. Read is the zero one where none is kept.
type Choices interface {
	Read() (Choice, error)
	Write(Choice) error
}

// apart is what stands apart until the reader asks for it. Every copy of a desk has the same one.
type apart struct {
	Choice
	store Choices
	log   logging.Logger
	shown map[string]bool // the keys of those asked for one at a time, until the app is closed
}

// chosen reads the choice. One that cannot be read is logged; everything stays apart then.
func chosen(store Choices, log logging.Logger) *apart {
	a := &apart{store: store, log: log, shown: map[string]bool{}}
	var err error
	if a.Choice, err = store.Read(); err != nil {
		log.Printf("the choice of what is kept apart: %v", err)
	}
	return a
}

// choose keeps a choice. One that cannot be saved holds until the app is closed.
func (a *apart) choose(c Choice) {
	a.Choice = c
	if err := a.store.Write(c); err != nil {
		a.log.Printf("keeping the choice of what is kept apart: %v", err)
	}
}

// MicrographKey is the key of a photograph through the microscope among what is kept apart, for
// which there is no kind of thing.
func MicrographKey(id string) string { return "micrograph/" + id }

func keyOf(of things.Ref) string { return string(of.Kind) + "/" + of.ID }

// Shows reports whether a thing may be drawn: every list, tile and page asks it before it draws a
// moment, a plate or a photograph (by MicrographKey) marked as kept apart (FR-011).
func (d *Desk) Shows(marked bool, key string) bool {
	return !marked || d.apart.ShowsAll || d.apart.shown[key]
}

// ShowsMicrograph is Shows for a photograph through the microscope.
func (d *Desk) ShowsMicrograph(m *tissues.Micrograph) bool {
	return d.Shows(m.Apart, MicrographKey(m.ID))
}

// What a page says of what it keeps apart.
const (
	ApartTitle  = "Kept apart"
	ApartBefore = "Before you look"
	ApartWhy    = "Some pictures and moments tell of the dead, of the bodies of people who gave no leave or of birth. They stay apart until you choose."
	ApartThen   = "You are then asked whether to show this one or all such things. About these figures can put them apart again."
	ApartAsks   = "Which are to be shown?"
	ApartOne    = "Only this one"
	ApartOnes   = "All such things"
	ApartShow   = "Show it"
	ApartAgain  = "Keep them apart again"
	ApartRead   = "Read about the figures"
)

// HiddenPage is what stands in the place of something kept apart: its name, what it is from and
// what sort of thing it is. Whole says that the page is about it alone; else it is a picture on a
// page that shows the rest.
type HiddenPage struct {
	Name, Of, Sort string
	Whole          bool
	keys           []string
}

// Hidden is what the page showing keeps apart; false where it keeps nothing or the reader has
// asked for it.
func (d *Desk) Hidden() (HiddenPage, bool) {
	at, _ := d.page.Shown()
	var of HiddenPage
	switch at.Kind {
	case things.Moment:
		if m := d.Moments.One(at.ID); m.Apart {
			of = HiddenPage{Name: m.Label, Sort: m.Date + ", " + m.Sort, Whole: true, keys: []string{keyOf(at)}}
		}
	case things.Plate:
		if p := d.Plates.One(at.ID); p.Apart {
			of = HiddenPage{Name: p.Maker, Of: p.Work, Sort: or(p.Date, "date "+NotKnown) + ", plate", Whole: true, keys: []string{keyOf(at)}}
		}
	case things.Structure:
		of = d.hiddenOf(d.NameOf(at), d.Tissues.Showing(at.ID))
	case things.Tissue, things.Cell, things.Part, things.Molecule:
		if m := d.Tissues.Micrographs.One(d.Tissues.One(at.ID).Micrograph); m != nil {
			of = d.hiddenOf(d.NameOf(at), []*tissues.Micrograph{m})
		}
	}
	for _, k := range of.keys {
		if !d.Shows(true, k) {
			return of, true
		}
	}
	return HiddenPage{}, false
}

// hiddenOf is what a page keeps apart of some photographs through the microscope.
func (d *Desk) hiddenOf(name string, all []*tissues.Micrograph) HiddenPage {
	of := HiddenPage{Name: name, Sort: "photograph through the microscope"}
	var shows []string
	for _, m := range all {
		if m.Apart {
			of.keys, shows = append(of.keys, MicrographKey(m.ID)), append(shows, m.Shows)
		}
	}
	of.Of = strings.Join(shows, " ")
	return of
}

// ShowOne shows what the page showing keeps apart until the app is closed; ShowAll shows
// everything kept apart from now on.
func (d *Desk) ShowOne() {
	of, _ := d.Hidden()
	for _, k := range of.keys {
		d.apart.shown[k] = true
	}
}

func (d *Desk) ShowAll() { d.apart.choose(Choice{ShowsAll: true, Told: d.apart.Told}) }

// KeepApart takes the choice back (FR-012); ShowsSome reports whether there is one to take back.
func (d *Desk) KeepApart() {
	clear(d.apart.shown)
	d.apart.choose(Choice{Told: d.apart.Told})
}

func (d *Desk) ShowsSome() bool { return d.apart.ShowsAll || len(d.apart.shown) > 0 }

// Unread reports whether what the app is not for is still to be read, as on the first start
// (FR-013); Understood says that it was.
func (d *Desk) Unread() bool { return !d.apart.Told }

func (d *Desk) Understood() { d.apart.choose(Choice{ShowsAll: d.apart.ShowsAll, Told: true}) }

// Figures is the shared page About these figures. On the front page what the app is not for
// stands before every subject's sources.
func (d *Desk) Figures() story.View {
	v := d.Desk.Figures()
	if d.page.Subject == Front {
		before := []story.Block{{Text: NoticeTitle, Heading: true}}
		for _, words := range Notice {
			before = append(before, story.Block{Text: words})
		}
		v.Body = append(before, v.Body...)
	}
	return v
}
