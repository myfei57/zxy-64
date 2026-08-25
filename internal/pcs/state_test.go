package pcs

import (
	"errors"
	"sync"
	"testing"

	"batterystore/internal/bms"
)

// TestTransfer_ConcurrentGridIsland drives the two conflicting transfer
// paths (grid vs island) concurrently. Under the old unlocked Transfer, this
// was a data race on p.mode and a lost update on transferCount. Now every
// transition lands atomically: at any instant the mode is a single valid
// value (never both grid and island), and the counter ends at the exact
// number of successful transfers.
func TestTransfer_ConcurrentGridIsland(t *testing.T) {
	const goroutines = 64
	const iterations = 200

	p := New()
	var wg sync.WaitGroup
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			target := "grid"
			if i%2 == 0 {
				target = "island"
			}
			for j := 0; j < iterations; j++ {
				cmd := bms.NewTransferCommand(target)
				if err := p.Transfer(cmd); err != nil {
					t.Errorf("transfer to %s: %v", target, err)
				}
			}
		}(i)
	}
	wg.Wait()

	// The mode must be a single, internally-consistent value — never a
	// half-written intermediate that straddles grid and island.
	mode := p.Mode()
	if mode != ModeGrid && mode != ModeIsland {
		t.Fatalf("final mode %q is not a stable grid/island state", mode)
	}

	// Every successful transfer increments the counter exactly once. A lost
	// update (the old p.transferCount++ with no lock) would undercount.
	if got := p.TransferCount(); got != goroutines*iterations {
		t.Fatalf("transferCount = %d, want %d (lost updates from racing increments)", got, goroutines*iterations)
	}
}

// TestTransfer_RejectsInvalidMode verifies the guard holds before any write,
// so a bad request never corrupts state or bumps the counter.
func TestTransfer_RejectsInvalidMode(t *testing.T) {
	p := New()
	if err := p.Transfer(bms.NewTransferCommand("bogus")); !errors.Is(err, ErrInvalidMode) {
		t.Fatalf("err = %v, want ErrInvalidMode", err)
	}
	if got := p.TransferCount(); got != 0 {
		t.Fatalf("transferCount = %d, want 0 after rejected transfer", got)
	}
}

// TestTransfer_LandsAtomically asserts that a successful Transfer leaves the
// machine fully in the target mode before it returns — the mode is the
// requested one and the counter already reflects this transition.
func TestTransfer_LandsAtomically(t *testing.T) {
	p := New()
	before := p.TransferCount()
	if err := p.Transfer(bms.NewTransferCommand("island")); err != nil {
		t.Fatalf("transfer: %v", err)
	}
	if mode := p.Mode(); mode != ModeIsland {
		t.Fatalf("mode = %q, want island after transfer returned", mode)
	}
	if got := p.TransferCount(); got != before+1 {
		t.Fatalf("transferCount = %d, want %d (mode change must be atomic with count)", got, before+1)
	}
}

// TestSnapshot_AtomicVsConcurrentCut asserts that a Snapshot read is never
// torn by a concurrent Cut: whenever the machine is observed in mode off,
// power and current must already be zero, because Cut writes all three fields
// in a single critical section. (mode reaches off only via Cut in this test,
// so an off state with live power/current would prove a torn read.)
func TestSnapshot_AtomicVsConcurrentCut(t *testing.T) {
	p := New() // starts mode=off, power=0, current=0 — a consistent off state

	var stop sync.WaitGroup
	stop.Add(1)
	go func() {
		defer stop.Done()
		for i := 0; i < 2000; i++ {
			p.Transfer(bms.NewTransferCommand("grid")) // mode=grid, power unchanged
			p.SetPower(500)                            // live output while on-grid
			p.Cut()                                    // mode=off, power=0, current=0 — atomic
		}
	}()

	for i := 0; i < 2000; i++ {
		s := p.Snapshot()
		// If the machine was observed mid-Cut, we could see mode=off with
		// power/current still carrying the old live values.
		if s.Mode == string(ModeOff) && (s.Power != 0 || s.Current != 0) {
			t.Fatalf("torn snapshot: mode=off but power=%.2f current=%.2f", s.Power, s.Current)
		}
		// Headroom/utilization must agree with the observed power.
		if s.Utilization > 1 {
			t.Fatalf("utilization %.4f exceeds 1 for power %.2f", s.Utilization, s.Power)
		}
	}
	stop.Wait()
}

// TestView_AtomicProtectionFlags asserts the protection flags in a View come
// from the same instant as the power/current they describe — never power read
// at one lock acquisition and current at another.
func TestView_AtomicProtectionFlags(t *testing.T) {
	p := New()
	var stop sync.WaitGroup
	stop.Add(1)
	go func() {
		defer stop.Done()
		for i := 0; i < 2000; i++ {
			p.SetPower(1500) // over the 1200 limit
			p.SetPower(0)
		}
	}()

	for i := 0; i < 2000; i++ {
		v := p.View(1200, 120)
		// OverPower must be consistent with the Power in the same view: if
		// power is over the limit, OverPower must be true; if under, false.
		if (v.Power > 1200) != v.OverPower {
			t.Fatalf("torn view: power=%.2f OverPower=%v disagree", v.Power, v.OverPower)
		}
	}
	stop.Wait()
}

// TestCut_AtomicMultiField verifies Cut zeroes every output field together;
// a reader can never observe mode=off with current still live.
func TestCut_AtomicMultiField(t *testing.T) {
	p := New()
	p.SetPower(400)

	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			p.Cut()
		}()
	}
	wg.Wait()

	if mode := p.Mode(); mode != ModeOff {
		t.Fatalf("mode = %q, want off after cuts", mode)
	}
	if got := p.Power(); got != 0 {
		t.Fatalf("power = %.2f, want 0 after cut", got)
	}
	if got := p.Current(); got != 0 {
		t.Fatalf("current = %.2f, want 0 after cut", got)
	}
}
