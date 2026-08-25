package pcs

import "batterystore/internal/temp"

// BindThermal attaches a thermal derate table and seeds the baseline.
func (p *PCS) BindThermal(t *temp.Thermal) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.thermal = t
	p.baselineSnapshot = t.CurrentBaseline()
}

// Derate scales the current power by the thermal derate factor.
func (p *PCS) Derate() float64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.derateLocked()
}

// derateLocked applies the thermal derate assuming the caller already holds p.mu.
func (p *PCS) derateLocked() float64 {
	if p.thermal == nil {
		return p.power
	}
	factor := p.thermal.DerateTable(p.temp)
	p.power = p.power * factor
	return p.power
}
