package paint

import (
	"slices"

	"remarkablepro-common/ui/atlas"

	"anatomica/internal/application"
)

// Where the acts of each subject's own pages start; they are beside those pages.
const (
	BodyActs = atlas.Own + atlas.Each*iota
	SystemsActs
	StructureActs // one structure's page and some side by side
	TissuesActs
	ProcessesActs
	TimelineActs
	PeopleActs
	PlatesActs
	LaboratoryActs
	SeeingActs // the ways of seeing and their words
	FrontActs  // those below, which more than one subject has
)

// The acts of the front page, of the ways that lead to a page of no one thing and of what is kept
// apart.
const (
	SeeDay     = FrontActs + iota // the page of the structure of the day
	Understood                    // that what the app is not for has been read
	SeeOrigin                     // where the bodies come from, one tap from every picture of a model (FR-032)
	SeeRegions
	SeeTissues
	SeeWays
	ShowIt // asks whether one thing kept apart or all of them may be shown
	ShowOne
	ShowAll
)

// firsts are the foot's second control: from an inner page of a subject the way back to the one it
// opens on, from that one the way on to another.
var firsts = atlas.Firsts{Control: map[int]atlas.Control{}, Onward: map[int]atlas.Control{}}

// placeOf is the place of a subject among the tiles.
func placeOf(s application.Subject) int { return slices.Index(application.Subjects, s) }

func init() {
	to := func(on application.Subject) atlas.Control {
		return atlas.Control{Label: on.String(), Act: atlas.Open, At: placeOf(on)}
	}
	called := func(first string) atlas.Control { return atlas.Control{Label: first, Nav: atlas.NavFirst} }
	for _, of := range []struct {
		from  application.Subject
		first atlas.Control // the way back to the page it opens on
		on    atlas.Control
	}{
		{application.Body, called("The body"), to(application.Systems)}, {application.Systems, called("Systems"), atlas.Control{Label: "Regions", Act: SeeRegions}},
		{application.Tissues, called("Scale"), atlas.Control{Label: "Tissues", Act: SeeTissues}}, {application.Processes, atlas.ToList, to(application.Systems)},
		{application.Timeline, atlas.ToList, to(application.People)}, {application.People, atlas.ToList, to(application.Timeline)},
		{application.Plates, atlas.ToList, to(application.Timeline)}, {application.Laboratory, called("Laboratory"), atlas.Control{Label: "Ways of seeing", Act: SeeWays}},
	} {
		firsts.Control[int(of.from)] = of.first
		firsts.Onward[int(of.from)] = of.on
	}
}
