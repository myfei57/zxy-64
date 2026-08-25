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

func (p *PCS) Snapshot() Snapshot {
	return Snapshot{
		Mode:          string(p.Mode()),
		Power:         p.Power(),
		Current:       p.Current(),
		Temp:          p.Temp(),
		TransferCount: p.TransferCount(),
		Headroom:      p.Headroom(1000),
		Utilization:   p.Utilization(1000),
	}
}
