package application

import (
	"math"
	"strconv"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"

	"anatomica/internal/domain/tissues"
)

// MicroPhoto is a photograph through the microscope with all that has to stand beside it (FR-053). Bar
// is what a scale bar stands for and Share how much of the width of the picture it takes, 0 where
// no width is known; Size says how large the picture is.
type MicroPhoto struct {
	ID          string
	Facts       []atlas.Row
	Shows       string
	Whose       string
	Bar         string
	Share       float64
	Size        string
	micrometres float64
	picture     *cited.Picture
}

// What stands beside a photograph in the app's own words.
const (
	stainColours = "; the colours are those of the stain"
	stainWord    = "colours"
	noMicroscope = "The source does not name the microscope."
	// photosApart is said of a photograph that is kept apart where its place is no page of its own.
	photosApart = "photograph kept apart"
	// wordsAre credits the words of every entry and every process, all of which are Wikipedia's.
	wordsAre = "Words: " + credits.Wikipedia + "."
)

// microPhoto is a photograph by its ID; nil for none and for one that is kept apart (FR-011).
func (d *Desk) microPhoto(id string) *MicroPhoto {
	m := d.Tissues.Micrographs.One(id)
	if m == nil || !d.ShowsMicrograph(m) {
		return nil
	}
	return microPhotoFrom(m)
}

func microPhotoFrom(m *tissues.Micrograph) *MicroPhoto {
	f := &MicroPhoto{ID: m.ID, Shows: m.Shows, Whose: m.Whose, Bar: m.Bar, micrometres: m.Micrometres, picture: &m.Picture}
	stain := or(m.Stain, NotKnown)
	made := or(m.Microscope, NotKnown)
	if m.Stain != "" && !strings.Contains(m.Stain, stainWord) {
		stain += stainColours
	}
	if m.Guessed {
		made = noMicroscope
	}
	f.Facts = []atlas.Row{{Label: "Shows", Value: m.Shows}, {Label: "Whose", Value: m.Whose}, {Label: "Stain", Value: stain}, {Label: "Made with", Value: made}}
	switch {
	case m.Micrometres > 0:
		if f.Bar == "" {
			f.Bar = lengthWords(niceBelow(m.Micrometres / aQuarter))
		}
		f.Share = micrometresOf(f.Bar) / m.Micrometres
		f.Size = "The whole picture is " + lengthWords(m.Micrometres) + " wide."
	case m.Bar != "":
		f.Size = "The bar in the picture is " + m.Bar + " long."
	default:
		f.Size = NoSize
	}
	return f
}

// Cut is the photograph as a part of its width shows it: the bar is worked out again and a bar
// that is in the picture itself holds no longer (FR-054, FR-055).
func (f MicroPhoto) Cut(part float64) MicroPhoto {
	if f.Share == 0 {
		f.Size = NoSize
		return f
	}
	f.Share /= part
	f.Size = "This part is " + lengthWords(f.micrometres*part) + " wide."
	return f
}

// barUnits are the lengths a bar is given in, in micrometres.
var barUnits = map[string]float64{"nm": 0.001, "µm": 1, "mm": 1000}

// The digits a width is written with; how much of a picture the bar takes at most that its page
// gives a width and no bar.
const (
	widthDigits = 3
	aQuarter    = 4
)

// micrometresOf reads a length such as "50 µm"; 0 for one it cannot read.
func micrometresOf(words string) float64 {
	number, unit, _ := strings.Cut(words, " ")
	n, err := strconv.ParseFloat(number, 64)
	if err != nil {
		return 0
	}
	return n * barUnits[unit]
}

// lengthWords writes a length in the unit that leaves the fewest noughts.
func lengthWords(micrometres float64) string {
	scale := math.Pow10(widthDigits - 1 - int(math.Floor(math.Log10(micrometres))))
	micrometres = math.Round(micrometres*scale) / scale
	unit := "µm"
	switch {
	case micrometres >= barUnits["mm"]:
		unit = "mm"
	case micrometres < 1:
		unit = "nm"
	}
	return strconv.FormatFloat(micrometres/barUnits[unit], 'g', widthDigits, 64) + " " + unit
}

// niceBelow is the longest of 1, 2 and 5 with noughts that is no longer than a length.
func niceBelow(long float64) float64 {
	ten := math.Pow10(int(math.Floor(math.Log10(long))))
	for _, n := range []float64{5, 2} {
		if n*ten <= long {
			return n * ten
		}
	}
	return ten
}

// microPhotosBy credits some photographs in a line by their makers, each once, those of one
// licence together (FR-003); empty for none. Those that are nil are not shown.
func microPhotosBy(of []*MicroPhoto) string {
	var by []cited.Words
	for _, f := range of {
		if f != nil {
			by = append(by, cited.Words{From: cited.Source{Name: f.picture.Maker, Licence: f.picture.Licence}})
		}
	}
	if len(by) == 0 {
		return ""
	}
	return "Photographs: " + credits.Line(by) + ". "
}
