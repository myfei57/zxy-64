package pcs

import (
	"errors"

	"batterystore/internal/bms"
)

var ErrInvalidMode = errors.New("invalid mode")

func (p *PCS) Transfer(cmd *bms.TransferCommand) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	target := Mode(cmd.Target)
	if !p.ValidMode(target) {
		return ErrInvalidMode
	}
	p.mode = target
	p.transferCount++
	return nil
}
