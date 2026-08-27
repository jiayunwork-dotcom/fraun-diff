package spectrum

import (
	"fmt"
	"math"

	"fraun-diff/internal/diffract"
)

func ZeroShift(a, screen, lam1, lam2 float64) (float64, error) {
	p1, err := diffract.NewSlitPattern(lam1, a, screen)
	if err != nil {
		return 0, err
	}
	p2, err := diffract.NewSlitPattern(lam2, a, screen)
	if err != nil {
		return 0, err
	}
	z1, z2 := p1.FirstZero(), p2.FirstZero()
	if !z1.OK || !z2.OK {
		return 0, fmt.Errorf("spectrum: missing first zero")
	}
	return z2.LineY - z1.LineY, nil
}

func AiryVsSlitZeroRatio(lam, size, screen float64) (float64, error) {
	slit, err := diffract.NewSlitPattern(lam, size, screen)
	if err != nil {
		return 0, err
	}
	air, err := diffract.NewAiryPattern(lam, size, screen)
	if err != nil {
		return 0, err
	}
	zs := slit.FirstZero()
	za := air.FirstDarkRing()
	if !zs.OK || !za.OK {
		return 0, fmt.Errorf("spectrum: missing zeros")
	}
	if zs.Theta == 0 {
		return 0, fmt.Errorf("spectrum: slit zero vanished")
	}
	return za.Theta / zs.Theta, nil
}

func BandwidthFromResolvingPower(lambda, R float64) (float64, error) {
	if lambda <= 0 || R <= 0 {
		return 0, fmt.Errorf("spectrum: λ and R must be > 0")
	}
	return lambda / R, nil
}

func MixIntensity(weights []float64, intensities []float64) (float64, error) {
	if len(weights) == 0 || len(weights) != len(intensities) {
		return 0, fmt.Errorf("spectrum: weights and intensities must match")
	}
	var w, acc float64
	for i, wt := range weights {
		if wt < 0 || intensities[i] < 0 {
			return 0, fmt.Errorf("spectrum: weights and intensities must be >= 0")
		}
		w += wt
		acc += wt * intensities[i]
	}
	if w <= 0 {
		return 0, fmt.Errorf("spectrum: total weight vanished")
	}
	return acc / w, nil
}

func Visibility(imax, imin float64) (float64, error) {
	if imax < 0 || imin < 0 {
		return 0, fmt.Errorf("spectrum: intensities must be >= 0")
	}
	if imax < imin {
		return 0, fmt.Errorf("spectrum: Imax < Imin")
	}
	den := imax + imin
	if den == 0 {
		return 0, nil
	}
	return (imax - imin) / den, nil
}

func CoherenceLength(bandwidth float64) (float64, error) {
	if bandwidth <= 0 {
		return 0, fmt.Errorf("spectrum: bandwidth must be > 0")
	}
	return 1 / bandwidth, nil
}

func PathDiffFringe(d, theta float64) float64 {
	return d * math.Sin(theta)
}
