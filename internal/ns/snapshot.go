package ns

type Snapshot struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	RackCount int    `json:"rack_count"`
}

func (s *Station) Snapshot() Snapshot {
	return Snapshot{
		ID:        s.Namespace.ID,
		Name:      s.Namespace.Name,
		RackCount: s.RackCount(),
	}
}
