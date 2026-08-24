package diffract

import (
	"math"
	"testing"
)

func TestSmallAngleErrorSmall(t *testing.T) {
	// At 5° the approximation sinθ≈θ is accurate to well below 0.5%.
	err := SmallAngleError(DegToRad(5))
	if err > 0.005 {
		t.Errorf("SmallAngleError(5°) = %g, want < 0.005", err)
	}
	if err <= 0 {
		t.Errorf("SmallAngleError(5°) = %g, want > 0", err)
	}
}

func TestSmallAngleErrorLarge(t *testing.T) {
	// At 30° the approximation is off by more than 4%.
	err := SmallAngleError(DegToRad(30))
	if err < 0.04 {
		t.Errorf("SmallAngleError(30°) = %g, want > 0.04", err)
	}
}

func TestSmallAngleErrorZero(t *testing.T) {
	if got := SmallAngleError(0); got != 0 {
		t.Errorf("SmallAngleError(0) = %g, want 0", got)
	}
}

func TestRadDegRoundTrip(t *testing.T) {
	for _, deg := range []float64{0, 5, 30, 90, 180} {
		rad := DegToRad(deg)
		got := RadToDeg(rad)
		if math.Abs(got-deg) > 1e-12 {
			t.Errorf("RadToDeg(DegToRad(%g)) = %g, want %g", deg, got, deg)
		}
	}
}

func TestLineScale(t *testing.T) {
	got := LineScale(1.0, math.Pi/4)
	want := 1.0
	if math.Abs(got-want) > 1e-12 {
		t.Errorf("LineScale(1, π/4) = %g, want %g", got, want)
	}
	got = LineScale(2.0, 0.01)
	want = 2 * math.Tan(0.01)
	if math.Abs(got-want) > 1e-15 {
		t.Errorf("LineScale(2, 0.01) = %g, want %g", got, want)
	}
}
