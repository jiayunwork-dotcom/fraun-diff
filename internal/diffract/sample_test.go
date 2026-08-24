package diffract

import (
	"math"
	"testing"
)

func TestSampleThetas(t *testing.T) {
	ths, err := SampleThetas(0.1, 5)
	if err != nil {
		t.Fatalf("SampleThetas returned error: %v", err)
	}
	if len(ths) != 5 {
		t.Fatalf("len(thetas) = %d, want 5", len(ths))
	}
	want := []float64{0, 0.05, 0.1, 0.15, 0.2}
	for i, w := range want {
		if math.Abs(ths[i]-w) > 1e-15 {
			t.Errorf("thetas[%d] = %g, want %g", i, ths[i], w)
		}
	}
}

func TestSampleInvalidCount(t *testing.T) {
	if _, err := SampleThetas(0.1, 1); err == nil {
		t.Error("SampleThetas(n=1) returned nil error, want error")
	}
	if _, err := SampleThetas(0.1, 0); err == nil {
		t.Error("SampleThetas(n=0) returned nil error, want error")
	}
}

func TestSlitSampleEndpoints(t *testing.T) {
	lam, a, l := slitParams()
	p, _ := NewSlitPattern(lam, a, l)
	pts, err := p.Sample(9)
	if err != nil {
		t.Fatalf("Sample returned error: %v", err)
	}
	z := p.FirstZero()
	if len(pts) != 9 {
		t.Fatalf("len(pts) = %d, want 9", len(pts))
	}
	if math.Abs(pts[0].Theta) > 1e-15 {
		t.Errorf("first theta = %g, want 0", pts[0].Theta)
	}
	if math.Abs(pts[len(pts)-1].Theta-2*z.Theta) > 1e-12 {
		t.Errorf("last theta = %g, want 2θ1 = %g", pts[len(pts)-1].Theta, 2*z.Theta)
	}
}

func TestAirySampleErrorWhenNoRing(t *testing.T) {
	p, _ := NewAiryPattern(633e-9, 200e-9, 1.0)
	if _, err := p.Sample(5); err == nil {
		t.Error("Sample without dark ring returned nil error, want error")
	}
}
