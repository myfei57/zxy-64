package verifycase

import (
	"testing"

	"batterystore/internal/bms"
	"batterystore/internal/pcs"
)

func TestBtPcsSwitchOrder(t *testing.T) {
	b := bms.New()
	p := pcs.New()
	if err := p.SwitchToGrid(b); err == nil {
		t.Fatalf("expected switch to be refused when BMS is not ready")
	}
	b.Confirm()
	if err := p.SwitchToGrid(b); err != nil {
		t.Fatalf("expected switch to succeed after BMS ready: %v", err)
	}
	if p.Mode() != pcs.ModeGrid {
		t.Fatalf("expected grid mode, got %s", p.Mode())
	}
}
