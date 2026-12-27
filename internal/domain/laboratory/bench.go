package laboratory

import "remarkablepro-common/domain/keyed"

// Bench is what the pages of the experiments say with the weakening of beams the chart is of.
type Bench struct {
	*keyed.List[Explained]
	Beams []Attenuation
}

// NewBench is a bench of them.
func NewBench(all []Explained, beams []Attenuation) *Bench {
	return &Bench{keyed.New(all, func(e *Explained) string { return e.ID }), beams}
}
