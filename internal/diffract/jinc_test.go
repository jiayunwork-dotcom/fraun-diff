package diffract

import (
	"math"
	"testing"
)

func TestJincZero(t *testing.T) {
	got := Jinc(0)
	want := 1.0
	if got != want {
		t.Errorf("Jinc(0) = %g, want %g", got, want)
	}
}

func TestJincSmallSeries(t *testing.T) {
	// jinc(x) = 1 - x²/8 + x⁴/192 - ... for small x.
	x := 0.01
	got := Jinc(x)
	want := 1 - x*x/8 + x*x*x*x/192
	if math.Abs(got-want) > 1e-12 {
		t.Errorf("Jinc(0.01) = %g, want %g", got, want)
	}
}

func TestJincFirstZero(t *testing.T) {
	got := Jinc(3.831705970)
	want := 0.0
	if math.Abs(got-want) > 1e-3 {
		t.Errorf("Jinc(3.831705970) = %g, want near %g", got, want)
	}
}

func TestJincEvenSymmetry(t *testing.T) {
	// jinc is even: jinc(-x) = jinc(x).
	x := 15.0
	a := Jinc(x)
	b := Jinc(-x)
	if math.Abs(a-b) > 1e-10 {
		t.Errorf("Jinc(-15) = %g, Jinc(15) = %g, want equal", b, a)
	}
}

func TestJincHalfMaxArgument(t *testing.T) {
	// jinc(1.61634) ≈ 1/√2, so jinc² = 1/2 (Airy half maximum).
	got := Jinc(1.616339822)
	want := 1 / math.Sqrt2
	if math.Abs(got-want) > 1e-4 {
		t.Errorf("Jinc(1.61634) = %g, want %g", got, want)
	}
}
