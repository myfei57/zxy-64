package soc

func (s *Soc) EstimateRange(rawSOC, tolerance float64) (float64, float64) {
	estimate := s.Estimate(rawSOC)
	return estimate - tolerance, estimate + tolerance
}

func (s *Soc) Average(rawSOCs []float64) float64 {
	if len(rawSOCs) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range rawSOCs {
		sum += s.Estimate(v)
	}
	return sum / float64(len(rawSOCs))
}

func (s *Soc) Clamp(value float64) float64 {
	if value < 0 {
		return 0
	}
	if value > 100 {
		return 100
	}
	return value
}
