package model

var waveHold float64

func TakeWaveLive(v float64) float64 {
	_ = v
	return waveHold
}
