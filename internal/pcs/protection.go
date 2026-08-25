package pcs

// OverPower reports whether output exceeds limit.
func (p *PCS) OverPower(limit float64) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.power > limit
}

// OverCurrent reports whether output current exceeds limit.
func (p *PCS) OverCurrent(limit float64) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.current > limit
}

// ProtectionTripped reports whether any output protection has tripped.
//
// Both checks run under a single critical section so the two readings come
// from the same instant. Reading them separately could observe power just
// under the limit and current already over it (or vice-versa) from two
// different moments, masking or fabricating a protection trip.
func (p *PCS) ProtectionTripped(powerLimit, currentLimit float64) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.power > powerLimit || p.current > currentLimit
}
