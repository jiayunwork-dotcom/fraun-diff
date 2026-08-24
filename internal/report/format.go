// Package report 把衍射核算结果组装成可读报表，并实现提问规定的
// 交叉规则自查。它依赖 model（算例）与 diffract（内核），不做求解。
package report

import (
	"fmt"
	"math"
)

// FormatRad 把弧度渲染成 "0.006331 rad"。
func FormatRad(rad float64) string {
	return fmt.Sprintf("%.6g rad", rad)
}

// FormatDeg 把弧度渲染成角度文本，如 "0.3627°"。
func FormatDeg(rad float64) string {
	return fmt.Sprintf("%.4g°", rad*180/math.Pi)
}

// FormatAngle 同时渲染弧度与角度。
func FormatAngle(rad float64) string {
	return fmt.Sprintf("%.6g rad（%.4g°）", rad, rad*180/math.Pi)
}

// FormatIntensity 渲染归一化强度，保留 6 位小数。
func FormatIntensity(v float64) string {
	return fmt.Sprintf("%.6f", v)
}

// FormatRatio 渲染无量纲比例。
func FormatRatio(v float64) string {
	return fmt.Sprintf("%.4g", v)
}

// FormatRelativePercent 把相对差渲染成百分比文本。
func FormatRelativePercent(v float64) string {
	return fmt.Sprintf("%.3g%%", v*100)
}

// FormatSci 渲染科学计数风格的紧凑数值（用于波长等量）。
func FormatSci(v float64) string {
	return fmt.Sprintf("%.4g", v)
}

// FormatPercent01 把 0~1 的比例渲染成百分比文本。
func FormatPercent01(v float64) string {
	return fmt.Sprintf("%.4g%%", v*100)
}

// FormatSine 渲染 sinθ 的无量纲值。
func FormatSine(v float64) string {
	return fmt.Sprintf("%.6g", v)
}

// FormatCount 渲染整数计数。
func FormatCount(n int) string {
	return fmt.Sprintf("%d", n)
}
