package audit

import (
	"time"

	"github.com/google/uuid"
)

type Record struct {
	ID        string
	Kind      string
	Subject   string
	Message   string
	CreatedAt time.Time
}

type Audit struct {
	records []Record
}

func New() *Audit {
	return &Audit{records: []Record{}}
}

func (a *Audit) Add(kind, subject, message string) Record {
	r := Record{
		ID:        uuid.NewString(),
		Kind:      kind,
		Subject:   subject,
		Message:   message,
		CreatedAt: time.Now(),
	}
	a.records = append(a.records, r)
	return r
}

func (a *Audit) List() []Record {
	out := make([]Record, len(a.records))
	copy(out, a.records)
	return out
}

func (a *Audit) Count(kind string) int {
	total := 0
	for _, r := range a.records {
		if r.Kind == kind {
			total++
		}
	}
	return total
}
