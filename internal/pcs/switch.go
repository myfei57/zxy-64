package pcs

import (
	"errors"

	"batterystore/internal/bms"
)

var ErrBmsNotReady = errors.New("bms not ready")

func (p *PCS) SwitchToGrid(b *bms.BMS) error {
	if !b.Ready() {
		return ErrBmsNotReady
	}
	p.SetMode(ModeGrid)
	return nil
}
