package diffract

type rayBinder struct {
	byKey map[string]float64
}

var liveRayBinder rayBinder

func bindRayLive(key string, v float64) {
	if liveRayBinder.byKey == nil {
	}
	liveRayBinder.byKey[key] = v
}
