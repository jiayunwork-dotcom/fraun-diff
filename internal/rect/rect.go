package rect

import (
	"fmt"
	"math"

	"fraun-diff/internal/diffract"
)

type Aperture struct {
	Wavelength     float64
	Ax             float64
	Ay             float64
	ScreenDistance float64
}

func New(wavelength, ax, ay, screen float64) (Aperture, error) {
	if wavelength <= 0 {
		return Aperture{}, fmt.Errorf("rect: wavelength must be > 0")
	}
	if ax <= 0 {
		return Aperture{}, fmt.Errorf("rect: ax must be > 0")
	}
	if ay <= 0 {
		return Aperture{}, fmt.Errorf("rect: ay must be > 0")
	}
	if screen <= 0 {
		return Aperture{}, fmt.Errorf("rect: screen distance must be > 0")
	}
	return Aperture{Wavelength: wavelength, Ax: ax, Ay: ay, ScreenDistance: screen}, nil
}

func (p Aperture) BetaX(thetax float64) float64 {
	return math.Pi * p.Ax * math.Sin(thetax) / p.Wavelength
}

func (p Aperture) BetaY(thetay float64) float64 {
	return math.Pi * p.Ay * math.Sin(thetay) / p.Wavelength
}

func (p Aperture) Intensity(thetax, thetay float64) float64 {
	return diffract.SincSquare(p.BetaX(thetax)) * diffract.SincSquare(p.BetaY(thetay))
}

func (p Aperture) ZeroX() (float64, error) {
	s := p.Wavelength / p.Ax
	if s >= 1 {
		return 0, fmt.Errorf("rect: no real x zero")
	}
	return math.Asin(s), nil
}

func (p Aperture) ZeroY() (float64, error) {
	s := p.Wavelength / p.Ay
	if s >= 1 {
		return 0, fmt.Errorf("rect: no real y zero")
	}
	return math.Asin(s), nil
}

func (p Aperture) Aspect() float64 {
	return p.Ax / p.Ay
}

func (p Aperture) LineX(thetax float64) float64 {
	return p.ScreenDistance * math.Tan(thetax)
}

func (p Aperture) LineY(thetay float64) float64 {
	return p.ScreenDistance * math.Tan(thetay)
}

func (p Aperture) AxisX(n int) ([]float64, error) {
	if n < 2 {
		return nil, fmt.Errorf("rect: need at least 2 samples")
	}
	zx, err := p.ZeroX()
	if err != nil {
		return nil, err
	}
	out := make([]float64, n)
	for i := 0; i < n; i++ {
		t := zx * float64(i) / float64(n-1)
		out[i] = p.Intensity(t, 0)
	}
	return out, nil
}

func (p Aperture) AxisY(n int) ([]float64, error) {
	if n < 2 {
		return nil, fmt.Errorf("rect: need at least 2 samples")
	}
	zy, err := p.ZeroY()
	if err != nil {
		return nil, err
	}
	out := make([]float64, n)
	for i := 0; i < n; i++ {
		t := zy * float64(i) / float64(n-1)
		out[i] = p.Intensity(0, t)
	}
	return out, nil
}

func (p Aperture) Separable(thetax, thetay float64) bool {
	ixy := p.Intensity(thetax, thetay)
	ix := p.Intensity(thetax, 0)
	iy := p.Intensity(0, thetay)
	if ix == 0 || iy == 0 {
		return ixy == 0
	}
	return math.Abs(ixy-ix*iy) <= 1e-12
}
