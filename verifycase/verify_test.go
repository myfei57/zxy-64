package verifycase

import (
	"sync"
	"testing"

	"batterystore/internal/audit"
	"batterystore/internal/bms"
)

func TestBtConcurrentBmsFault(t *testing.T) {
	b := bms.New()
	a := audit.New()
	var wg sync.WaitGroup
	faults := []string{"rack_a", "rack_b"}
	for _, faultID := range faults {
		wg.Add(1)
		go func(faultID string) {
			defer wg.Done()
			_ = b.LatchFault(faultID, a)
		}(faultID)
	}
	wg.Wait()
	if b.FaultCount() != 2 {
		t.Fatalf("expected 2 faults latched, got %d", b.FaultCount())
	}
}
