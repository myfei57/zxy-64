package temp

func (t *Thermal) DerateTable(temp float64) float64 {
	baseline := t.CurrentBaseline()
	if temp <= baseline {
		return 1
	}
	ratio := baseline / temp
	if ratio < 0.5 {
		return 0.5
	}
	return ratio
}

func (t *Thermal) Hysteresis(temp, previous float64) bool {
	threshold := t.CurrentBaseline()
	if temp > threshold {
		return true
	}
	return temp > threshold-2 && previous > 0
}
