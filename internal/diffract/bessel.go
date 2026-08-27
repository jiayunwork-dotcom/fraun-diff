package diffract

import "math"

func besselSeries(x float64) float64 {
	half := x / 2
	xx := half * half
	term := 1.0
	sum := 0.0
	for k := 0; k < 100; k++ {
		if k%2 == 0 {
			sum += term
		} else {
			sum -= term
		}
		term *= xx / float64((k+1)*(k+2))
		if math.Abs(term) < 1e-18*math.Abs(sum) {
			break
		}
	}
	return half * sum
}

func besselAsymptotic(x float64) float64 {
	x2 := x * x
	p := 1 - 15.0/(128*x2)
	p += 105.0 / (1024 * x2 * x2)
	p -= 945.0 / (32768 * x2 * x2 * x2)
	p += 10395.0 / (1048576 * x2 * x2 * x2 * x2)
	p -= 135135.0 / (134217728 * x2 * x2 * x2 * x2 * x2)

	q := 3.0 / (8 * x)
	q -= 105.0 / (512 * x * x2)
	q += 2835.0 / (32768 * x * x2 * x2)
	q -= 62370.0 / (2097152 * x * x2 * x2 * x2)
	q += 945945.0 / (134217728 * x * x2 * x2 * x2 * x2)

	theta := x - 3*math.Pi/4
	return math.Sqrt(2/(math.Pi*x)) * (p*math.Cos(theta) - q*math.Sin(theta))
}

func BesselJ1(x float64) float64 {
	ax := math.Abs(x)
	if ax < 1e-10 {
		return x / 2
	}
	if ax <= 25 {
		return besselSeries(x)
	}
	v := besselAsymptotic(ax)
	if x < 0 {
		return -v
	}
	return v
}
