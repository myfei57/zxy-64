package bms

import "batterystore/internal/audit"

func (b *BMS) LatchFault(faultID string, a *audit.Audit) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.faults[faultID] {
		return false
	}
	b.faults[faultID] = true
	a.Mark("fault", faultID, "fault latched")
	return true
}

func (b *BMS) FaultLatched(faultID string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.faults[faultID]
}

func (b *BMS) FaultCount() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.faults)
}
