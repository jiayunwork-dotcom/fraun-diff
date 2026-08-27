package rect

import (
	"math"
	"testing"
)

func TestSeparableAndWiderSlitNarrowerLobe(t *testing.T) {
	p, err := New(633e-9, 2e-4, 1e-4, 1)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(p.Intensity(0, 0)-1) > 1e-12 {
		t.Fatal("center")
	}
	if !p.Separable(0.001, 0.002) {
		t.Fatal("I(x,y) should factor")
	}
	zx, err := p.ZeroX()
	if err != nil {
		t.Fatal(err)
	}
	zy, err := p.ZeroY()
	if err != nil {
		t.Fatal(err)
	}
	if !(zx < zy) {
		t.Fatalf("wider ax should give smaller θx zero: %g vs %g", zx, zy)
	}
	if math.Abs(p.Aspect()-2) > 1e-12 {
		t.Fatalf("aspect %g", p.Aspect())
	}
}

func TestAxisSampleHitsZero(t *testing.T) {
	p, err := New(633e-9, 1e-4, 1e-4, 1)
	if err != nil {
		t.Fatal(err)
	}
	xs, err := p.AxisX(5)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(xs[len(xs)-1]) > 1e-9 {
		t.Fatalf("last x sample should be envelope zero, got %g", xs[len(xs)-1])
	}
}
