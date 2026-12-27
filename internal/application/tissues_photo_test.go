package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"

	. "anatomica/internal/application"
	"anatomica/internal/domain/things"
	"anatomica/internal/domain/tissues"
)

const notWhose = "the source does not say whose"

// FR-005, FR-053, FR-055: beside every photograph stand whose tissue it is, the stain and the
// microscope, never one that was guessed; 46 do not say whose. FR-054: every one has a bar or says
// that its size is not known.
func TestWhatStandsBesideEveryPhotograph(t *testing.T) {
	t.Parallel()
	d := opened()
	d.ShowAll()
	unsaid := 0
	for _, m := range d.Tissues.Micrographs.All() {
		of := MicroPhotoFrom(&m)
		if of.Whose == notWhose {
			unsaid++
		}
		same(t, m.ID+": whose", of.Facts[1].Value, m.Whose)
		same(t, m.ID+": the facts are said", slices.ContainsFunc(of.Facts, func(f atlas.Row) bool { return f.Value == "" }), false)
		if m.Guessed {
			same(t, m.ID+": the microscope", of.Facts[3].Value, "The source does not name the microscope.")
		}
		if m.Stain == "" {
			same(t, m.ID+": the stain", of.Facts[2].Value, NotKnown)
		} else {
			same(t, m.ID+": the colours", strings.Contains(of.Facts[2].Value, "colours"), true)
		}
		switch {
		case m.Micrometres > 0:
			same(t, m.ID+": a bar", of.Share > 0 && of.Share <= 1 && of.Bar != "", true)
		case m.Bar != "":
			same(t, m.ID+": the bar within it", of.Share == 0 && strings.Contains(of.Size, m.Bar), true)
		default:
			same(t, m.ID+": its size", of.Size, NoSize)
		}
	}
	same(t, "how many do not say whose", unsaid, 46)
}

// FR-054: a part of a photograph has the bar of its own width; without a width even a bar within
// the picture holds no longer.
func TestAPartOfAPhotograph(t *testing.T) {
	t.Parallel()
	d := on(cell("red-blood-cell"))
	whole := *d.TheEntry().Photo
	half := whole.Cut(0.5)
	same(t, "the bar takes twice as much", half.Share, whole.Share*2)
	same(t, "the whole", whole.Size, "The whole picture is 217 µm wide.")
	same(t, "the part", half.Size, "This part is 108 µm wide.")
	bare := MicroPhotoFrom(d.Tissues.Micrographs.One("myelin"))
	same(t, "with no width", bare.Cut(0.5).Size, NoSize)
}

// FR-054: lengths are read and written in the unit that fits them; a picture with a width and no
// bar has the longest round one that takes no more than a quarter of it.
func TestLengths(t *testing.T) {
	t.Parallel()
	for words, want := range map[string]float64{"50 µm": 50, "500 nm": 0.5, "1 mm": 1000, "": 0, "none": 0} {
		same(t, words, MicrometresOf(words), want)
	}
	for long, want := range map[float64]string{216.7: "217 µm", 0.25: "250 nm", 1234: "1.23 mm", 5: "5 µm"} {
		same(t, "a length", LengthWords(long), want)
	}
	for long, want := range map[float64]string{54: "50 µm", 49: "20 µm", 19: "10 µm"} {
		m := tissues.Micrograph{Micrometres: long * 4}
		same(t, "its bar", MicroPhotoFrom(&m).Bar, want)
	}
}

// FR-056: every tissue and every cell has a photograph or the words "no photograph"; the list says
// "words only" of the same ones.
func TestWithoutAPhotograph(t *testing.T) {
	t.Parallel()
	d := opened()
	d.ShowAll()
	for i := range Sizes {
		d.SeeSize(i)
		for n, row := range rowsOf(d.TheEntries().Groups) {
			d.SeeSize(i)
			d.SeeEntry(n)
			of := d.TheEntry()
			if of.Photo == nil {
				same(t, row.Name, of.Without[0].Value, NoPhotograph)
				same(t, row.Name+" in the list", row.Under, "words only")
				same(t, row.Name+": the word for the page", d.Head().Kind, "Sources")
			} else {
				same(t, row.Name+" in the list", row.Under, of.Photo.Whose)
				same(t, row.Name+": the word for the page", d.Head().Kind, "Microscope")
			}
		}
	}
}

// FR-011: a photograph that is kept apart is in no list and on no page until it is asked for; the
// words that stand there say so.
func TestAMicrographKeptApart(t *testing.T) {
	t.Parallel()
	d := on(cell("astrocyte"))
	of := d.TheEntry()
	same(t, "there is none", of.Photo == nil, true)
	same(t, "what stands there", of.Without[0].Value, "photograph kept apart")
	same(t, "no maker is named", d.Head().Credit, "Words: Wikipedia, CC BY-SA 4.0.")
	same(t, "the word for the page", d.Head().Kind, "Sources")
	d.First()
	list := d.TheEntries()
	row := rowsOf(list.Groups)[list.At]
	same(t, "in the list", row.Name+": "+row.Under, "Astrocyte: photograph kept apart")
	same(t, "with no picture", row.Photo == nil, true)
	d.See(cell("astrocyte"))
	d.ShowOne()
	same(t, "asked for", d.TheEntry().Photo.ID, "astrocyte")
}

// FR-003: a list of small photographs says where each maker is named; the page of each names them.
func TestWhoMadeThePhotographs(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeTissues()
	same(t, "a list", d.Head().Credit, "Each photograph is credited on its own page. Words: Wikipedia, CC BY-SA 4.0.")
	d.ShowAll()
	for _, e := range d.Tissues.All() {
		m := d.Tissues.Micrographs.One(e.Micrograph)
		if m == nil {
			continue
		}
		d.See(things.Ref{Kind: e.Kind, ID: e.ID})
		same(t, e.ID+" names its maker", strings.Contains(d.Head().Credit, m.Picture.Maker), true)
	}
}

// FR-057: no page of tissues, cells and molecules has the photograph of HeLa cells.
func TestHeLaIsNotHere(t *testing.T) {
	t.Parallel()
	d := opened()
	d.ShowAll()
	for _, e := range d.Tissues.All() {
		same(t, e.ID, e.Micrograph == "hela", false)
	}
	for _, s := range d.EverySense() {
		same(t, s.Name, s.Photo != nil && s.Photo.ID == "hela", false)
	}
}
