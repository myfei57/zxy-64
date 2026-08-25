package grid

type Snapshot struct {
	Limit     float64 `json:"limit"`
	Connected bool    `json:"connected"`
}

func (g *Grid) Snapshot() Snapshot {
	return Snapshot{Limit: g.Limit(), Connected: g.Connected()}
}

func (g *Grid) CapPower(requested float64) float64 {
	limit := g.Limit()
	if requested > limit {
		return limit
	}
	return requested
}
