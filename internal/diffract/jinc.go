package diffract

import "math"

// Jinc 计算圆孔振幅因子 jinc(x)=2 J1(x)/x，规定 jinc(0)=1。
//
// 圆孔夫琅禾费衍射强度即 I(θ)=jinc²(x)，其中 x=π D sinθ/λ。
// |x|<1e-6 时用泰勒级数 jinc(x)=1−x²/8+x⁴/192+O(x⁶) 求值，
// 避免小自变量下 2J1(x)/x 的相消误差。
func Jinc(x float64) float64 {
	ax := math.Abs(x)
	if ax < 1e-6 {
		x2 := x * x
		return 1 - x2/8 + x2*x2/192
	}
	return 2 * BesselJ1(x) / x
}

// JincSquare 返回 jinc²(x)，即圆孔在相位参数 x 处的归一化强度。
func JincSquare(x float64) float64 {
	j := Jinc(x)
	return j * j
}
