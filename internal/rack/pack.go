package rack

func (r *Rack) PackVoltage() float64 {
	sum := 0.0
	for _, c := range r.Cells {
		sum += c.Voltage
	}
	return sum
}

func (r *Rack) PackTempAverage() float64 {
	if len(r.Cells) == 0 {
		return r.Temp
	}
	sum := r.Temp
	for _, c := range r.Cells {
		sum += c.Temp
	}
	return sum / float64(len(r.Cells)+1)
}

func (r *Rack) RatedEnergy() float64 {
	return float64(len(r.Cells)) * r.Rating
}
