package audit

func (a *Audit) KindCount(kind string) int {
	return a.Count(kind)
}

func (a *Audit) UniqueSubjects(kind string) int {
	seen := map[string]bool{}
	for _, r := range a.records {
		if r.Kind == kind {
			seen[r.Subject] = true
		}
	}
	return len(seen)
}
