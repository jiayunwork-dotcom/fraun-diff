package report

import (
	"strings"
	"testing"

	"fraun-diff/internal/model"
)

func slitCase() model.Case {
	return &model.Slit{
		Name:           "HeNe single slit",
		A:              0.0001,
		Wavelength:     633e-9,
		ScreenDistance: 1.0,
	}
}

func apertureCase() model.Case {
	return &model.Aperture{
		Name:           "HeNe circular aperture",
		Diameter:       0.0001,
		Wavelength:     633e-9,
		ScreenDistance: 1.0,
	}
}

func TestBuildSlitReport(t *testing.T) {
	r, err := BuildPattern(slitCase())
	if err != nil {
		t.Fatalf("BuildPattern returned error: %v", err)
	}
	if !r.HasFirstZero {
		t.Error("HasFirstZero = false, want true")
	}
	wantSin := 633e-9 / 0.0001
	if diff := r.FirstZero.SinTheta - wantSin; diff > 1e-15 || diff < -1e-15 {
		t.Errorf("FirstZero.SinTheta = %g, want %g", r.FirstZero.SinTheta, wantSin)
	}
	if !r.FWHMOK {
		t.Error("FWHMOK = false, want true")
	}
	if r.FWHM <= 0 {
		t.Errorf("FWHM = %g, want > 0", r.FWHM)
	}
	if len(r.Samples) != DefaultSamples {
		t.Errorf("len(Samples) = %d, want %d", len(r.Samples), DefaultSamples)
	}
}

func TestBuildApertureReport(t *testing.T) {
	r, err := BuildPattern(apertureCase())
	if err != nil {
		t.Fatalf("BuildPattern returned error: %v", err)
	}
	if !r.HasFirstZero {
		t.Error("HasFirstZero = false, want true")
	}
	wantRay := 1.22 * 633e-9 / 0.0001
	if diff := r.Rayleigh - wantRay; diff > 1e-18 || diff < -1e-18 {
		t.Errorf("Rayleigh = %g, want %g", r.Rayleigh, wantRay)
	}
	if r.Kind != model.KindAperture {
		t.Errorf("Kind = %q, want %q", r.Kind, model.KindAperture)
	}
}

func TestBuildSubWavelengthReport(t *testing.T) {
	c := &model.Slit{A: 200e-9, Wavelength: 633e-9, ScreenDistance: 1.0}
	r, err := BuildPattern(c)
	if err != nil {
		t.Fatalf("BuildPattern returned error: %v", err)
	}
	if r.HasFirstZero {
		t.Error("HasFirstZero = true for λ/a ≥ 1, want false")
	}
	if r.FWHMOK {
		t.Error("FWHMOK = true for λ/a ≥ 1, want false (no real half-maximum angle)")
	}
}

func TestEffectiveSamples(t *testing.T) {
	if got := effectiveSamples(0); got != DefaultSamples {
		t.Errorf("effectiveSamples(0) = %d, want %d", got, DefaultSamples)
	}
	if got := effectiveSamples(17); got != 17 {
		t.Errorf("effectiveSamples(17) = %d, want 17", got)
	}
	if got := effectiveSamples(1); got != DefaultSamples {
		t.Errorf("effectiveSamples(1) = %d, want %d", got, DefaultSamples)
	}
}

func TestSummarySlitContainsNumbers(t *testing.T) {
	r, _ := BuildPattern(slitCase())
	got := r.Summary()
	if !strings.Contains(got, "0.00633") {
		t.Errorf("Summary() = %q, want it to contain the first-zero sine %q", got, "0.00633")
	}
}
