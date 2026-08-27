package diffract

import "math"

func Sinc(x float64) float64 {
	if math.Abs(x) < 1e-8 {
		return 1
	}
	return math.Sin(x) / x
}

func SincSquare(x float64) float64 {
	s := Sinc(x)
	return s * s
}
