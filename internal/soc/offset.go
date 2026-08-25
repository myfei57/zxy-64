package soc

func (s *Soc) SetOffset(value float64) {
	s.offset = value
}

func (s *Soc) Offset() float64 {
	return s.offset
}

func (s *Soc) Estimate(rawSOC float64) float64 {
	return rawSOC + s.offset
}
