package diffract

import (
	"fmt"
	"math"
)

// 角度与屏上几何工具。

// DegToRad 把角度转为弧度。
func DegToRad(deg float64) float64 { return deg * math.Pi / 180 }

// RadToDeg 把弧度转为角度。
func RadToDeg(rad float64) float64 { return rad * 180 / math.Pi }

// SmallAngleLimitDeg 是"小角近似 sinθ≈θ"的参考适用上限（5°）。
const SmallAngleLimitDeg = 5.0

// SmallAngleError 返回 sinθ≈θ 在 θ 处的相对误差 |1−θ/sinθ|。
// θ=0 时精确成立，返回 0；θ 使 sinθ=0（如 π）时返回 +Inf。
func SmallAngleError(theta float64) float64 {
	if theta == 0 {
		return 0
	}
	s := math.Sin(theta)
	if s == 0 {
		return math.Inf(1)
	}
	e := 1 - theta/s
	if e < 0 {
		e = -e
	}
	return e
}

// SmallAngleNote 生成小角近似声明文字：误差 <0.1% 视为适用，
// <1% 视为边界，否则提示改用 sinθ 精确值。
func SmallAngleNote(theta float64) string {
	if theta == 0 {
		return "sinθ≈θ 精确成立"
	}
	err := SmallAngleError(theta)
	switch {
	case err < 0.001:
		return fmt.Sprintf("小角近似适用：sinθ≈θ 相对误差 %.3g%%", err*100)
	case err < 0.01:
		return fmt.Sprintf("小角近似边界：sinθ≈θ 相对误差 %.3g%%", err*100)
	default:
		return fmt.Sprintf("超出小角近似：sinθ≈θ 相对误差 %.3g%%，请用 sinθ 精确值", err*100)
	}
}

// LineScale 返回屏距 L、出射角 θ 对应的屏上线位置 L·tanθ。
func LineScale(screenDistance, theta float64) float64 {
	return screenDistance * math.Tan(theta)
}

// AngleFromLineY 是 LineScale 的反函数：由屏上位置 y 与屏距 L 反推
// 出射角 θ=atan(y/L)。用户知道屏上刻度时用它定位角度。
func AngleFromLineY(screenDistance, y float64) float64 {
	return math.Atan(y / screenDistance)
}

// SmallAngleScope 返回小角近似 sinθ≈θ 适用区间的文字说明。
func SmallAngleScope() string {
	return fmt.Sprintf("sinθ≈θ 仅在 θ≤%g° 附近相对误差低于 1%%（θ=%g° 时 %.4g），其余请用 sinθ 精确值",
		SmallAngleLimitDeg, SmallAngleLimitDeg, SmallAngleError(DegToRad(SmallAngleLimitDeg)))
}

// AngleDisplay 返回 "θ=0.006331 rad（0.3627°）" 形式的单行渲染。
func AngleDisplay(theta float64) string {
	return fmt.Sprintf("θ=%s", SmallAngleNoteTheta(theta))
}

// SmallAngleNoteTheta 只把角度转成文本，供 AngleDisplay 使用。
func SmallAngleNoteTheta(theta float64) string {
	return fmt.Sprintf("%.6g rad（%.4g°）", theta, RadToDeg(theta))
}

// SmallAngleLimitRad 返回小角近似参考上限对应的弧度值（5°）。
func SmallAngleLimitRad() float64 { return DegToRad(SmallAngleLimitDeg) }
