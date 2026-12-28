// Package laboratory is the sums of the experiments, in SI units. Each is worked by the formula its
// page shows and held to values worked out apart from it (NFR-ACCURATE-002). None is about a body.
package laboratory

import "remarkablepro-common/domain/cited"

// The units, each part of the name of its type.
type (
	Metres               float64
	Newtons              float64
	NewtonMetres         float64
	Pascals              float64
	PascalSeconds        float64
	KilogramsPerCubic    float64
	MetresPerSecond      float64
	Seconds              float64
	CubicMetresPerSecond float64
	Resistance           float64 // pascal seconds per cubic metre
	SquareMetresPerSec   float64
	MolesPerCubic        float64
	Flux                 float64 // moles per square metre and second
	PerMetre             float64
	SquareMetres         float64
	Kelvin               float64
	WattsPerMetreKelvin  float64
	WattsPerSquareKelvin float64 // for each square metre and kelvin
	WattsPerSquare       float64 // for each square metre
	Volts                float64
)

// The experiments by their IDs, in the order they are listed.
const (
	TubeID       = "tube"
	LeverID      = "lever"
	LensID       = "lens"
	DiffusionID  = "diffusion"
	ScannerID    = "scanner"
	RodID        = "rod"
	HeatID       = "heat"
	BindingID    = "binding"
	PumpID       = "pump"
	OsmosisID    = "osmosis"
	MembraneID   = "membrane"
	HounsfieldID = "hounsfield" // the chart beside the scanner
)

// Experiments are they.
var Experiments = []string{TubeID, LeverID, LensID, DiffusionID, ScannerID, RodID, HeatID, BindingID, PumpID, OsmosisID, MembraneID, HounsfieldID}

// Letter is one of a formula's with what it stands for; Unit is empty for a bare number.
type Letter struct{ Letter, Means, Unit string }

// Explained is what the page of an experiment says beside its figures: the formulas, what is taken
// for granted and what it does not tell (FR-086, FR-097).
type Explained struct {
	ID, Title       string
	Formulas        []string
	Letters         []Letter
	Granted, Silent []string
	Sources         []cited.Source
}
