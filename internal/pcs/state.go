package pcs

import (
	"errors"

	"batterystore/internal/bms"
)

var ErrInvalidMode = errors.New("invalid mode")

// Transfer migrates the PCS to the requested grid mode.
//
// It is the single entry point for the grid/island/off transition and may be
// invoked concurrently (one goroutine per HTTP request). The mode field and
// transfer counter are written under p.mu so that two in-flight transfers
// cannot interleave and leave the machine in a half-grid/half-island state,
// and the counter increment is atomic with the mode change.
func (p *PCS) Transfer(cmd *bms.TransferCommand) error {
	target := Mode(cmd.Target)
	if !p.ValidMode(target) {
		return ErrInvalidMode
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.mode = target
	p.transferCount++
	return nil
}
