package grating

import (
	"fmt"
	"math"

	"fraun-diff/internal/diffract"
)

type NSlit struct {
	Wavelength     float64
	A              float64
	D              float64
	N              int
	ScreenDistance float64
}

func New(wavelength, a, d float64, n int, screen float64) (NSlit, error) {
	if wavelength <= 0 || a <= 0 || d <= 0 || screen <= 0 {
		return NSlit{}, fmt.Errorf("grating: wavelength, a, d and screen must be > 0")
	}
	if n < 2 {
		return NSlit{}, fmt.Errorf("grating: need at least 2 slits")
	}
	if d < a {
		return NSlit{}, fmt.Errorf("grating: period d must be >= slit width a")
	}
	return NSlit{Wavelength: wavelength, A: a, D: d, N: n, ScreenDistance: screen}, nil
}

func (g NSlit) Beta(theta float64) float64 {
	return math.Pi * g.A * math.Sin(theta) / g.Wavelength
}

func (g NSlit) Delta(theta float64) float64 {
	return math.Pi * g.D * math.Sin(theta) / g.Wavelength
}

func (g NSlit) Envelope(theta float64) float64 {
	return diffract.SincSquare(g.Beta(theta))
}

func (g NSlit) Interference(theta float64) float64 {
	delta := g.Delta(theta)
	if math.Abs(math.Sin(delta)) < 1e-12 {
		return 1
	}
	s := math.Sin(float64(g.N)*delta) / (float64(g.N) * math.Sin(delta))
	return s * s
}

func (g NSlit) Intensity(theta float64) float64 {
	return g.Envelope(theta) * g.Interference(theta)
}

func (g NSlit) PrincipalSin(order int) (float64, error) {
	if order < 0 {
		return 0, fmt.Errorf("grating: order must be >= 0")
	}
	s := float64(order) * g.Wavelength / g.D
	if s >= 1 {
		return 0, fmt.Errorf("grating: order %d not real", order)
	}
	return s, nil
}

func (g NSlit) PrincipalAngle(order int) (float64, error) {
	s, err := g.PrincipalSin(order)
	if err != nil {
		return 0, err
	}
	return math.Asin(s), nil
}

func (g NSlit) SecondaryCountBetweenPrincipals() int {
	return g.N - 2
}

func (g NSlit) MinimaBetweenPrincipals() int {
	return g.N - 1
}

func (g NSlit) LineY(theta float64) float64 {
	return g.ScreenDistance * math.Tan(theta)
}

func (g NSlit) ResolvingPower(order int) (float64, error) {
	if order < 1 {
		return 0, fmt.Errorf("grating: resolving power needs order >= 1")
	}
	return float64(g.N * order), nil
}

func (g NSlit) MissingOrder(k int) (bool, error) {
	if k < 1 {
		return false, fmt.Errorf("grating: missing-order index must be >= 1")
	}
	ratio := g.D / g.A
	approx := float64(k) * ratio
	nearest := math.Round(approx)
	return math.Abs(approx-nearest) < 1e-6, nil
}
