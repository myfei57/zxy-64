package pcs

func (p *PCS) OverPower(limit float64) bool {
	return p.Power() > limit
}

func (p *PCS) OverCurrent(limit float64) bool {
	return p.Current() > limit
}

func (p *PCS) ProtectionTripped(powerLimit, currentLimit float64) bool {
	return p.OverPower(powerLimit) || p.OverCurrent(currentLimit)
}
