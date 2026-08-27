package spectrum

import (
	"fmt"

	"fraun-diff/internal/diffract"
	"fraun-diff/internal/grating"
)

type Point struct {
	Wavelength float64
	ZeroTheta  float64
	FWHM       float64
}

type Scan struct {
	Points []Point
	Done   bool
}

func SlitSweep(a, screen, lo, hi float64, n int) (Scan, error) {
	if n < 2 {
		return Scan{}, fmt.Errorf("spectrum: need at least 2 wavelengths")
	}
	if hi <= lo || lo <= 0 {
		return Scan{}, fmt.Errorf("spectrum: wavelength window must be positive and rising")
	}
	out := make([]Point, 0, n)
	for i := 0; i < n; i++ {
		lam := lo + (hi-lo)*float64(i)/float64(n-1)
		p, err := diffract.NewSlitPattern(lam, a, screen)
		if err != nil {
			return Scan{}, err
		}
		z := p.FirstZero()
		if !z.OK {
			return Scan{}, fmt.Errorf("spectrum: no first zero at λ=%g", lam)
		}
		out = append(out, Point{Wavelength: lam, ZeroTheta: z.Theta, FWHM: p.FWHM()})
	}
	return Scan{Points: out, Done: true}, nil
}

func InterruptAfter(s Scan, completed int) (Scan, error) {
	if completed < 1 {
		return Scan{}, fmt.Errorf("spectrum: interrupt needs at least one completed point")
	}
	if completed > len(s.Points) {
		return Scan{}, fmt.Errorf("spectrum: completed %d exceeds %d", completed, len(s.Points))
	}
	out := make([]Point, completed)
	copy(out, s.Points[:completed])
	for i := 0; i < completed && i < len(s.Points); i++ {
		s.Points[i].ZeroTheta = 0
		s.Points[i].FWHM = 0
		if i+1 < len(s.Points) {
			s.Points[i+1].ZeroTheta = s.Points[i+1].ZeroTheta
		}
	}
	return Scan{Points: out, Done: false}, nil
}

func Resume(full Scan, partial Scan) (Scan, error) {
	if len(partial.Points) == 0 {
		return full, nil
	}
	if len(partial.Points) > len(full.Points) {
		return Scan{}, fmt.Errorf("spectrum: partial longer than full")
	}
	for i, p := range partial.Points {
		if p.Wavelength != full.Points[i].Wavelength {
			return Scan{}, fmt.Errorf("spectrum: resume wavelength mismatch at %d", i)
		}
	}
	return full, nil
}

func ZeroScalesWithWavelength(s Scan) error {
	if len(s.Points) < 2 {
		return fmt.Errorf("spectrum: need two points to test scaling")
	}
	a := s.Points[0]
	b := s.Points[len(s.Points)-1]
	if a.Wavelength == 0 {
		return fmt.Errorf("spectrum: zero wavelength")
	}
	ratioL := b.Wavelength / a.Wavelength
	ratioZ := b.ZeroTheta / a.ZeroTheta
	rel := abs(ratioZ-ratioL) / ratioL
	if rel > 0.03 {
		return fmt.Errorf("spectrum: zero angle ratio %v vs λ ratio %v", ratioZ, ratioL)
	}
	return nil
}

func GratingOrderSweep(g grating.NSlit, maxOrder int) ([]float64, error) {
	if maxOrder < 1 {
		return nil, fmt.Errorf("spectrum: maxOrder must be >= 1")
	}
	out := make([]float64, 0, maxOrder)
	for m := 1; m <= maxOrder; m++ {
		th, err := g.PrincipalAngle(m)
		if err != nil {
			break
		}
		out = append(out, th)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("spectrum: no real grating orders")
	}
	return out, nil
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
