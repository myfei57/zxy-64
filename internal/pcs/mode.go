package pcs

func (p *PCS) SetMode(mode Mode) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.mode = mode
}

func (p *PCS) ValidMode(mode Mode) bool {
	return mode == ModeOff || mode == ModeGrid || mode == ModeIsland
}
