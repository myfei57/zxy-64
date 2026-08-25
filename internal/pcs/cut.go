package pcs

func (p *PCS) Cut() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.mode = ModeOff
	p.power = 0
	p.current = 0
}
