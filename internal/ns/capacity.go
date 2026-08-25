package ns

func (s *Station) Capacity() int {
	return s.RackCount() * 12
}

func (s *Station) Empty() bool {
	return s.RackCount() == 0
}
