package pcs

import "batterystore/internal/temp"

func (p *PCS) BindThermal(t *temp.Thermal) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.thermal = t
	p.baselineSnapshot = t.CurrentBaseline()
}

func (p *PCS) Derate() float64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.thermal == nil {
		return p.power
	}
	factor := p.thermal.DerateTable(p.temp)
	p.power = p.power * factor
	return p.power
}
