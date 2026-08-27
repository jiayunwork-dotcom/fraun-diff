package report

import (
	"fmt"
	"math"
)

func FormatRad(rad float64) string {
	return fmt.Sprintf("%.6g rad", rad)
}

func FormatDeg(rad float64) string {
	return fmt.Sprintf("%.4g°", rad*180/math.Pi)
}

func FormatAngle(rad float64) string {
	return fmt.Sprintf("%.6g rad（%.4g°）", rad, rad*180/math.Pi)
}

func FormatIntensity(v float64) string {
	return fmt.Sprintf("%.6f", v)
}

func FormatRatio(v float64) string {
	return fmt.Sprintf("%.4g", v)
}

func FormatRelativePercent(v float64) string {
	return fmt.Sprintf("%.3g%%", v*100)
}

func FormatSci(v float64) string {
	return fmt.Sprintf("%.4g", v)
}

func FormatPercent01(v float64) string {
	return fmt.Sprintf("%.4g%%", v*100)
}

func FormatSine(v float64) string {
	return fmt.Sprintf("%.6g", v)
}

func FormatCount(n int) string {
	return fmt.Sprintf("%d", n)
}
