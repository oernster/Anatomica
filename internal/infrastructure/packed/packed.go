// Package packed holds the data built into the app. The files in data are the lists made from the
// research; cmd/packanatomica holds each to the published sources and makes the photographs
// (REQUIREMENTS.md 6).
package packed

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"io/fs"
	"path"

	"remarkablepro-common/infrastructure/photographs"

	"anatomica/internal/domain/body"
	"anatomica/internal/domain/history"
	"anatomica/internal/domain/laboratory"
	"anatomica/internal/domain/processes"
	"anatomica/internal/domain/seeing"
	"anatomica/internal/domain/tissues"
)

// The files, then the folders of the pictures.
const (
	SystemsFile     = "systems.json"
	RegionsFile     = "regions.json"
	StructuresFile  = "structures.json"
	ViewsFile       = "views.json"
	DifferencesFile = "differences.json"
	QuizFile        = "quiz.json" // made by cmd/packanatomica from the pictures
	EntriesFile     = "entries.json"
	MicrographsFile = "micrographs.json"
	StepsFile       = "steps.json"
	ProcessesFile   = "processes.json"
	MomentsFile     = "moments.json"
	PeopleFile      = "people.json"
	PlatesFile      = "plates.json"
	WaysFile        = "ways.json"
	TermsFile       = "terms.json"
	AttenuationFile = "attenuation.json"
	ExperimentsFile = "experiments.json"
	Views           = "views"
	Photographs     = "photographs"

	under = "data"
)

// Lists are the files of which each holds one list.
var Lists = []string{
	SystemsFile, RegionsFile, StructuresFile, ViewsFile, DifferencesFile, QuizFile, EntriesFile, MicrographsFile, StepsFile, ProcessesFile, MomentsFile, PeopleFile, PlatesFile, WaysFile, TermsFile,
	AttenuationFile, ExperimentsFile,
}

//go:embed data
var files embed.FS

// ErrData is data that is not that of this app.
var ErrData = errors.New("not the data of Anatomica")

// All is everything built in but the pictures.
type All struct {
	Body       *body.List
	Tissues    *tissues.List
	Processes  *processes.List
	Moments    *history.Line
	People     *history.People
	Plates     *history.Plates
	Seeing     *seeing.List
	Laboratory *laboratory.Bench
}

// lists are what the files hold.
type lists struct {
	systems     []body.System
	regions     []body.Region
	structures  []body.Structure
	views       []body.View
	differences []body.Difference
	asks        []body.Ask
	entries     []tissues.Entry
	micrographs []tissues.Micrograph
	steps       []tissues.Step
	processes   []processes.Process
	moments     []history.Moment
	people      []history.Person
	plates      []history.Plate
	ways        []seeing.Way
	terms       []seeing.Term
	attenuation []laboratory.Attenuation
	experiments []laboratory.Explained
}

// Load reads what is built in. A failure is a build defect, since the files are part of the
// binary.
func Load() (All, error) {
	in, err := fs.Sub(files, under)
	if err != nil {
		return All{}, err
	}
	return Read(in)
}

// Read reads the data in a folder. Whatever names another thing has to name one that is there.
func Read(in fs.FS) (All, error) {
	var l lists
	var wrong error
	for i, into := range []any{
		&l.systems, &l.regions, &l.structures, &l.views, &l.differences, &l.asks, &l.entries, &l.micrographs, &l.steps, &l.processes, &l.moments, &l.people, &l.plates, &l.ways, &l.terms,
		&l.attenuation, &l.experiments,
	} {
		wrong = errors.Join(wrong, read(in, Lists[i], into))
	}
	if wrong != nil {
		return All{}, wrong
	}
	if err := l.check(); err != nil {
		return All{}, err
	}
	return All{
		Body: body.New(l.structures, l.systems, l.regions, l.views, l.differences, l.asks), Tissues: tissues.New(l.entries, l.micrographs, l.steps), Processes: processes.New(l.processes),
		Moments: history.NewLine(l.moments), People: history.NewPeople(l.people), Plates: history.NewPlates(l.plates), Seeing: seeing.New(l.ways, l.terms),
		Laboratory: laboratory.NewBench(l.experiments, l.attenuation),
	}, nil
}

func read(in fs.FS, name string, into any) error {
	raw, err := fs.ReadFile(in, name)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrData, err)
	}
	if err := json.Unmarshal(raw, into); err != nil {
		return fmt.Errorf("%w: %s: %v", ErrData, name, err)
	}
	return nil
}

// Before a photograph's key comes what it is of.
const (
	OfAMicrograph = "micrograph-"
	OfAPerson     = "portrait-"
	OfAPlate      = "plate-"
)

// Picture is a photograph by its key, whole for its page or small for a list.
func Picture(key string, small bool) (image.Image, error) {
	in, err := fs.Sub(files, path.Join(under, Photographs))
	if err != nil {
		return nil, err
	}
	return photographs.Read(in, key, small)
}
