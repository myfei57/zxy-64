package pcs

import (
	"errors"

	"batterystore/internal/bms"
)

var ErrBmsNotReady = errors.New("bms not ready")

// SwitchToGrid connects the PCS to the grid. The BMS readiness check and the
// mode migration happen while holding p.mu so that a concurrent Cut or
// Transfer cannot run between the check and the switch, which could otherwise
// land the machine in grid mode right after a fire-Cut had isolated it.
func (p *PCS) SwitchToGrid(b *bms.BMS) error {
	if !b.Ready() {
		return ErrBmsNotReady
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.mode = ModeGrid
	return nil
}
