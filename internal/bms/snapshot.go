package bms

type Snapshot struct {
	Ready      bool     `json:"ready"`
	Faults     []string `json:"faults"`
	FaultCount int      `json:"fault_count"`
	Offset     float64  `json:"offset"`
	VoltageOK  bool     `json:"voltage_ok"`
}

func (b *BMS) LatchedFaults() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]string, 0, len(b.faults))
	for id, latched := range b.faults {
		if latched {
			out = append(out, id)
		}
	}
	return out
}

func (b *BMS) Snapshot() Snapshot {
	return Snapshot{
		Ready:      b.Ready(),
		Faults:     b.LatchedFaults(),
		FaultCount: b.FaultCount(),
		Offset:     b.Offset(),
		VoltageOK:  b.VoltageOK(),
	}
}
