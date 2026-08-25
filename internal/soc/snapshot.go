package soc

type Snapshot struct {
	Offset float64 `json:"offset"`
}

func (s *Soc) Snapshot() Snapshot {
	return Snapshot{Offset: s.Offset()}
}

func (s *Soc) Corrected(rawSOC float64) float64 {
	estimate := s.Estimate(rawSOC)
	if estimate < 0 {
		return 0
	}
	if estimate > 100 {
		return 100
	}
	return estimate
}
