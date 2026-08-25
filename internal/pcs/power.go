package pcs

func (p *PCS) MaxPower(limit float64) float64 {
	if limit < 0 {
		return 0
	}
	return limit
}

func (p *PCS) Headroom(limit float64) float64 {
	headroom := p.MaxPower(limit) - p.Power()
	if headroom < 0 {
		return 0
	}
	return headroom
}

func (p *PCS) Utilization(limit float64) float64 {
	if limit <= 0 {
		return 0
	}
	ratio := p.Power() / limit
	if ratio > 1 {
		return 1
	}
	return ratio
}
