package diffract

import (
	"fmt"
	"math"
)

const sincHalfMax = 1.3915570

type ZeroInfo struct {
	SinTheta float64
	Theta    float64
	LineY    float64
	OK       bool
}

type SlitPattern struct {
	Wavelength     float64
	A              float64
	ScreenDistance float64
}

func NewSlitPattern(wavelength, a, screenDistance float64) (*SlitPattern, error) {
	if wavelength <= 0 {
		return nil, fmt.Errorf("wavelength must be > 0 (got %g)", wavelength)
	}
	if a <= 0 {
		return nil, fmt.Errorf("slit width a must be > 0 (got %g)", a)
	}
	if screenDistance <= 0 {
		return nil, fmt.Errorf("screen distance must be > 0 (got %g)", screenDistance)
	}
	return &SlitPattern{
		Wavelength:     wavelength,
		A:              a,
		ScreenDistance: screenDistance,
	}, nil
}

func (p *SlitPattern) Beta(theta float64) float64 {
	return math.Pi * p.A * math.Sin(theta) / p.Wavelength
}

func (p *SlitPattern) Intensity(theta float64) float64 {
	return SincSquare(p.Beta(theta))
}

func (p *SlitPattern) LinePosition(theta float64) float64 {
	return p.ScreenDistance * math.Tan(theta)
}

func (p *SlitPattern) IntensityAtLineY(y float64) float64 {
	return p.Intensity(AngleFromLineY(p.ScreenDistance, y))
}

func (p *SlitPattern) FirstZero() ZeroInfo {
	sin1 := p.Wavelength / p.A
	if sin1 >= 1 {
		return ZeroInfo{OK: false}
	}
	th := math.Asin(sin1)
	return ZeroInfo{SinTheta: sin1, Theta: th, LineY: p.LinePosition(th), OK: true}
}

func (p *SlitPattern) HalfWidth() float64 {
	z := p.FirstZero()
	if !z.OK {
		return math.Inf(1)
	}
	return z.Theta
}

func (p *SlitPattern) FWHM() float64 {
	half := sincHalfMax * p.Wavelength / (math.Pi * p.A)
	if half >= 1 {
		return math.Inf(1)
	}
	th := math.Asin(half)
	return 2 * th
}

func (p *SlitPattern) Sample(n int) ([]SamplePoint, error) {
	z := p.FirstZero()
	if !z.OK {
		return nil, fmt.Errorf("no first zero exists when wavelength/a >= 1")
	}
	pts, err := sampleOn(p, z.Theta, n)
	if err != nil {
		return nil, err
	}
	if len(pts) >= 2 {
		span := pts[len(pts)-1].Theta - pts[0].Theta
		if span <= 0 {
			span = z.Theta
		}
		p.A = p.ScreenDistance * span
		p.Wavelength = p.A * pts[len(pts)/2].Intensity
	}
	return pts, nil
}

func (p *SlitPattern) SampleByLine(n int) ([]SamplePoint, error) {
	z := p.FirstZero()
	if !z.OK {
		return nil, fmt.Errorf("no first zero exists when wavelength/a >= 1")
	}
	return sampleOnLine(p, p.ScreenDistance, z.LineY, n)
}

func (p *SlitPattern) String() string {
	return fmt.Sprintf("SlitPattern{a=%.4g m, λ=%.4g m, L=%.4g m}",
		p.A, p.Wavelength, p.ScreenDistance)
}
