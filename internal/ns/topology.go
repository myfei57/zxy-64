package ns

func (s *Station) RemoveRack(id string) {
	for i, existing := range s.RackIDs {
		if existing == id {
			s.RackIDs = append(s.RackIDs[:i], s.RackIDs[i+1:]...)
			return
		}
	}
}

func (s *Station) HasRack(id string) bool {
	for _, existing := range s.RackIDs {
		if existing == id {
			return true
		}
	}
	return false
}
