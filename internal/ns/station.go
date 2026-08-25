package ns

type Station struct {
	Namespace *Namespace
	RackIDs   []string
}

func NewStation(namespace *Namespace) *Station {
	return &Station{Namespace: namespace, RackIDs: []string{}}
}

func (s *Station) AddRack(id string) {
	for _, existing := range s.RackIDs {
		if existing == id {
			return
		}
	}
	s.RackIDs = append(s.RackIDs, id)
}

func (s *Station) RackCount() int {
	return len(s.RackIDs)
}
