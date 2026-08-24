package diffract

import (
	"math"
	"testing"
)

func apertureParams() (wavelength, diameter, screen float64) {
	return 633e-9, 0.0001, 1.0
}

func TestAiryFirstDarkRing(t *testing.T) {
	lam, d, l := apertureParams()
	p, err := NewAiryPattern(lam, d, l)
	if err != nil {
		t.Fatalf("NewAiryPattern returned error: %v", err)
	}
	z := p.FirstDarkRing()
	if !z.OK {
		t.Fatal("FirstDarkRing().OK = false, want true")
	}
	// sinθ1 = (3.831706/π)·λ/D ≈ 1.22·λ/D.
	wantRayleigh := 1.22 * lam / d
	if math.Abs(z.SinTheta-wantRayleigh)/wantRayleigh > 0.001 {
		t.Errorf("sinθ1 = %g, want near 1.22λ/D = %g (rel diff %g)",
			z.SinTheta, wantRayleigh, math.Abs(z.SinTheta-wantRayleigh)/wantRayleigh)
	}
}

func TestAiryIntensityCenter(t *testing.T) {
	lam, d, l := apertureParams()
	p, _ := NewAiryPattern(lam, d, l)
	got := p.Intensity(0)
	want := 1.0
	if got != want {
		t.Errorf("I(0) = %g, want %g", got, want)
	}
}

func TestAiryIntensityAtDarkRing(t *testing.T) {
	lam, d, l := apertureParams()
	p, _ := NewAiryPattern(lam, d, l)
	z := p.FirstDarkRing()
	got := p.Intensity(z.Theta)
	if got > 1e-4 {
		t.Errorf("I(θ1) = %g, want near 0", got)
	}
}

func TestAiryDarkRingNotSlitFormula(t *testing.T) {
	// The aperture pattern must use jinc², not the single-slit sinc².
	// At the first dark ring, the Airy intensity is ~0 while the sinc
	// formula evaluated there is clearly nonzero.
	lam, d, l := apertureParams()
	air, _ := NewAiryPattern(lam, d, l)
	slit, _ := NewSlitPattern(lam, d, l)
	z := air.FirstDarkRing()
	airyAt := air.Intensity(z.Theta)
	slitAt := slit.Intensity(z.Theta)
	if airyAt > 0.001 {
		t.Errorf("Airy I(θ1) = %g, want near 0", airyAt)
	}
	if slitAt < 0.02 {
		t.Errorf("sinc²(β) at θ1 = %g, want clearly nonzero (>0.02)", slitAt)
	}
}

func TestRayleighResolution(t *testing.T) {
	lam, d, _ := apertureParams()
	p, _ := NewAiryPattern(lam, d, 1.0)
	got := p.RayleighResolution()
	want := 1.22 * lam / d
	if math.Abs(got-want) > 1e-18 {
		t.Errorf("RayleighResolution() = %g, want 1.22λ/D = %g", got, want)
	}
}

func TestAirySubWavelengthNoDarkRing(t *testing.T) {
	lam, l := 633e-9, 1.0
	d := 200e-9
	p, err := NewAiryPattern(lam, d, l)
	if err != nil {
		t.Fatalf("NewAiryPattern returned error: %v", err)
	}
	z := p.FirstDarkRing()
	if z.OK {
		t.Fatal("FirstDarkRing().OK = true when 1.22λ/D ≥ 1, want false")
	}
}

func TestAiryFWHM(t *testing.T) {
	lam, d, l := apertureParams()
	p, _ := NewAiryPattern(lam, d, l)
	fwhm := p.FWHM()
	if fwhm <= 0 {
		t.Fatalf("FWHM() = %g, want > 0", fwhm)
	}
	got := p.Intensity(fwhm / 2)
	want := 0.5
	if math.Abs(got-want) > 1e-4 {
		t.Errorf("I(FWHM/2) = %g, want %g", got, want)
	}
}

func TestAiryPatternValidation(t *testing.T) {
	if _, err := NewAiryPattern(633e-9, 0, 1.0); err == nil {
		t.Error("NewAiryPattern(D=0) returned nil error, want error")
	}
	if _, err := NewAiryPattern(633e-9, 0.0001, -1); err == nil {
		t.Error("NewAiryPattern(negative screen) returned nil error, want error")
	}
}
