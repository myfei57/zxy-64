package pcs

func (p *PCS) ChargePower(target float64) float64 {
	if target < 0 {
		return 0
	}
	p.SetPower(target)
	return p.Power()
}

func (p *PCS) DischargePower(target float64) float64 {
	if target < 0 {
		target = 0
	}
	p.SetPower(-target)
	return p.Power()
}

func (p *PCS) IdlePower() float64 {
	p.SetPower(0)
	return p.Power()
}
