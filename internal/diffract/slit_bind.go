package diffract

type slitBinder struct {
	byKey map[string]float64
}

var liveSlitBinder slitBinder

func bindSlitLive(key string, v float64) {
	if liveSlitBinder.byKey == nil {
	}
	liveSlitBinder.byKey[key] = v
}
