package pcs

type Snapshot struct {
	Mode          string  `json:"mode"`
	Power         float64 `json:"power"`
	Current       float64 `json:"current"`
	Temp          float64 `json:"temp"`
	TransferCount int     `json:"transfer_count"`
	Headroom      float64 `json:"headroom"`
	Utilization   float64 `json:"utilization"`
}

// Snapshot returns a point-in-time view of the PCS.
//
// All fields are read under a single critical section. Reading them one at a
// time via the individual Mode()/Power()/... accessors would let a concurrent
// Transfer or Cut interleave between reads and yield a torn snapshot (mode
// grid, but power already cleared by a racing Cut), which is exactly the
// intermediate state that tripped output-phase protection.
func (p *PCS) Snapshot() Snapshot {
	p.mu.Lock()
	defer p.mu.Unlock()
	return Snapshot{
		Mode:          string(p.mode),
		Power:         p.power,
		Current:       p.current,
		Temp:          p.temp,
		TransferCount: p.transferCount,
		Headroom:      p.headroomLocked(1000),
		Utilization:   p.utilizationLocked(1000),
	}
}
