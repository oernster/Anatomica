package laboratory

import (
	"math"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/figures"
)

// Beam is one of X-rays going through a block (FR-095).
type Beam struct {
	Attenuation PerMetre
	Thickness   Metres
}

// Through is the share that comes straight out, exp(−μx); Stopped the share that does not.
func (b Beam) Through() float64 {
	return math.Exp(-float64(b.Attenuation) * float64(b.Thickness))
}

func (b Beam) Stopped() float64 {
	return -math.Expm1(-float64(b.Attenuation) * float64(b.Thickness))
}

// Half is how much of the block lets half of the beam through: ln 2 / μ.
func (b Beam) Half() Metres { return Metres(math.Ln2 / float64(b.Attenuation)) }

// Echo is a sound sent and heard again (FR-095).
type Echo struct {
	Speed MetresPerSecond
	After Seconds
}

// Depth is how far it went before it turned back: ct/2.
func (e Echo) Depth() Metres { return Metres(float64(e.Speed) * float64(e.After) / 2) }

// Attenuation is how a beam of one energy is weakened by water, by air and by a mixture like bone:
// μ/ρ in square centimetres a gram, with the digits its source prints (FR-096).
type Attenuation struct {
	KeV              int
	Water, Air, Bone figures.Decimal
	From             cited.Source
}

// The densities in grams a cubic centimetre. They are chosen by this app; the bone is nobody's.
const (
	WaterDensity = 1.0
	AirDensity   = 0.0012
	BoneDensity  = 1.9
)

// scale is what the Hounsfield unit counts in: water is 0 and air −1000.
const scale = 1000

// Hounsfield is the number of the bone mixture: 1000 (μ − μ of water) / (μ of water − μ of air).
func (a Attenuation) Hounsfield() float64 {
	water := a.Water.Float() * WaterDensity
	return scale * (a.Bone.Float()*BoneDensity - water) / (water - a.Air.Float()*AirDensity)
}
