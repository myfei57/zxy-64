package temp

func (t *Thermal) CoolingRequired(temp, threshold float64) bool {
	return temp > threshold
}

func (t *Thermal) FanState(temp, threshold float64) string {
	if t.CoolingRequired(temp, threshold) {
		return "on"
	}
	return "off"
}
