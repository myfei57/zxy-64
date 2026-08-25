package rack

func (r *Rack) Charge(amount float64) {
	if amount <= 0 || len(r.Cells) == 0 {
		return
	}
	r.SOC += amount
	if r.SOC > 100 {
		r.SOC = 100
	}
	delta := amount / float64(len(r.Cells)) * 0.01
	for i := range r.Cells {
		r.Cells[i].Voltage += delta
	}
}

func (r *Rack) Discharge(amount float64) {
	if amount <= 0 || len(r.Cells) == 0 {
		return
	}
	r.SOC -= amount
	if r.SOC < 0 {
		r.SOC = 0
	}
	delta := amount / float64(len(r.Cells)) * 0.01
	for i := range r.Cells {
		r.Cells[i].Voltage -= delta
		if r.Cells[i].Voltage < 0 {
			r.Cells[i].Voltage = 0
		}
	}
}

func (r *Rack) ResetSOC(value float64) {
	if value < 0 {
		value = 0
	}
	if value > 100 {
		value = 100
	}
	r.SOC = value
}
