package audit

import "time"

func (a *Audit) Since(since time.Time) []Record {
	out := []Record{}
	for _, r := range a.records {
		if r.CreatedAt.After(since) {
			out = append(out, r)
		}
	}
	return out
}

func (a *Audit) First() (Record, bool) {
	if len(a.records) == 0 {
		return Record{}, false
	}
	return a.records[0], true
}

func (a *Audit) Last() (Record, bool) {
	if len(a.records) == 0 {
		return Record{}, false
	}
	return a.records[len(a.records)-1], true
}
