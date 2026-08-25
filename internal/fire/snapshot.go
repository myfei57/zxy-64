package fire

type Snapshot struct {
	ValveOpen bool `json:"valve_open"`
	Detected  bool `json:"detected"`
}

func (f *Fire) Snapshot() Snapshot {
	return Snapshot{ValveOpen: f.ValveOpen(), Detected: f.Detected()}
}
