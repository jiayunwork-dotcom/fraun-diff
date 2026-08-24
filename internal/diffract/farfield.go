package diffract

import "fmt"

// FarFieldDistance 返回夫琅禾费（远场）条件的瑞利距离 size²/λ。
//
// 远场近似成立要求屏距 L 远大于该值。对单缝 size 取缝宽 a，对圆孔
// 取孔径 D。物理直觉：衍射物体横向尺寸越大、波长越短，屏就要离得越
// 远才能进入夫琅禾费区。
func FarFieldDistance(size, wavelength float64) float64 {
	return size * size / wavelength
}

// FarFieldRatio 返回屏距与瑞利距离之比 L/(size²/λ)。
func FarFieldRatio(screenDistance, size, wavelength float64) float64 {
	d := FarFieldDistance(size, wavelength)
	if d == 0 {
		return 0
	}
	return screenDistance / d
}

// FarFieldNote 生成屏距是否满足远场条件的文字说明。
// 约定：L/(size²/λ) ≥ 100 视为充分满足，≥ 10 视为基本满足，
// 否则提示夫琅禾费公式可能不适用。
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

// FraunhoferOK 报告屏距是否达到远场基本要求（L ≥ 10·size²/λ）。
func FraunhoferOK(screenDistance, size, wavelength float64) bool {
	return FarFieldRatio(screenDistance, size, wavelength) >= 10
}
