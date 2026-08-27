package grating

import (
	"fmt"
	"math"
)

func BlazeAngle(order int, wavelength, d float64) (float64, error) {
	if order < 1 || wavelength <= 0 || d <= 0 {
		return 0, fmt.Errorf("grating: blaze needs order>=1 and λ,d > 0")
	}
	s := float64(order) * wavelength / (2 * d)
	if s >= 1 {
		return 0, fmt.Errorf("grating: blaze angle not real")
	}
	return math.Asin(s), nil
}

func LittrowWavelength(order int, d, blaze float64) (float64, error) {
	if order < 1 || d <= 0 {
		return 0, fmt.Errorf("grating: Littrow needs order>=1 and d>0")
	}
	if blaze <= 0 || blaze >= math.Pi/2 {
		return 0, fmt.Errorf("grating: blaze angle must be in (0, pi/2)")
	}
	return 2 * d * math.Sin(blaze) / float64(order), nil
}

func Dispersion(order int, d, theta float64) (float64, error) {
	if order < 1 || d <= 0 {
		return 0, fmt.Errorf("grating: dispersion needs order>=1 and d>0")
	}
	c := math.Cos(theta)
	if c <= 0 {
		return 0, fmt.Errorf("grating: cosine vanished at θ=%v", theta)
	}
	return float64(order) / (d * c), nil
}

func FreeSpectralRange(order int, wavelength float64) (float64, error) {
	if order < 1 || wavelength <= 0 {
		return 0, fmt.Errorf("grating: FSR needs order>=1 and λ>0")
	}
	return wavelength / float64(order), nil
}

func OverlapOrders(lambda, d float64, m1, m2 int) (bool, error) {
	if lambda <= 0 || d <= 0 || m1 < 1 || m2 < 1 {
		return false, fmt.Errorf("grating: overlap args invalid")
	}
	s1 := float64(m1) * lambda / d
	s2 := float64(m2) * lambda / d
	if s1 >= 1 || s2 >= 1 {
		return false, nil
	}
	return math.Abs(s1-s2) < 1e-12, nil
}

func GrooveDensity(d float64) (float64, error) {
	if d <= 0 {
		return 0, fmt.Errorf("grating: period must be > 0")
	}
	return 1 / d, nil
}

func PeriodFromDensity(linesPerM float64) (float64, error) {
	if linesPerM <= 0 {
		return 0, fmt.Errorf("grating: density must be > 0")
	}
	return 1 / linesPerM, nil
}
