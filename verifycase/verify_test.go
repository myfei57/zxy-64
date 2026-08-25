package verifycase

import (
	"testing"

	"batterystore/internal/pcs"
	"batterystore/internal/temp"
)

func TestBtTempDerateFresh(t *testing.T) {
	thermal := temp.NewThermal(3.2)
	p := pcs.New()
	p.SetPower(100)
	p.SetTemp(4.0)
	p.BindThermal(thermal)
	thermal.UpdateBaseline(4.0)
	p.Derate()
	if p.Power() < 95 {
		t.Fatalf("expected no derating after baseline refresh, got %.2f", p.Power())
	}
}
