package pcs

// View is a point-in-time, internally-consistent read of the PCS output state,
// captured under a single lock acquisition. It is the safe way for callers to
// observe mode, power, current and the derived protection flags together;
// reading them through the individual accessors instead would let a concurrent
// transition interleave and produce a torn picture (e.g. power over the limit
// but current still ramping).
type View struct {
	Mode              string
	Power             float64
	Current           float64
	Temp              float64
	OverPower         bool
	OverCurrent       bool
	ProtectionTripped bool
}

// View returns an internally-consistent snapshot of the output state plus the
// derived protection flags, all read under one critical section.
func (p *PCS) View(powerLimit, currentLimit float64) View {
	p.mu.Lock()
	defer p.mu.Unlock()
	overPower := p.power > powerLimit
	overCurrent := p.current > currentLimit
	return View{
		Mode:              string(p.mode),
		Power:             p.power,
		Current:           p.current,
		Temp:              p.temp,
		OverPower:         overPower,
		OverCurrent:       overCurrent,
		ProtectionTripped: overPower || overCurrent,
	}
}
