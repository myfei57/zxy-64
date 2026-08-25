package rack

import "math"

func (r *Rack) MeanCellVoltage() float64 {
	if len(r.Cells) == 0 {
		return 0
	}
	sum := 0.0
	for _, c := range r.Cells {
		sum += c.Voltage
	}
	return sum / float64(len(r.Cells))
}

func (r *Rack) VoltageStdDev() float64 {
	if len(r.Cells) == 0 {
		return 0
	}
	mean := r.MeanCellVoltage()
	sum := 0.0
	for _, c := range r.Cells {
		diff := c.Voltage - mean
		sum += diff * diff
	}
	return math.Sqrt(sum / float64(len(r.Cells)))
}

func (r *Rack) OpenCircuitVoltage() float64 {
	return 2.8 + r.SOC/100*0.4
}

func (r *Rack) TempRise(ambient float64) float64 {
	if r.Temp < ambient {
		return 0
	}
	return r.Temp - ambient
}

func (r *Rack) EnergyCapacity() float64 {
	return float64(len(r.Cells)) * r.Rating * 0.5
}
