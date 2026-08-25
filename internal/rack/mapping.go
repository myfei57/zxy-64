package rack

type Mapping struct {
	byPhysical map[string]int
	byNumber   map[int]string
}

func NewMapping(racks []*Rack) *Mapping {
	m := &Mapping{
		byPhysical: map[string]int{},
		byNumber:   map[int]string{},
	}
	for _, r := range racks {
		m.byPhysical[r.ID] = r.Number
		m.byNumber[r.Number] = r.ID
	}
	return m
}

func (m *Mapping) Resolve(physical string) (int, bool) {
	number, ok := m.byPhysical[physical]
	return number, ok
}

func (m *Mapping) Renumber(physical string, newNumber int) {
	if old, ok := m.byPhysical[physical]; ok {
		delete(m.byNumber, old)
	}
	m.byPhysical[physical] = newNumber
	m.byNumber[newNumber] = physical
}

func (m *Mapping) Physical(number int) (string, bool) {
	physical, ok := m.byNumber[number]
	return physical, ok
}
