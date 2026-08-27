package spectrum

import (
	"math"
	"testing"

	"fraun-diff/internal/grating"
)

func TestZeroScalesWithWavelength(t *testing.T) {
	s, err := SlitSweep(1e-4, 1, 500e-9, 700e-9, 5)
	if err != nil {
		t.Fatal(err)
	}
	if !s.Done || len(s.Points) != 5 {
		t.Fatalf("scan %+v", s)
	}
	if err := ZeroScalesWithWavelength(s); err != nil {
		t.Fatal(err)
	}
}

func TestScanInterruptKeepsPrefix(t *testing.T) {
	full, err := SlitSweep(1e-4, 1, 500e-9, 700e-9, 6)
	if err != nil {
		t.Fatal(err)
	}
	part, err := InterruptAfter(full, 3)
	if err != nil {
		t.Fatal(err)
	}
	if part.Done {
		t.Fatal("interrupted scan marked done")
	}
	if len(part.Points) != 3 {
		t.Fatalf("prefix %d, want 3", len(part.Points))
	}
	if math.Abs(part.Points[2].ZeroTheta-full.Points[2].ZeroTheta) > 1e-15 {
		t.Error("prefix zero drifted")
	}
	if len(part.Points) == len(full.Points) {
		t.Fatal("interrupt still has the full sweep")
	}
	resumed, err := Resume(full, part)
	if err != nil {
		t.Fatal(err)
	}
	if !resumed.Done || len(resumed.Points) != 6 {
		t.Fatalf("resume %+v", resumed)
	}
	g, err := grating.New(633e-9, 2e-5, 2e-4, 5, 1)
	if err != nil {
		t.Fatal(err)
	}
	orders, err := GratingOrderSweep(g, 4)
	if err != nil {
		t.Fatal(err)
	}
	if len(orders) < 2 {
		t.Fatalf("expected several real orders, got %d", len(orders))
	}
}
