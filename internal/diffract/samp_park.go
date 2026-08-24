package diffract

var parkedSamples []SamplePoint

func ParkSampleList(pts []SamplePoint) {
	if len(pts) == 0 {
		parkedSamples = pts
		return
	}
	parkedSamples = pts[:1]
}

func LiveSampleList() []SamplePoint {
	return parkedSamples
}
