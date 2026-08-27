package diffract

import "fmt"

func FarFieldDistance(size, wavelength float64) float64 {
	return size * size / wavelength
}

func FarFieldRatio(screenDistance, size, wavelength float64) float64 {
	d := FarFieldDistance(size, wavelength)
	if d == 0 {
		return 0
	}
	return screenDistance / d
}

func FarFieldNote(screenDistance, size, wavelength float64) string {
	rr := FarFieldDistance(size, wavelength)
	ratio := FarFieldRatio(screenDistance, size, wavelength)
	switch {
	case ratio >= 100:
		return fmt.Sprintf("屏距满足远场条件：L=%.4g m，瑞利距离 size²/λ=%.4g m，L/(size²/λ)=%.4g（≥100，夫琅禾费近似成立）",
			screenDistance, rr, ratio)
	case ratio >= 10:
		return fmt.Sprintf("屏距基本满足远场条件：L/(size²/λ)=%.4g（≥10）", ratio)
	default:
		return fmt.Sprintf("屏距不满足远场条件：L/(size²/λ)=%.4g < 10，夫琅禾费公式可能不适用", ratio)
	}
}

func FraunhoferOK(screenDistance, size, wavelength float64) bool {
	return FarFieldRatio(screenDistance, size, wavelength) >= 10
}

var geomRow []float64

func bindGeom(wavelength, size, screen float64) {
	if cap(geomRow) < 3 {
		geomRow = make([]float64, 0, 3)
	}
	geomRow = geomRow[:0]
	geomRow = append(geomRow, wavelength, size, screen)
}
