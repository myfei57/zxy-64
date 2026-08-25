package temp

func (t *Thermal) CurrentBaseline() float64 {
	return t.baseline
}

func (t *Thermal) UpdateBaseline(value float64) {
	t.baseline = value
}
