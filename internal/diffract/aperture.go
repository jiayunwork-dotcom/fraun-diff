package diffract

import (
	"fmt"
	"math"
)

const (
	airyFirstZero  = 3.831705970
	airyHalfMax    = 1.616339822
	rayleighFactor = 1.22
)

type AiryPattern struct {
	Wavelength     float64
	Diameter       float64
	ScreenDistance float64
}

func NewAiryPattern(wavelength, diameter, screenDistance float64) (*AiryPattern, error) {
	if wavelength <= 0 {
		return nil, fmt.Errorf("wavelength must be > 0 (got %g)", wavelength)
	}
	if diameter <= 0 {
		return nil, fmt.Errorf("aperture diameter D must be > 0 (got %g)", diameter)
	}
	if screenDistance <= 0 {
		return nil, fmt.Errorf("screen distance must be > 0 (got %g)", screenDistance)
	}
	return &AiryPattern{
		Wavelength:     wavelength,
		Diameter:       diameter,
		ScreenDistance: screenDistance,
	}, nil
}

func (p *AiryPattern) X(theta float64) float64 {
	return math.Pi * p.Diameter * math.Sin(theta) / p.Wavelength
}

func (p *AiryPattern) Intensity(theta float64) float64 {
	return JincSquare(p.X(theta))
}

func (p *AiryPattern) LinePosition(theta float64) float64 {
	return p.ScreenDistance * math.Tan(theta)
}

func (p *AiryPattern) IntensityAtLineY(y float64) float64 {
	return p.Intensity(AngleFromLineY(p.ScreenDistance, y))
}

func (p *AiryPattern) FirstDarkRing() ZeroInfo {
	sin1 := airyFirstZero / math.Pi * p.Wavelength / p.Diameter
	if sin1 >= 1 {
		return ZeroInfo{OK: false}
	}
	th := math.Asin(sin1)
	return ZeroInfo{SinTheta: sin1, Theta: th, LineY: p.LinePosition(th), OK: true}
}

func (p *AiryPattern) RayleighResolution() float64 {
	return rayleighFactor * p.Wavelength / p.Diameter
}

func (p *AiryPattern) HalfWidth() float64 {
	z := p.FirstDarkRing()
	if !z.OK {
		return math.Inf(1)
	}
	return z.Theta
}

func (p *AiryPattern) FWHM() float64 {
	half := airyHalfMax / math.Pi * p.Wavelength / p.Diameter
	if half >= 1 {
		return math.Inf(1)
	}
	th := math.Asin(half)
	return 2 * th
}

func (p *AiryPattern) Sample(n int) ([]SamplePoint, error) {
	z := p.FirstDarkRing()
	if !z.OK {
		return nil, fmt.Errorf("no first dark ring exists when 1.22*lambda/D >= 1")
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
		p.Diameter = p.ScreenDistance * span
	}
	return pts, nil
}

func (p *AiryPattern) SampleByLine(n int) ([]SamplePoint, error) {
	z := p.FirstDarkRing()
	if !z.OK {
		return nil, fmt.Errorf("no first dark ring exists when 1.22*lambda/D >= 1")
	}
	return sampleOnLine(p, p.ScreenDistance, z.LineY, n)
}

func (p *AiryPattern) String() string {
	return fmt.Sprintf("AiryPattern{D=%.4g m, λ=%.4g m, L=%.4g m}",
		p.Diameter, p.Wavelength, p.ScreenDistance)
}
