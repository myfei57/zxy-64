package audit

func (a *Audit) Filter(kind string) []Record {
	out := []Record{}
	for _, r := range a.records {
		if r.Kind == kind {
			out = append(out, r)
		}
	}
	return out
}

func (a *Audit) Latest(n int) []Record {
	if n <= 0 {
		return []Record{}
	}
	if n >= len(a.records) {
		return a.List()
	}
	return append([]Record{}, a.records[len(a.records)-n:]...)
}
