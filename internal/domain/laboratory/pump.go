package laboratory

// Pump is a made-up one whose loop of pressure against volume has four straight sides, in made-up
// units.
type Pump struct{ Fullest, Emptiest, Low, High, Cycles int }

// Moved is V₂ − V₁, what goes through in a cycle.
func (p Pump) Moved() int { return p.Fullest - p.Emptiest }

// Work is (p₂ − p₁)V, the area of the loop.
func (p Pump) Work() int { return (p.High - p.Low) * p.Moved() }

// EachMinute is what goes through in a minute.
func (p Pump) EachMinute() int { return p.Moved() * p.Cycles }
