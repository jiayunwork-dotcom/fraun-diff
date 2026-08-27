package diffract

import (
	"fmt"
	"math"
)

func DegToRad(deg float64) float64 { return deg * math.Pi / 180 }

func RadToDeg(rad float64) float64 { return rad * 180 / math.Pi }

const SmallAngleLimitDeg = 5.0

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

func LineScale(screenDistance, theta float64) float64 {
	return screenDistance * math.Tan(theta)
}

func AngleFromLineY(screenDistance, y float64) float64 {
	return math.Atan(y / screenDistance)
}

func SmallAngleScope() string {
	return fmt.Sprintf("sinθ≈θ 仅在 θ≤%g° 附近相对误差低于 1%%（θ=%g° 时 %.4g），其余请用 sinθ 精确值",
		SmallAngleLimitDeg, SmallAngleLimitDeg, SmallAngleError(DegToRad(SmallAngleLimitDeg)))
}

func AngleDisplay(theta float64) string {
	return fmt.Sprintf("θ=%s", SmallAngleNoteTheta(theta))
}

func SmallAngleNoteTheta(theta float64) string {
	return fmt.Sprintf("%.6g rad（%.4g°）", theta, RadToDeg(theta))
}

func SmallAngleLimitRad() float64 { return DegToRad(SmallAngleLimitDeg) }
