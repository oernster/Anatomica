package laboratory

// Lens is a thin one that gathers light with something standing before it, in whole millimetres
// (FR-092, FR-093).
type Lens struct{ Focal, Object int }

// Image is what the lens makes.
type Image int

// What it may be.
const (
	Real      Image = iota
	Beside          // the rays leave side by side: there is no image
	Spreading       // they spread as if from behind the lens: there is no real image
)

// String is it in words.
func (i Image) String() string {
	return [...]string{"a real image", "no image: the rays leave side by side", "no real image: the rays spread"}[i]
}

// Image is which of them; the whole millimetres are compared before anything is divided.
func (l Lens) Image() Image {
	switch {
	case l.Object == l.Focal:
		return Beside
	case l.Object < l.Focal:
		return Spreading
	}
	return Real
}

// At is where a real image stands behind the lens, in millimetres, with its size against the
// object's, below 0 for upside down. It reports false where there is none.
func (l Lens) At() (millimetres, size float64, real bool) {
	if l.Image() != Real {
		return 0, 0, false
	}
	past := float64(l.Object - l.Focal)
	return float64(l.Object) * float64(l.Focal) / past, -float64(l.Focal) / past, true
}
