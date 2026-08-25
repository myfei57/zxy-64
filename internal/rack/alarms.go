package rack

func (r *Rack) OverTempAlarm(limit float64) bool {
	return r.HighestTemp() > limit
}

func (r *Rack) UnderVoltageAlarm(limit float64) bool {
	return r.MinCellVoltage() < limit
}

func (r *Rack) SpreadAlarm(limit float64) bool {
	return r.Spread() > limit
}

func (r *Rack) LowSOCAlarm(limit float64) bool {
	return r.SOC < limit
}
