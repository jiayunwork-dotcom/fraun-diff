package diffract

import (
	"math"
	"testing"
)

// slitParams returns the common parameters of a HeNe single-slit case.
func slitParams() (wavelength, a, screen float64) {
	return 633e-9, 0.0001, 1.0
}

func TestSlitFirstZeroFormula(t *testing.T) {
	lam, a, l := slitParams()
	p, err := NewSlitPattern(lam, a, l)
	if err != nil {
		t.Fatalf("NewSlitPattern returned error: %v", err)
	}
	z := p.FirstZero()
	if !z.OK {
		t.Fatal("FirstZero().OK = false, want true")
	}
	wantSin := lam / a
	if math.Abs(z.SinTheta-wantSin) > 1e-15 {
		t.Errorf("FirstZero().SinTheta = %g, want λ/a = %g", z.SinTheta, wantSin)
	}
	wantTheta := math.Asin(wantSin)
	if math.Abs(z.Theta-wantTheta) > 1e-15 {
		t.Errorf("FirstZero().Theta = %g, want %g", z.Theta, wantTheta)
	}
}

func TestSlitIntensityAtCenter(t *testing.T) {
	lam, a, l := slitParams()
	p, _ := NewSlitPattern(lam, a, l)
	got := p.Intensity(0)
	want := 1.0
	if got != want {
		t.Errorf("I(0) = %g, want %g", got, want)
	}
}

func TestSlitIntensityAtFirstZero(t *testing.T) {
	lam, a, l := slitParams()
	p, _ := NewSlitPattern(lam, a, l)
	z := p.FirstZero()
	got := p.Intensity(z.Theta)
	if got > 1e-6 {
		t.Errorf("I(θ1) = %g, want near 0", got)
	}
}

func TestSlitIntensityFormula(t *testing.T) {
	// I(θ) must equal sinc²(β) with β = π a sinθ/λ.
	lam, a, l := slitParams()
	p, _ := NewSlitPattern(lam, a, l)
	theta := 0.003
	beta := math.Pi * a * math.Sin(theta) / lam
	want := SincSquare(beta)
	got := p.Intensity(theta)
	if math.Abs(got-want) > 1e-15 {
		t.Errorf("I(θ) = %g, want sinc²(β) = %g", got, want)
	}
}

func TestSlitDoublingWidth(t *testing.T) {
	lam, _, l := slitParams()
	base, _ := NewSlitPattern(lam, 0.0001, l)
	doubled, _ := NewSlitPattern(lam, 0.0002, l)
	bz := base.FirstZero()
	dz := doubled.FirstZero()
	got := bz.Theta / dz.Theta
	want := 2.0
	if math.Abs(got-want) > 0.01 {
		t.Errorf("θ1(a)/θ1(2a) = %g, want near %g", got, want)
	}
}

func TestSlitDoublingWavelength(t *testing.T) {
	lam, a, l := slitParams()
	base, _ := NewSlitPattern(lam, a, l)
	doubled, _ := NewSlitPattern(2*lam, a, l)
	bz := base.FirstZero()
	dz := doubled.FirstZero()
	got := dz.Theta / bz.Theta
	want := 2.0
	if math.Abs(got-want) > 0.01 {
		t.Errorf("θ1(2λ)/θ1(λ) = %g, want near %g", got, want)
	}
}

func TestSlitScreenDistanceScaling(t *testing.T) {
	lam, a, _ := slitParams()
	base, _ := NewSlitPattern(lam, a, 1.0)
	far, _ := NewSlitPattern(lam, a, 2.0)
	bz := base.FirstZero()
	fz := far.FirstZero()

	// Line size doubles.
	if math.Abs(fz.LineY/bz.LineY-2.0) > 1e-9 {
		t.Errorf("y1(2L)/y1(L) = %g, want 2", fz.LineY/bz.LineY)
	}
	// Angular width is unchanged.
	if fz.Theta != bz.Theta {
		t.Errorf("θ1(2L) = %g, θ1(L) = %g, want equal", fz.Theta, bz.Theta)
	}
}

func TestSlitSubWavelengthNoFirstZero(t *testing.T) {
	// λ/a ≥ 1 means asin(λ/a) has no real solution.
	lam, l := 633e-9, 1.0
	a := 200e-9
	p, err := NewSlitPattern(lam, a, l)
	if err != nil {
		t.Fatalf("NewSlitPattern returned error: %v", err)
	}
	z := p.FirstZero()
	if z.OK {
		t.Fatal("FirstZero().OK = true for λ/a ≥ 1, want false")
	}
	if !math.IsInf(p.HalfWidth(), 1) {
		t.Errorf("HalfWidth() = %g, want +Inf", p.HalfWidth())
	}
}

func TestSlitFWHM(t *testing.T) {
	lam, a, l := slitParams()
	p, _ := NewSlitPattern(lam, a, l)
	fwhm := p.FWHM()
	if fwhm <= 0 {
		t.Fatalf("FWHM() = %g, want > 0", fwhm)
	}
	// Half-maximum points: I(θ)=0.5 at θ=FWHM/2.
	half := fwhm / 2
	got := p.Intensity(half)
	want := 0.5
	if math.Abs(got-want) > 1e-4 {
		t.Errorf("I(FWHM/2) = %g, want %g", got, want)
	}
}

func TestSlitPatternValidation(t *testing.T) {
	if _, err := NewSlitPattern(633e-9, 0, 1.0); err == nil {
		t.Error("NewSlitPattern(a=0) returned nil error, want error")
	}
	if _, err := NewSlitPattern(-1, 0.0001, 1.0); err == nil {
		t.Error("NewSlitPattern(negative wavelength) returned nil error, want error")
	}
	if _, err := NewSlitPattern(633e-9, 0.0001, 0); err == nil {
		t.Error("NewSlitPattern(screen 0) returned nil error, want error")
	}
}
