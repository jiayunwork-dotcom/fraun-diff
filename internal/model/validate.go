package model

func CheckPositive(what string, v float64) error {
	if v <= 0 {
		return Invalidf("%s must be > 0 (got %g)", what, v)
	}
	return nil
}

func CheckWavelength(w float64) error {
	if w <= 0 {
		return Invalidf("wavelength must be > 0 (got %g)", w)
	}
	return nil
}

func CheckScreenDistance(l float64) error {
	if l <= 0 {
		return Invalidf("screen distance must be > 0 (got %g)", l)
	}
	return nil
}

func CheckSamples(n int) error {
	if n < 0 {
		return Invalidf("samples must be >= 0 (got %d)", n)
	}
	if n == 1 {
		return Invalidf("samples must be 0 or >= 2 (got %d)", n)
	}
	return nil
}
