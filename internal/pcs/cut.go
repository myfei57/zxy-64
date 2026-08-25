package pcs

// Cut immediately disconnects the PCS output. All output-related fields are
// updated in a single critical section so that a concurrent Transfer/Ramp
// cannot observe a partially-cut machine (mode off but current still live),
// which would otherwise trip output-phase protection.
func (p *PCS) Cut() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.mode = ModeOff
	p.power = 0
	p.current = 0
}
