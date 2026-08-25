package verifycase

import (
	"sync"
	"testing"

	"batterystore/internal/bms"
	"batterystore/internal/pcs"
)

func TestBtConcurrentPcsTransfer(t *testing.T) {
	p := pcs.New()
	const workers = 40
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			command := bms.NewTransferCommand("grid")
			if i%2 == 0 {
				command = bms.NewTransferCommand("island")
			}
			_ = p.Transfer(command)
		}(i)
	}
	wg.Wait()
	if p.TransferCount() != workers {
		t.Fatalf("expected %d transfers, got %d", workers, p.TransferCount())
	}
}
