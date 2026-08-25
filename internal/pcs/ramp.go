package pcs

import "batterystore/internal/grid"

func (p *PCS) Ramp(g *grid.Grid, target float64) float64 {
	limit := g.Limit()
	if target > limit {
		target = limit
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.power = target
	return p.power
}

func (p *PCS) RampRateLimited(g *grid.Grid, target, maxStep float64) float64 {
	limit := g.Limit()
	if target > limit {
		target = limit
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	step := target - p.power
	if step > maxStep {
		step = maxStep
	}
	if step < -maxStep {
		step = -maxStep
	}
	p.power += step
	return p.power
}

func (p *PCS) SetpointTarget(target float64) float64 {
	if target < 0 {
		return 0
	}
	return target
}
