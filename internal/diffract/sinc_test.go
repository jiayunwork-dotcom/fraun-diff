package diffract

import (
	"math"
	"testing"
)

func TestSincZero(t *testing.T) {
	got := Sinc(0)
	want := 1.0
	if got != want {
		t.Errorf("Sinc(0) = %g, want %g", got, want)
	}
}

func TestSincValues(t *testing.T) {
	cases := []struct {
		name string
		x    float64
		want float64
	}{
		{name: "sinc(pi)", x: math.Pi, want: 0},
		{name: "sinc(-pi)", x: -math.Pi, want: 0},
		{name: "sinc(pi/2)", x: math.Pi / 2, want: 2 / math.Pi},
		{name: "sinc(2pi)", x: 2 * math.Pi, want: 0},
	}
	for _, c := range cases {
		got := Sinc(c.x)
		if math.Abs(got-c.want) > 1e-12 {
			t.Errorf("Sinc(%s) = %g, want %g", c.name, got, c.want)
		}
	}
}

func TestSincSquareHalfMax(t *testing.T) {
	// sinc²(1.391557) = 0.5 is the half-maximum level used by FWHM.
	got := SincSquare(1.3915570)
	want := 0.5
	if math.Abs(got-want) > 1e-4 {
		t.Errorf("SincSquare(1.391557) = %g, want %g", got, want)
	}
}

func TestSincTinyArgument(t *testing.T) {
	// |x| < 1e-8 is short-circuited to exactly 1.
	got := Sinc(1e-9)
	want := 1.0
	if got != want {
		t.Errorf("Sinc(1e-9) = %g, want %g", got, want)
	}
}
