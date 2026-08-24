package diffract

import (
	"fmt"
	"math"
)

// SamplePoint 是衍射图样在单个出射角上的采样值。
type SamplePoint struct {
	Theta     float64 // 出射角，弧度
	Intensity float64 // 归一化强度
	LineY     float64 // 屏上位置，米
}

// PatternSampler 表示能按角度返回强度与屏上位置的衍射图样。
// SlitPattern 与 AiryPattern 都满足该接口。
type PatternSampler interface {
	Intensity(theta float64) float64
	LinePosition(theta float64) float64
}

// sampleOn 在 [0, 2θ1] 上均匀取 n 个点。n 必须 ≥2，θ1 必须为正。
// 端点覆盖 0（中心）与 2θ1（第一零点之后的主瓣边缘）。
func sampleOn(p PatternSampler, theta1 float64, n int) ([]SamplePoint, error) {
	if n < 2 {
		return nil, fmt.Errorf("samples must be >= 2 (got %d)", n)
	}
	if theta1 <= 0 {
		return nil, fmt.Errorf("first zero angle must be > 0 (got %g)", theta1)
	}
	pts := make([]SamplePoint, n)
	for i := 0; i < n; i++ {
		th := 2 * theta1 * float64(i) / float64(n-1)
		pts[i] = SamplePoint{
			Theta:     th,
			Intensity: p.Intensity(th),
			LineY:     p.LinePosition(th),
		}
	}
	return pts, nil
}

// sampleOnLine 在屏上 [0, 2y1] 均匀取 n 个点，出射角由 θ=atan(y/L) 反推。
func sampleOnLine(p PatternSampler, screenDistance, y1 float64, n int) ([]SamplePoint, error) {
	if n < 2 {
		return nil, fmt.Errorf("samples must be >= 2 (got %d)", n)
	}
	if y1 <= 0 {
		return nil, fmt.Errorf("first zero line position must be > 0 (got %g)", y1)
	}
	pts := make([]SamplePoint, n)
	for i := 0; i < n; i++ {
		y := 2 * y1 * float64(i) / float64(n-1)
		th := math.Atan(y / screenDistance)
		pts[i] = SamplePoint{
			Theta:     th,
			Intensity: p.Intensity(th),
			LineY:     y,
		}
	}
	return pts, nil
}

// SampleThetas 返回 [0, 2θ1] 上 n 个等距角度（不含强度）。
func SampleThetas(theta1 float64, n int) ([]float64, error) {
	if n < 2 {
		return nil, fmt.Errorf("samples must be >= 2 (got %d)", n)
	}
	if theta1 <= 0 {
		return nil, fmt.Errorf("first zero angle must be > 0 (got %g)", theta1)
	}
	out := make([]float64, n)
	for i := range out {
		out[i] = 2 * theta1 * float64(i) / float64(n-1)
	}
	return out, nil
}
