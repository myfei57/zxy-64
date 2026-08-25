package bms

func (b *BMS) ReadyAndHealthy() bool {
	return b.Ready() && !b.HasCriticalFault()
}

func (b *BMS) DerateRequested() bool {
	return b.HasCriticalFault()
}

func (b *BMS) FaultSummary() map[string]bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make(map[string]bool, len(b.faults))
	for id, latched := range b.faults {
		out[id] = latched
	}
	return out
}

func (b *BMS) ClearAllFaults() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	count := len(b.faults)
	b.faults = map[string]bool{}
	return count
}
