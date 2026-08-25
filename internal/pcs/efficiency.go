package pcs

func (p *PCS) Efficiency(power float64) float64 {
	if power <= 0 {
		return 0
	}
	ratio := power / 1000
	if ratio > 1 {
		ratio = 1
	}
	return 0.92 + 0.06*ratio
}

func (p *PCS) LossPower(power float64) float64 {
	return power * (1 - p.Efficiency(power))
}
