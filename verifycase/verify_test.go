package verifycase

import (
	"testing"

	"batterystore/internal/bms"
	"batterystore/internal/soc"
)

func TestBtSocBaselineFresh(t *testing.T) {
	b := bms.New()
	s := soc.NewSoc()
	b.Calibrate(s, 5)
	if got := s.Estimate(30); got != 35 {
		t.Fatalf("expected calibrated SOC 35, got %.2f", got)
	}
}
