package young

import (
	"fmt"
	"math"
)

func Contrast(imax, imin float64) (float64, error) {
	if imax < 0 || imin < 0 {
		return 0, fmt.Errorf("young: intensities must be >= 0")
	}
	if imax < imin {
		return 0, fmt.Errorf("young: Imax < Imin")
	}
	den := imax + imin
	if den == 0 {
		return 0, nil
	}
	return (imax - imin) / den, nil
}

func EnvelopeBoundsFringe(p Pair, theta float64) bool {
	env := p.Envelope(theta)
	fr := p.Fringe(theta)
	I := p.Intensity(theta)
	if env < 0 || fr < 0 {
		return false
	}
	return I <= env+1e-12
}

func PathDifference(d, theta float64) float64 {
	return d * math.Sin(theta)
}

func OrderAt(d, wavelength, theta float64) (float64, error) {
	if d <= 0 || wavelength <= 0 {
		return 0, fmt.Errorf("young: d and λ must be > 0")
	}
	return PathDifference(d, theta) / wavelength, nil
}

func TemporalVisibility(delta, coherence float64) (float64, error) {
	if coherence <= 0 {
		return 0, fmt.Errorf("young: coherence length must be > 0")
	}
	x := math.Abs(delta) / coherence
	if x >= 1 {
		return 0, nil
	}
	return 1 - x, nil
}

func SpatialVisibility(sourceWidth, fringePeriod float64) (float64, error) {
	if fringePeriod <= 0 {
		return 0, fmt.Errorf("young: fringe period must be > 0")
	}
	if sourceWidth < 0 {
		return 0, fmt.Errorf("young: source width must be >= 0")
	}
	s := math.Pi * sourceWidth / fringePeriod
	if math.Abs(s) < 1e-12 {
		return 1, nil
	}
	return math.Abs(math.Sin(s) / s), nil
}

func EqualAmplitudeVisibility() float64 {
	return 1
}

func UnequalAmplitudeVisibility(i1, i2 float64) (float64, error) {
	if i1 < 0 || i2 < 0 {
		return 0, fmt.Errorf("young: amplitudes must be >= 0")
	}
	if i1 == 0 && i2 == 0 {
		return 0, nil
	}
	return 2 * math.Sqrt(i1*i2) / (i1 + i2), nil
}

func CenterBright(p Pair) bool {
	return p.Intensity(0) > 0.99
}

func DarkWhenHalfPeriod(p Pair) (bool, error) {
	th, err := p.FirstDark()
	if err != nil {
		return false, err
	}
	return p.Fringe(th) < 1e-10, nil
}
