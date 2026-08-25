package balance

type Snapshot struct {
	Done    bool   `json:"done"`
	State   string `json:"state"`
	Elapsed int    `json:"elapsed"`
}

func (b *Balance) Snapshot() Snapshot {
	return Snapshot{Done: b.Done(), State: string(b.State()), Elapsed: b.Elapsed(8, 10)}
}
