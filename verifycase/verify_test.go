package verifycase

import (
	"testing"

	"batterystore/internal/balance"
	"batterystore/internal/bms"
)

func TestBtBalanceOrder(t *testing.T) {
	b := bms.New()
	bal := balance.New()
	if err := b.StartCharge(bal); err == nil {
		t.Fatalf("expected charge to be refused before balancing")
	}
	bal.Run()
	if err := b.StartCharge(bal); err != nil {
		t.Fatalf("expected charge to succeed after balancing: %v", err)
	}
}
