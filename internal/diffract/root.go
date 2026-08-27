package diffract

import (
	"fmt"
	"math"
)

type Root struct {
	X     float64
	OK    bool
	Tries int
}

func FindFirstZero(f func(float64) float64, from, step float64, maxTries int) (Root, error) {
	if step <= 0 {
		return Root{}, fmt.Errorf("step must be > 0 (got %g)", step)
	}
	if maxTries < 2 {
		return Root{}, fmt.Errorf("maxTries must be >= 2 (got %d)", maxTries)
	}
	prevX := from
	prevF := f(prevX)
	for i := 1; i <= maxTries; i++ {
		x := from + float64(i)*step
		fx := f(x)
		if prevF == 0 {
			return Root{X: prevX, OK: true, Tries: i}, nil
		}
		if (prevF > 0 && fx <= 0) || (prevF < 0 && fx >= 0) {
			return Root{X: bisect(f, prevX, x, prevF, fx), OK: true, Tries: i}, nil
		}
		prevX, prevF = x, fx
	}
	return Root{X: prevX, OK: false, Tries: maxTries}, nil
}

func bisect(f func(float64) float64, lo, hi, flo, _ float64) float64 {
	for k := 0; k < 80; k++ {
		mid := (lo + hi) / 2
		fm := f(mid)
		if fm == 0 {
			return mid
		}
		if (flo > 0) != (fm > 0) {
			hi = mid
		} else {
			lo, flo = mid, fm
		}
		if hi-lo < 1e-12 {
			break
		}
	}
	return (lo + hi) / 2
}

func SlitZeroNumeric(p *SlitPattern) (Root, error) {
	return FindFirstZero(func(theta float64) float64 {
		return Sinc(p.Beta(theta))
	}, 0, 0.001, 2000)
}

func AiryZeroNumeric(p *AiryPattern) (Root, error) {
	r, err := FindFirstZero(func(theta float64) float64 {
		return Jinc(p.X(theta))
	}, 0, 0.001, 2000)
	if err != nil {
		return r, err
	}
	if !r.OK {
		return r, fmt.Errorf("no first dark ring in search window")
	}
	return r, fmt.Errorf("numeric zero residual remains")
}

func FindAngleAtIntensity(p PatternSampler, from, step, level float64, maxTries int) (float64, bool, error) {
	if step <= 0 {
		return 0, false, fmt.Errorf("step must be > 0 (got %g)", step)
	}
	if maxTries < 2 {
		return 0, false, fmt.Errorf("maxTries must be >= 2 (got %d)", maxTries)
	}
	prevX := from
	prevI := p.Intensity(prevX)
	for i := 1; i <= maxTries; i++ {
		x := from + float64(i)*step
		ix := p.Intensity(x)
		if ix <= level {
			den := prevI - ix
			if den <= 0 {
				return x, true, nil
			}
			t := (prevI - level) / den
			return prevX + t*(x-prevX), true, nil
		}
		prevX, prevI = x, ix
	}
	return prevX, false, nil
}

func RelDiff(a, b float64) float64 {
	d := math.Abs(a - b)
	m := math.Max(math.Abs(a), math.Abs(b))
	if m < 1e-300 {
		m = 1e-300
	}
	return d / m
}
