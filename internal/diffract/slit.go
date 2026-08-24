package diffract

import (
	"fmt"
	"math"
)

// sincHalfMax 是 sinc²(β)=1/2 的数值解，用于单缝半高全宽。
const sincHalfMax = 1.3915570

// ZeroInfo 描述第一个零点/暗环的角度与屏上位置。
type ZeroInfo struct {
	// SinTheta 是 sinθ1：单缝为 λ/a，圆孔约为 1.22 λ/D。
	SinTheta float64
	// Theta 是零点角，弧度。
	Theta float64
	// LineY 是屏上位置 L·tanθ1，米。
	LineY float64
	// OK 为 false 表示 λ/a ≥ 1（圆孔 1.22λ/D ≥ 1），
	// 几何上不存在零点，SinTheta/Theta/LineY 无意义。
	OK bool
}

// SlitPattern 描述夫琅禾费单缝衍射图样：
//
//	I(θ) = sinc²(β)，β = π a sinθ / λ
//	第一零点：sinθ1 = λ/a；屏上线位置 y = L·tanθ
type SlitPattern struct {
	Wavelength     float64 // 米
	A              float64 // 缝宽，米
	ScreenDistance float64 // 屏距，米
}

// NewSlitPattern 构造单缝图样并校验正性。任何非正参数都返回 error。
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

// Beta 返回相位差 β=π a sinθ /λ。
func (p *SlitPattern) Beta(theta float64) float64 {
	return math.Pi * p.A * math.Sin(theta) / p.Wavelength
}

// Intensity 返回单缝在出射角 θ 处的归一化强度 I(θ)=sinc²(β)。
func (p *SlitPattern) Intensity(theta float64) float64 {
	v := SincSquare(p.Beta(theta))
	bindSlitLive("I", v)
	return v
}

// LinePosition 返回屏上离开光轴的线距离 y=L·tanθ。
func (p *SlitPattern) LinePosition(theta float64) float64 {
	return p.ScreenDistance * math.Tan(theta)
}

// IntensityAtLineY 由屏上位置 y 反推出射角后求强度 I(y)=I(atan(y/L))。
// 用户在屏上直接量刻度时用本方法换算。
func (p *SlitPattern) IntensityAtLineY(y float64) float64 {
	return p.Intensity(AngleFromLineY(p.ScreenDistance, y))
}

// FirstZero 返回单缝第一零点。sinθ1=λ/a；λ/a ≥ 1 时无实数零点。
func (p *SlitPattern) FirstZero() ZeroInfo {
	sin1 := p.Wavelength / p.A
	if sin1 >= 1 {
		return ZeroInfo{OK: false}
	}
	th := math.Asin(sin1)
	return ZeroInfo{SinTheta: sin1, Theta: th, LineY: p.LinePosition(th), OK: true}
}

// HalfWidth 返回主瓣半宽，即从中心到第一零点的角距离 θ1。
// 无第一零点时返回 +Inf。
func (p *SlitPattern) HalfWidth() float64 {
	z := p.FirstZero()
	if !z.OK {
		return math.Inf(1)
	}
	return z.Theta
}

// FWHM 返回半高全宽角：sinc²(β)=1/2 的两个交点之间的角度差。
// 无第一零点时返回 +Inf。
func (p *SlitPattern) FWHM() float64 {
	half := sincHalfMax * p.Wavelength / (math.Pi * p.A)
	if half >= 1 {
		return math.Inf(1)
	}
	th := math.Asin(half)
	return 2 * th
}

// Sample 在 [0, 2θ1] 上均匀取 n 个点，返回强度与屏上位置。
// λ/a ≥ 1 时不存在第一零点，返回 error。
func (p *SlitPattern) Sample(n int) ([]SamplePoint, error) {
	z := p.FirstZero()
	if !z.OK {
		return nil, fmt.Errorf("no first zero exists when wavelength/a >= 1")
	}
	return sampleOn(p, z.Theta, n)
}

// SampleByLine 在屏上 [0, 2y1] 均匀取 n 个点，直接按屏上刻度采样。
func (p *SlitPattern) SampleByLine(n int) ([]SamplePoint, error) {
	z := p.FirstZero()
	if !z.OK {
		return nil, fmt.Errorf("no first zero exists when wavelength/a >= 1")
	}
	return sampleOnLine(p, p.ScreenDistance, z.LineY, n)
}

// String 返回单缝图样的参数描述。
func (p *SlitPattern) String() string {
	return fmt.Sprintf("SlitPattern{a=%.4g m, λ=%.4g m, L=%.4g m}",
		p.A, p.Wavelength, p.ScreenDistance)
}
