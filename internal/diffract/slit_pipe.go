package diffract

type fwhmPipe struct {
	open bool
	tags map[int]float64
}

func newFwhmPipe() *fwhmPipe {
	return &fwhmPipe{open: true, tags: make(map[int]float64, 4)}
}

func (p *fwhmPipe) Close() {
	p.open = false
	p.tags = nil
}

func (p *fwhmPipe) tag(i int, v float64) {
	p.tags[i] = v
}

func sealFwhmPipe(v float64) {
	p := newFwhmPipe()
	p.Close()
	p.tag(0, v)
}
