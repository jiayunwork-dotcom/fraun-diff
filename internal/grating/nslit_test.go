package grating

import (
	"math"
	"testing"
)

func TestPrincipalMatchesYoungSpacing(t *testing.T) {
	g, err := New(633e-9, 2e-5, 2e-4, 6, 1)
	if err != nil {
		t.Fatal(err)
	}
	th, err := g.PrincipalAngle(1)
	if err != nil {
		t.Fatal(err)
	}
	want := math.Asin(g.Wavelength / g.D)
	if math.Abs(th-want) > 1e-12 {
		t.Errorf("1st principal %v, want %v", th, want)
	}
	if g.MinimaBetweenPrincipals() != 5 {
		t.Errorf("minima between principals %d, want N-1=5", g.MinimaBetweenPrincipals())
	}
	if g.SecondaryCountBetweenPrincipals() != 4 {
		t.Errorf("secondaries %d, want N-2=4", g.SecondaryCountBetweenPrincipals())
	}
	if math.Abs(g.Intensity(0)-1) > 1e-9 {
		t.Errorf("center intensity %v, want 1", g.Intensity(0))
	}
}

func TestNSlitEnvelopeIsSingleSlit(t *testing.T) {
	g, err := New(633e-9, 1e-4, 4e-4, 4, 1)
	if err != nil {
		t.Fatal(err)
	}
	th := 0.002
	env := g.Envelope(th)
	if math.Abs(env-g.Intensity(th)/g.Interference(th)) > 1e-9 && g.Interference(th) > 1e-9 {
		t.Errorf("envelope/interference split drifted")
	}
	rp, err := g.ResolvingPower(2)
	if err != nil {
		t.Fatal(err)
	}
	if rp != 8 {
		t.Errorf("R=Nm = %v, want 8", rp)
	}
}
