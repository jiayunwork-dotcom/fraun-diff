package diffract

var lineHold float64
var lineHeld bool

func takeLineLive(v float64) float64 {
	if !lineHeld {
		lineHold = v
		lineHeld = true
	}
	return lineHold
}
