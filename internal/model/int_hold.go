package model

var intHold float64
var intHeld bool

func TakeIntLive(v float64) float64 {
	if !intHeld {
		intHold = v
		intHeld = true
	}
	return intHold
}
