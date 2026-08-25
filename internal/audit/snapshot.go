package audit

type Snapshot struct {
	Total         int            `json:"total"`
	ByKind        map[string]int `json:"by_kind"`
	Records       []Record       `json:"records"`
	FaultCount    int            `json:"fault_count"`
	FaultSubjects int            `json:"fault_subjects"`
}

func (a *Audit) Snapshot() Snapshot {
	byKind := map[string]int{}
	for _, r := range a.records {
		byKind[r.Kind]++
	}
	return Snapshot{
		Total:         len(a.records),
		ByKind:        byKind,
		Records:       a.List(),
		FaultCount:    a.KindCount("fault"),
		FaultSubjects: a.UniqueSubjects("fault"),
	}
}
