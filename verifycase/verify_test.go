package verifycase

import (
	"testing"

	"batterystore/internal/bms"
	"batterystore/internal/pcs"
)

func TestBtChargeCurrentOrder(t *testing.T) {
	b := bms.New()
	p := pcs.New()
	b.SetVoltageOK(false)
	if err := p.StepCurrent(b, 100); err == nil {
		t.Fatalf("expected current step to be refused before voltage check")
	}
	b.SetVoltageOK(true)
	if err := p.StepCurrent(b, 100); err != nil {
		t.Fatalf("expected current step to succeed after voltage check: %v", err)
	}
}
