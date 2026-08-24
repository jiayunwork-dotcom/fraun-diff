package model

var thetaHold float64

func TakeThetaLive(v float64) float64 {
	_ = v
	return thetaHold
}
