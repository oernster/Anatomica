package packed

import (
	"errors"
	"fmt"
	"slices"

	"anatomica/internal/domain/body"
	"anatomica/internal/domain/history"
	"anatomica/internal/domain/laboratory"
	"anatomica/internal/domain/processes"
	"anatomica/internal/domain/seeing"
	"anatomica/internal/domain/things"
	"anatomica/internal/domain/tissues"
)

// names are those there are of one sort of thing.
type names map[string]bool

// of are the names of some things; an empty one stands for none, so that is always there.
func of[T any](all []T, name func(T) string) names {
	out := names{"": true}
	for _, v := range all {
		out[name(v)] = true
	}
	return out
}

// same is a name that is itself.
func same(s string) string { return s }

// faults are what is wrong with the lists.
type faults []error

// need is a fault for each name that who gives and there is none of.
func (f *faults) need(who string, there names, some ...string) {
	for _, n := range some {
		f.unless(there[n], who, n)
	}
}

// unless is a fault but where what who says holds.
func (f *faults) unless(holds bool, who, says string) {
	if !holds {
		*f = append(*f, fmt.Errorf("%w: %s names %q", ErrData, who, says))
	}
}

// once is a fault for each ID that two of a list have or that is empty.
func once[T any](f *faults, what string, all []T, id func(T) string) {
	seen := map[string]bool{}
	for _, v := range all {
		f.unless(id(v) != "" && !seen[id(v)], what, id(v))
		seen[id(v)] = true
	}
}

// refs is a fault for each lead of who to a thing there is none of.
func (f *faults) refs(there map[things.Kind]names, who string, some ...things.Ref) {
	for _, r := range some {
		f.unless(r.ID != "" && there[r.Kind][r.ID], who, string(r.Kind)+" "+r.ID)
	}
}

// check holds every name to what it names.
func (l lists) check() error {
	var f faults
	there := map[things.Kind]names{
		things.System: of(l.systems, func(v body.System) string { return v.ID }), things.Region: of(l.regions, func(v body.Region) string { return v.ID }),
		things.Structure: of(l.structures, func(v body.Structure) string { return v.ID }), things.Process: of(l.processes, func(v processes.Process) string { return v.ID }),
		things.Moment: of(l.moments, func(v history.Moment) string { return v.ID }), things.Person: of(l.people, func(v history.Person) string { return v.ID }),
		things.Plate: of(l.plates, func(v history.Plate) string { return v.ID }), things.Way: of(l.ways, func(v seeing.Way) string { return v.ID }),
		things.Term: of(l.terms, func(v seeing.Term) string { return v.ID }), things.Experiment: of(laboratory.Experiments, same),
	}
	for _, k := range tissues.Kinds {
		there[k] = of(slices.DeleteFunc(slices.Clone(l.entries), func(e tissues.Entry) bool { return e.Kind != k }), func(v tissues.Entry) string { return v.ID })
	}
	l.unique(&f)
	l.ofTheBody(&f, there)
	l.differ(&f, there)
	l.quiz(&f, there)
	l.ofTheTissues(&f, there)
	l.ofHistory(&f, there)
	for _, v := range l.processes {
		f.unless(v.Group >= 0 && v.Group < processes.Groups, v.ID, "its group")
		f.refs(there, v.ID, v.Leads...)
	}
	for _, v := range l.ways {
		f.refs(there, v.ID, v.Leads...)
	}
	for _, v := range l.experiments {
		f.need(v.ID, there[things.Experiment], v.ID)
	}
	return errors.Join(f...)
}

func (l lists) unique(f *faults) {
	once(f, "the systems", l.systems, func(v body.System) string { return v.ID })
	once(f, "the regions", l.regions, func(v body.Region) string { return v.ID })
	once(f, "the structures", l.structures, func(v body.Structure) string { return v.ID })
	once(f, "the views", l.views, func(v body.View) string { return v.ID })
	once(f, "the differences", l.differences, func(v body.Difference) string { return v.Of })
	once(f, "the tissues and cells", l.entries, func(v tissues.Entry) string { return v.ID })
	once(f, "the micrographs", l.micrographs, func(v tissues.Micrograph) string { return v.ID })
	once(f, "the processes", l.processes, func(v processes.Process) string { return v.ID })
	once(f, "the moments", l.moments, func(v history.Moment) string { return v.ID })
	once(f, "the people", l.people, func(v history.Person) string { return v.ID })
	once(f, "the plates", l.plates, func(v history.Plate) string { return v.ID })
	once(f, "the ways", l.ways, func(v seeing.Way) string { return v.ID })
	once(f, "the terms", l.terms, func(v seeing.Term) string { return v.ID })
}

func (l lists) ofTheBody(f *faults, there map[things.Kind]names) {
	views := of(l.views, func(v body.View) string { return v.ID })
	micrographs := of(l.micrographs, func(v tissues.Micrograph) string { return v.ID })
	for _, v := range l.views {
		f.need(v.ID, of([]body.Whose{body.Teaching, body.Man}, func(w body.Whose) string { return string(w) }), string(v.Body))
		f.unless(v.Body != "" && slices.Contains([]body.Side{body.Front, body.Back, body.Left}, v.Seen), v.ID, "its body or its side")
		f.unless(v.MM > 0 && len(v.Parts) > 0, v.ID, "its scale or its parts")
		for _, p := range v.Parts {
			f.need(v.ID, there[things.Structure], p.Of...)
		}
	}
	for _, v := range l.systems {
		f.need(v.ID, views, v.View)
		f.need(v.ID, micrographs, v.Micrograph)
		f.refs(there, v.ID, v.Leads...)
	}
	for _, v := range l.regions {
		f.need(v.ID, there[things.Structure], v.Tells)
		for _, layer := range v.Layers {
			f.unless(layer.View != "" && views[layer.View], v.ID, layer.View)
		}
	}
	for _, v := range l.structures {
		f.need(v.ID, there[things.System], v.Systems...)
		f.need(v.ID, there[things.Region], v.Regions...)
		f.need(v.ID, there[things.Structure], v.PartOf...)
		f.need(v.ID, views, v.Alone, v.Among)
		if v.Alone != "" {
			f.need(v.ID, views, body.BackOf(v.Alone))
		}
		f.unless(len(v.Facts) == 0 || v.FactsFrom != nil, v.ID, "facts of no source")
		for _, fact := range v.Facts {
			f.unless(!slices.Contains(v.Differs, fact.Name), v.ID, fact.Name+", on which its sources differ")
		}
		f.refs(there, v.ID, v.Leads...)
	}
}

func (l lists) differ(f *faults, there map[things.Kind]names) {
	const all = 100
	sorts := of(body.Sorts, same)
	for _, v := range l.differences {
		f.need("a difference", there[things.Structure], v.Of)
		f.need(v.Of, sorts, v.Sort)
		f.unless(v.Sort != "" && len(v.Words.Sentences) == 1 && v.Share >= 0 && v.Share <= all, v.Of, "no sort, no one sentence or no share there is")
	}
}

// quiz holds each question to a structure that its picture has.
func (l lists) quiz(f *faults, there map[things.Kind]names) {
	views := map[string]body.View{}
	for _, v := range l.views {
		views[v.ID] = v
	}
	for _, a := range l.asks {
		v := views[a.View]
		f.unless(a.Structure != "" && there[things.Structure][a.Structure] && len(v.Holding(a.Structure)) > 0, "the quiz", a.Structure+" in "+a.View)
	}
}

func (l lists) ofTheTissues(f *faults, there map[things.Kind]names) {
	views := of(l.views, func(v body.View) string { return v.ID })
	micrographs := of(l.micrographs, func(v tissues.Micrograph) string { return v.ID })
	for _, v := range l.entries {
		f.unless(slices.Contains(tissues.Kinds, v.Kind) && v.Group >= 0 && v.Group < len(tissues.Groups), v.ID, "its kind or its group")
		f.need(v.ID, micrographs, v.Micrograph)
		f.refs(there, v.ID, v.Leads...)
	}
	for _, v := range l.micrographs {
		f.need(v.ID, there[things.Structure], v.Structure)
		f.unless(v.Whose != "", v.ID, "nobody, nor that its source does not say")
	}
	for i, v := range l.steps {
		f.need(v.ID, views, v.View)
		f.need(v.ID, micrographs, v.Micrograph)
		f.unless((v.Joins != nil) == (i < len(l.steps)-1), v.ID, "the step after it")
		if v.Of != nil {
			f.refs(there, v.ID, *v.Of)
		}
	}
}

func (l lists) ofHistory(f *faults, there map[things.Kind]names) {
	world, homes, sorts := of(history.Regions, same), of(history.Homes, same), of(history.Sorts, same)
	for _, v := range l.moments {
		f.unless(v.Sort != "" && v.Region != "" && v.Date != "", v.ID, "no sort, no part of the world or no date")
		f.need(v.ID, world, v.Region)
		f.need(v.ID, sorts, v.Sort)
		f.need(v.ID, there[things.Person], v.People...)
		f.refs(there, v.ID, v.Leads...)
	}
	for _, v := range l.people {
		f.unless(v.Region != "", v.ID, "no part of the world")
		f.need(v.ID, homes, v.Region)
	}
	for _, v := range l.plates {
		f.need(v.ID, there[things.Person], v.Person)
		f.refs(there, v.ID, v.Leads...)
	}
}
