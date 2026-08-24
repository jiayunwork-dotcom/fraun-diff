package model

import (
	"fmt"
	"math"
)

// 长度单位常量（米）。
const (
	Nanometer  = 1e-9
	Micrometer = 1e-6
	Millimeter = 1e-3
	Centimeter = 1e-2
)

// MetersToNanometer 把米换算为纳米。
func MetersToNanometer(m float64) float64 { return m / Nanometer }

// MetersToMicrometer 把米换算为微米。
func MetersToMicrometer(m float64) float64 { return m / Micrometer }

// MetersToMillimeter 把米换算为毫米。
func MetersToMillimeter(m float64) float64 { return m / Millimeter }

// MetersToCentimeter 把米换算为厘米。
func MetersToCentimeter(m float64) float64 { return m / Centimeter }

// NanometersToMeters 把纳米换算为米。
func NanometersToMeters(nm float64) float64 { return nm * Nanometer }

// MicrometersToMeters 把微米换算为米。
func MicrometersToMeters(um float64) float64 { return um * Micrometer }

// MillimetersToMeters 把毫米换算为米。
func MillimetersToMeters(mm float64) float64 { return mm * Millimeter }

// FormatLength 把米换算成紧凑可读文本，按量级自动挑选显示单位。
// 例如 0.0001 m 渲染为 "0.1 mm"，633e-9 m 渲染为 "633 nm"。
func FormatLength(m float64) string {
	abs := math.Abs(m)
	var name string
	var mult float64
	switch {
	case abs >= 1:
		name, mult = "m", 1
	case abs >= 1e-2:
		name, mult = "cm", 1e-2
	case abs >= 1e-3:
		name, mult = "mm", 1e-3
	case abs >= 1e-6:
		name, mult = "µm", 1e-6
	default:
		name, mult = "nm", 1e-9
	}
	return fmt.Sprintf("%.4g %s", m/mult, name)
}

// FormatRadDeg 同时渲染弧度与角度，供 CLI 与报表复用。
func FormatRadDeg(rad float64) string {
	return fmt.Sprintf("%.6g rad（%.4g°）", rad, rad*180/math.Pi)
}
