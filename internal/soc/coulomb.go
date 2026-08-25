package soc

func (s *Soc) Integrate(rawSOC, current, hours float64) float64 {
	return rawSOC + current*hours
}

func (s *Soc) Drift(rawSOC float64) float64 {
	return s.Estimate(rawSOC) - rawSOC
}
