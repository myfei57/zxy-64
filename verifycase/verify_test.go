package verifycase

import (
	"testing"

	"batterystore/internal/grid"
	"batterystore/internal/pcs"
)

func TestBtGridLimitBeforeRamp(t *testing.T) {
	g := grid.New(100)
	p := pcs.New()
	p.Ramp(g, 500)
	if p.Power() > 100 {
		t.Fatalf("expected power capped at grid limit 100, got %.2f", p.Power())
	}
}
