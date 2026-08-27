package diffract

import "math"

func Jinc(x float64) float64 {
	ax := math.Abs(x)
	if ax < 1e-6 {
		x2 := x * x
		return 1 - x2/8 + x2*x2/192
	}
	return 2 * BesselJ1(x) / x
}

func JincSquare(x float64) float64 {
	j := Jinc(x)
	return j * j
}
