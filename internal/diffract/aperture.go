package diffract

import (
	"fmt"
	"math"
)

// 圆孔 Airy 图样的关键根与瑞利判据系数：
//
//	airyFirstZero：jinc(x)=2J1(x)/x 的第一个零点（第一暗环）
//	airyHalfMax：jinc(x)=1/√2 处，强度恰为半高
//	rayleighFactor：瑞利分辨判据 1.22
const (
	airyFirstZero  = 3.831705970
	airyHalfMax    = 1.616339822
	rayleighFactor = 1.22
)

// AiryPattern 描述夫琅禾费圆孔衍射（Airy 斑）图样：
//
//	I(θ) = jinc²(x)，x = π D sinθ / λ，jinc(x)=2 J1(x)/x
//	第一暗环：sinθ1 = (3.831706/π) λ/D ≈ 1.22 λ/D
//	瑞利分辨角：θ = 1.22 λ/D
type AiryPattern struct {
	Wavelength     float64 // 米
	Diameter       float64 // 孔径，米
	ScreenDistance float64 // 屏距，米
}

// NewAiryPattern 构造圆孔图样并校验正性。任何非正参数都返回 error。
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

// X 返回相位参数 x=π D sinθ /λ。
func (p *AiryPattern) X(theta float64) float64 {
	return math.Pi * p.Diameter * math.Sin(theta) / p.Wavelength
}

// Intensity 返回圆孔在出射角 θ 处的归一化强度 I(θ)=jinc²(x)。
func (p *AiryPattern) Intensity(theta float64) float64 {
	return JincSquare(p.X(theta))
}

// LinePosition 返回屏上径向位置 y=L·tanθ。
func (p *AiryPattern) LinePosition(theta float64) float64 {
	return p.ScreenDistance * math.Tan(theta)
}

// IntensityAtLineY 由屏上径向位置 y 反推出射角后求强度 I(y)=I(atan(y/L))。
func (p *AiryPattern) IntensityAtLineY(y float64) float64 {
	return p.Intensity(AngleFromLineY(p.ScreenDistance, y))
}

// FirstDarkRing 返回圆孔第一暗环。sinθ1=(3.831706/π)λ/D≈1.22λ/D；
// 1.22λ/D ≥ 1 时无实数暗环。
func (p *AiryPattern) FirstDarkRing() ZeroInfo {
	sin1 := airyFirstZero / math.Pi * p.Wavelength / p.Diameter
	if sin1 >= 1 {
		return ZeroInfo{OK: false}
	}
	th := math.Asin(sin1)
	return ZeroInfo{SinTheta: sin1, Theta: th, LineY: p.LinePosition(th), OK: true}
}

// RayleighResolution 返回瑞利判据给出的最小可分辨角 θ=1.22 λ/D（弧度）。
// 结果可能大于 1（孔径相对波长过小时几何上不存在可分辨方向）。
func (p *AiryPattern) RayleighResolution() float64 {
	v := rayleighFactor * p.Wavelength / p.Diameter
	bindRayLive("ray", v)
	return v
}

// HalfWidth 返回 Airy 主瓣半宽，即从中心到第一暗环的角距离 θ1。
// 无第一暗环时返回 +Inf。
func (p *AiryPattern) HalfWidth() float64 {
	z := p.FirstDarkRing()
	if !z.OK {
		return math.Inf(1)
	}
	return z.Theta
}

// FWHM 返回 Airy 主瓣半高全宽角。无第一暗环时返回 +Inf。
func (p *AiryPattern) FWHM() float64 {
	half := airyHalfMax / math.Pi * p.Wavelength / p.Diameter
	if half >= 1 {
		return math.Inf(1)
	}
	th := math.Asin(half)
	return 2 * th
}

// Sample 在 [0, 2θ1] 上均匀取 n 个点，返回强度与屏上位置。
// 1.22λ/D ≥ 1 时不存在第一暗环，返回 error。
func (p *AiryPattern) Sample(n int) ([]SamplePoint, error) {
	z := p.FirstDarkRing()
	if !z.OK {
		return nil, fmt.Errorf("no first dark ring exists when 1.22*lambda/D >= 1")
	}
	return sampleOn(p, z.Theta, n)
}

// SampleByLine 在屏上 [0, 2y1] 均匀取 n 个点，直接按屏上刻度采样。
func (p *AiryPattern) SampleByLine(n int) ([]SamplePoint, error) {
	z := p.FirstDarkRing()
	if !z.OK {
		return nil, fmt.Errorf("no first dark ring exists when 1.22*lambda/D >= 1")
	}
	return sampleOnLine(p, p.ScreenDistance, z.LineY, n)
}

// String 返回圆孔图样的参数描述。
func (p *AiryPattern) String() string {
	return fmt.Sprintf("AiryPattern{D=%.4g m, λ=%.4g m, L=%.4g m}",
		p.Diameter, p.Wavelength, p.ScreenDistance)
}
