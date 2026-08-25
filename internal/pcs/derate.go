package pcs

import "batterystore/internal/temp"

// BindThermal wires the PCS to the shared thermal model. The derate baseline is
// read live on every Derate call so that a refreshed cell rating takes effect
// immediately — there is intentionally no cached snapshot here, otherwise a
// post-replacement rating would keep derating against the stale old baseline.
func (p *PCS) BindThermal(t *temp.Thermal) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.thermal = t
}

func (p *PCS) Derate() float64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.thermal == nil {
		return p.power
	}
	baseline := p.thermal.CurrentBaseline()
	factor := 1.0
	if p.temp > baseline {
		factor = baseline / p.temp
	}
	p.power = p.power * factor
	return p.power
}
