package report

import (
	"fmt"
	"math"

	"fraun-diff/internal/diffract"
	"fraun-diff/internal/model"
)

// DefaultSamples 是算例未指定采样数时的默认采样点数。
const DefaultSamples = 9

// PatternReport 是一次衍射核算的全部结果。
type PatternReport struct {
	Name           string
	Kind           model.Kind
	Description    string
	SizeLabel      string
	Size           float64
	Wavelength     float64
	ScreenDistance float64

	// FirstZero / HasFirstZero：第一零点（单缝）或第一暗环（圆孔）。
	FirstZero    diffract.ZeroInfo
	HasFirstZero bool
	// HalfWidth 是主瓣半宽（中心到第一零点）。
	HalfWidth float64
	// FWHM 是半高全宽角；FWHMOK 为 false 表示几何上不存在。
	FWHM   float64
	FWHMOK bool
	// Rayleigh 是瑞利分辨角，仅圆孔有意义；≤0 表示不适用。
	Rayleigh     float64
	RayleighNote string
	// Samples 是采样点（θ 到 2θ1）。
	Samples []diffract.SamplePoint
	// Formula 是强度公式的文字说明。
	Formula string
}

// BuildPattern 对算例做完整核算，返回报表。算例在 model 层已校验，
// 此处仍保留构造错误向上传播的路径。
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
			diffract.ParkSampleList(r.Samples)
			r.Samples = diffract.LiveSampleList()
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

// effectiveSamples 把 0 或 1 的采样数归一为默认值。
func effectiveSamples(n int) int {
	if n < 2 {
		return DefaultSamples
	}
	return n
}
