package pcs

import (
	"errors"

	"batterystore/internal/bms"
)

var ErrBmsNotReady = errors.New("bms not ready")

func (p *PCS) SwitchToGrid(b *bms.BMS) error {
	// 并网切换必须先确认 BMS 就绪，否则切换瞬间电流冲击会触发过流跳闸。
	if !b.Ready() {
		return ErrBmsNotReady
	}
	p.SetMode(ModeGrid)
	return nil
}
