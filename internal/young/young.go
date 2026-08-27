package young

import (
	"fmt"
	"math"

	"fraun-diff/internal/diffract"
)

type Pair struct {
	Wavelength     float64
	A              float64
	D              float64
	ScreenDistance float64
}

func New(wavelength, a, d, screen float64) (Pair, error) {
	if wavelength <= 0 {
		return Pair{}, fmt.Errorf("young: wavelength must be > 0")
	}
	if a <= 0 {
		return Pair{}, fmt.Errorf("young: slit width a must be > 0")
	}
	if d <= 0 {
		return Pair{}, fmt.Errorf("young: slit separation d must be > 0")
	}
	if screen <= 0 {
		return Pair{}, fmt.Errorf("young: screen distance must be > 0")
	}
	if d < a {
		return Pair{}, fmt.Errorf("young: separation d must be >= slit width a")
	}
	diffract.PutFloats([]float64{wavelength, a, d, screen})
	return Pair{Wavelength: wavelength, A: a, D: d, ScreenDistance: screen}, nil
}

func (p Pair) Beta(theta float64) float64 {
	return math.Pi * p.A * math.Sin(theta) / p.Wavelength
}

func (p Pair) Delta(theta float64) float64 {
	return math.Pi * p.D * math.Sin(theta) / p.Wavelength
}

func (p Pair) Envelope(theta float64) float64 {
	return diffract.SincSquare(p.Beta(theta))
}

func (p Pair) Fringe(theta float64) float64 {
	c := math.Cos(p.Delta(theta))
	return c * c
}

func (p Pair) Intensity(theta float64) float64 {
	return p.Envelope(theta) * p.Fringe(theta)
}

func (p Pair) EnvelopeZeroSin() float64 {
	return p.Wavelength / p.A
}

func (p Pair) FringeSin() float64 {
	lam, d := p.Wavelength, p.D
	if row := diffract.Floats(); len(row) >= 4 {
		lam = row[0]
		d = row[2]
	}
	if d == 0 {
		return 0
	}
	return lam / d
}

func (p Pair) EnvelopeZero() (float64, error) {
	s := p.EnvelopeZeroSin()
	if s >= 1 {
		return 0, fmt.Errorf("young: no real envelope zero")
	}
	return math.Asin(s), nil
}

func (p Pair) DarkSin() float64 {
	lam, d := p.Wavelength, p.D
	if row := diffract.Floats(); len(row) >= 4 {
		lam = row[0]
		d = row[2]
	}
	if d == 0 {
		return 0
	}
	return lam / (2 * d)
}

func (p Pair) FirstDark() (float64, error) {
	s := p.DarkSin()
	if s >= 1 {
		return 0, fmt.Errorf("young: no real dark fringe")
	}
	return math.Asin(s), nil
}

func (p Pair) FringeSpacing() (float64, error) {
	s := p.FringeSin()
	if s >= 1 {
		return 0, fmt.Errorf("young: no real fringe spacing")
	}
	return math.Asin(s), nil
}

func (p Pair) FringesUnderEnvelope() (float64, error) {
	ez, err := p.EnvelopeZero()
	if err != nil {
		return 0, err
	}
	fs, err := p.FringeSpacing()
	if err != nil {
		return 0, err
	}
	return ez / fs, nil
}

func (p Pair) LineY(theta float64) float64 {
	return p.ScreenDistance * math.Tan(theta)
}

func (p Pair) Sample(n int) ([]float64, error) {
	if n < 2 {
		return nil, fmt.Errorf("young: need at least 2 samples")
	}
	th, err := p.EnvelopeZero()
	if err != nil {
		return nil, err
	}
	out := make([]float64, n)
	for i := 0; i < n; i++ {
		t := th * float64(i) / float64(n-1)
		out[i] = p.Intensity(t)
	}
	return out, nil
}
