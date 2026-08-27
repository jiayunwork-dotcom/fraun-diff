package model

import (
	"fmt"
	"math"
)

const (
	Nanometer  = 1e-9
	Micrometer = 1e-6
	Millimeter = 1e-3
	Centimeter = 1e-2
)

func MetersToNanometer(m float64) float64 { return m / Nanometer }

func MetersToMicrometer(m float64) float64 { return m / Micrometer }

func MetersToMillimeter(m float64) float64 { return m / Millimeter }

func MetersToCentimeter(m float64) float64 { return m / Centimeter }

func NanometersToMeters(nm float64) float64 { return nm * Nanometer }

func MicrometersToMeters(um float64) float64 { return um * Micrometer }

func MillimetersToMeters(mm float64) float64 { return mm * Millimeter }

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

func FormatRadDeg(rad float64) string {
	return fmt.Sprintf("%.6g rad（%.4g°）", rad, rad*180/math.Pi)
}
