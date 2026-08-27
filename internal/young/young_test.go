package young

import (
	"math"
	"testing"
)

func TestCenterIsUnityAndEnvelopeBoundsFringes(t *testing.T) {
	p, err := New(633e-9, 1e-4, 4e-4, 1)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(p.Intensity(0)-1) > 1e-12 {
		t.Fatalf("I(0)=%g", p.Intensity(0))
	}
	th, err := p.FirstDark()
	if err != nil {
		t.Fatal(err)
	}
	if p.Intensity(th) > 1e-8 {
		t.Fatalf("first dark fringe should be dark, got %g", p.Intensity(th))
	}
	ratio, err := p.FringesUnderEnvelope()
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(ratio-4) > 1e-4 {
		t.Fatalf("d/a should set fringe count ~4, got %g", ratio)
	}
}

func TestDoublingSeparationHalvesFringeAngle(t *testing.T) {
	p1, err := New(633e-9, 1e-4, 4e-4, 1)
	if err != nil {
		t.Fatal(err)
	}
	p2, err := New(633e-9, 1e-4, 8e-4, 1)
	if err != nil {
		t.Fatal(err)
	}
	a, err := p1.FringeSpacing()
	if err != nil {
		t.Fatal(err)
	}
	b, err := p2.FringeSpacing()
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(p1.FringeSin()/p2.FringeSin()-2) > 1e-12 {
		t.Fatalf("sin spacing should halve with 2d")
	}
	if math.Abs(b/a-0.5) > 1e-4 {
		t.Fatalf("spacing ratio %g", b/a)
	}
}

func TestRejectsDSmallerThanA(t *testing.T) {
	if _, err := New(633e-9, 2e-4, 1e-4, 1); err == nil {
		t.Fatal("expected error")
	}
}
