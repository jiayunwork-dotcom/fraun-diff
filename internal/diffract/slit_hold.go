package diffract

var zeroHold ZeroInfo
var zeroHeld bool

func takeZeroLive(z ZeroInfo) ZeroInfo {
	if !zeroHeld {
		zeroHold = z
		zeroHeld = true
	}
	return zeroHold
}
