package pcs

func (p *PCS) MaxPower(limit float64) float64 {
	if limit < 0 {
		return 0
	}
	return limit
}

// Headroom returns the unused power capacity below limit.
func (p *PCS) Headroom(limit float64) float64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.headroomLocked(limit)
}

// headroomLocked computes headroom assuming the caller already holds p.mu.
// Used by composite reads (e.g. Snapshot) so multiple fields are observed
// under a single critical section instead of re-acquiring the lock.
func (p *PCS) headroomLocked(limit float64) float64 {
	headroom := p.MaxPower(limit) - p.power
	if headroom < 0 {
		return 0
	}
	return headroom
}

// Utilization returns the fraction of limit currently in use.
func (p *PCS) Utilization(limit float64) float64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.utilizationLocked(limit)
}

// utilizationLocked computes utilization assuming the caller already holds p.mu.
func (p *PCS) utilizationLocked(limit float64) float64 {
	if limit <= 0 {
		return 0
	}
	ratio := p.power / limit
	if ratio > 1 {
		return 1
	}
	return ratio
}
