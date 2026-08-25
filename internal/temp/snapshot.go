package temp

type Snapshot struct {
	Baseline float64 `json:"baseline"`
	Floor    float64 `json:"floor"`
}

func (t *Thermal) Snapshot() Snapshot {
	return Snapshot{Baseline: t.CurrentBaseline(), Floor: t.DerateTable(60)}
}
