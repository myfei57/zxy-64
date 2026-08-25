package pcs

import (
	"errors"

	"batterystore/internal/bms"
)

var ErrVoltageNotChecked = errors.New("voltage not verified")

func (p *PCS) StepCurrent(b *bms.BMS, target float64) error {
	if !b.VoltageOK() {
		return ErrVoltageNotChecked
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.current = target
	return nil
}
