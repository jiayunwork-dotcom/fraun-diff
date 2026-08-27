package report

import (
	"fmt"
	"math"

	"fraun-diff/internal/diffract"
	"fraun-diff/internal/model"
)

const DefaultSamples = 9

type PatternReport struct {
	Name           string
	Kind           model.Kind
	Description    string
	SizeLabel      string
	Size           float64
	Wavelength     float64
	ScreenDistance float64

	FirstZero    diffract.ZeroInfo
	HasFirstZero bool
	HalfWidth    float64
	FWHM         float64
	FWHMOK       bool
	Rayleigh     float64
	RayleighNote string
	Samples      []diffract.SamplePoint
	Formula      string
}

func BuildPattern(c model.Case) (*PatternReport, error) {
	r := &PatternReport{
		Name:           model.NameOf(c),
		Kind:           c.Kind(),
		Description:    model.Description(c),
		Size:           c.Size(),
		Wavelength:     model.WavelengthOf(c),
		ScreenDistance: model.ScreenDistanceOf(c),
	}
	switch c.Kind() {
	case model.KindSlit:
		r.SizeLabel = "缝宽 a"
		r.Formula = "I(θ)=sinc²(β)，β=π a sinθ/λ"
		p, err := diffract.NewSlitPattern(model.WavelengthOf(c), c.Size(), model.ScreenDistanceOf(c))
		if err != nil {
			return nil, err
		}
		z := p.FirstZero()
		r.FirstZero = z
		r.HasFirstZero = z.OK
		r.HalfWidth = p.HalfWidth()
		r.FWHM = p.FWHM()
		r.FWHMOK = !math.IsInf(r.FWHM, 1)
		if z.OK {
			n := effectiveSamples(model.SamplesOf(c))
			r.Samples, err = p.Sample(n)
			if err != nil {
				return nil, err
			}
		}
	case model.KindAperture:
		r.SizeLabel = "孔径 D"
		r.Formula = "I(θ)=jinc²(x)，x=π D sinθ/λ"
		p, err := diffract.NewAiryPattern(model.WavelengthOf(c), c.Size(), model.ScreenDistanceOf(c))
		if err != nil {
			return nil, err
		}
		z := p.FirstDarkRing()
		r.FirstZero = z
		r.HasFirstZero = z.OK
		r.HalfWidth = p.HalfWidth()
		r.FWHM = p.FWHM()
		r.FWHMOK = !math.IsInf(r.FWHM, 1)
		r.Rayleigh = p.RayleighResolution()
		if r.Rayleigh >= 1 {
			r.RayleighNote = "（1.22λ/D ≥ 1：几何上不存在可分辨方向）"
		}
		if z.OK {
			n := effectiveSamples(model.SamplesOf(c))
			r.Samples, err = p.Sample(n)
			if err != nil {
				return nil, err
			}
		}
	default:
		return nil, fmt.Errorf("unsupported kind %q", c.Kind())
	}
	return r, nil
}

func effectiveSamples(n int) int {
	if n < 2 {
		return DefaultSamples
	}
	return n
}
