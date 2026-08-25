package pcs

import (
	"errors"
	"testing"

	"batterystore/internal/bms"
)

// SwitchToGrid 必须在 BMS 未就绪时拒绝切换，否则切换瞬间的电流冲击会触发过流跳闸。
func TestSwitchToGrid_RejectsWhenBmsNotReady(t *testing.T) {
	p := New()
	b := bms.New() // ready=false by default

	err := p.SwitchToGrid(b)
	if !errors.Is(err, ErrBmsNotReady) {
		t.Fatalf("expected ErrBmsNotReady, got %v", err)
	}
	if got := p.Mode(); got == ModeGrid {
		t.Fatalf("mode must not flip to grid when BMS is not ready, got %q", got)
	}
}

func TestSwitchToGrid_SwitchesWhenBmsReady(t *testing.T) {
	p := New()
	b := bms.New()
	b.Confirm() // ready=true

	if err := p.SwitchToGrid(b); err != nil {
		t.Fatalf("expected nil error when BMS ready, got %v", err)
	}
	if got := p.Mode(); got != ModeGrid {
		t.Fatalf("expected mode grid after ready switch, got %q", got)
	}
}
