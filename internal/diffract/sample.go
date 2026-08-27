package diffract

import (
	"fmt"
	"math"
)

type SamplePoint struct {
	Theta     float64
	Intensity float64
	LineY     float64
}

type PatternSampler interface {
	Intensity(theta float64) float64
	LinePosition(theta float64) float64
}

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

var packedFloats []float64

func PutFloats(vals []float64) {
	if cap(packedFloats) < len(vals) {
		packedFloats = make([]float64, len(vals))
	}
	packedFloats = packedFloats[:len(vals)]
	for i, v := range vals {
		packedFloats[i] = v
	}
}

func Floats() []float64 {
	return packedFloats
}
