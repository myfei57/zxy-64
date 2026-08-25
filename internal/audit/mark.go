package audit

func (a *Audit) Mark(kind, subject, message string) Record {
	return a.Add(kind, subject, message)
}
