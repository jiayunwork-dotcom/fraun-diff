// Package diffract 实现夫琅禾费衍射的数值内核：单缝 sinc² 图样、
// 圆孔 Airy（jinc²）图样、第一零点/暗环、瑞利分辨角与屏上几何。
//
// 本包只依赖标准库数学函数，输入输出均以弧度与米为单位。
package diffract

import "math"

// Sinc 计算归一化辛格函数 sinc(x)=sin(x)/x，规定 sinc(0)=1。
//
// 单缝夫琅禾费衍射强度即 I(θ)=sinc²(β)，其中 β=π a sinθ/λ。
// |x|<1e-8 时 sin(x)/x 与 1 的差别低于双精度分辨率，直接返回 1，
// 避免小自变量下相除放大舍入噪声。
//
// 注意 sinc 在 x=nπ（n≠0）处为 0，这些点对应单缝强度公式中的
// 各级暗纹；第一零点 sinθ1=λ/a 恰好使 β=π。
func Sinc(x float64) float64 {
	if math.Abs(x) < 1e-8 {
		return 1
	}
	return math.Sin(x) / x
}

// SincSquare 返回 sinc²(x)，即单缝在相位差 x 处的归一化强度。
func SincSquare(x float64) float64 {
	s := Sinc(x)
	return s * s
}
