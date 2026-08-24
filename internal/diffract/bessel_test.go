package diffract

import (
	"math"
	"testing"
)

func TestBesselJ1KnownValues(t *testing.T) {
	cases := []struct {
		name string
		x    float64
		want float64
	}{
		{name: "J1(0)", x: 0, want: 0},
		{name: "J1(1.8)", x: 1.8, want: 0.58151695},
		{name: "J1(2.4)", x: 2.4, want: 0.52018527},
		{name: "J1(10)", x: 10, want: 0.04347275},
	}
	for _, c := range cases {
		got := BesselJ1(c.x)
		if math.Abs(got-c.want) > 1e-4 {
			t.Errorf("%s = %g, want %g", c.name, got, c.want)
		}
	}
}

func TestBesselJ1FirstZero(t *testing.T) {
	got := BesselJ1(3.831705970)
	want := 0.0
	if math.Abs(got-want) > 1e-3 {
		t.Errorf("J1(3.831705970) = %g, want near %g", got, want)
	}
}

func TestBesselJ1Symmetry(t *testing.T) {
	// J1 is odd: J1(-x) = -J1(x), including the asymptotic branch at x>12.
	x := 25.0
	pos := BesselJ1(x)
	neg := BesselJ1(-x)
	if math.Abs(neg+pos) > 1e-10 {
		t.Errorf("J1(-25) = %g, want %g (odd symmetry)", neg, -pos)
	}
}

func TestBesselJ1LargeArgument(t *testing.T) {
	got := BesselJ1(25.0)
	want := -0.123024
	if math.Abs(got-want) > 5e-3 {
		t.Errorf("J1(25) = %g, want near %g", got, want)
	}
}

func TestBesselSeriesConsistency(t *testing.T) {
	// At x=25 the power series and the asymptotic expansion are both
	// accurate (series ~2e-7, asymptotic ~1e-15); they must agree well
	// inside test tolerance.
	series := besselSeries(25)
	asym := besselAsymptotic(25)
	if math.Abs(series-asym) > 1e-4 {
		t.Errorf("series(25) = %g, asymptotic(25) = %g, differ by %g", series, asym, series-asym)
	}
}
