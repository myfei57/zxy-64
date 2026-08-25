package rack

type Snapshot struct {
	ID            string  `json:"id"`
	Number        int     `json:"number"`
	SOC           float64 `json:"soc"`
	Temp          float64 `json:"temp"`
	Rating        float64 `json:"rating"`
	Cells         int     `json:"cells"`
	Spread        float64 `json:"spread"`
	MaxCellTemp   float64 `json:"max_cell_temp"`
	MinCellVolt   float64 `json:"min_cell_voltage"`
	MaxCellVolt   float64 `json:"max_cell_voltage"`
	Balanced      bool    `json:"balanced"`
	State         string  `json:"state"`
	MeanVoltage   float64 `json:"mean_voltage"`
	VoltageStdDev float64 `json:"voltage_stddev"`
	OpenCircuit   float64 `json:"open_circuit_voltage"`
	Energy        float64 `json:"energy_capacity"`
	TempRise      float64 `json:"temp_rise"`
}

func (r *Rack) State() string {
	if r.SOC >= 95 {
		return "full"
	}
	if r.SOC <= 5 {
		return "empty"
	}
	return "active"
}

func (r *Rack) Balanced() bool {
	for _, c := range r.Cells {
		if !c.Balanced {
			return false
		}
	}
	return true
}

func (r *Rack) MinCellVoltage() float64 {
	if len(r.Cells) == 0 {
		return 0
	}
	min := r.Cells[0].Voltage
	for _, c := range r.Cells {
		if c.Voltage < min {
			min = c.Voltage
		}
	}
	return min
}

func (r *Rack) MaxCellVoltage() float64 {
	if len(r.Cells) == 0 {
		return 0
	}
	max := r.Cells[0].Voltage
	for _, c := range r.Cells {
		if c.Voltage > max {
			max = c.Voltage
		}
	}
	return max
}

func (r *Rack) Snapshot() Snapshot {
	return Snapshot{
		ID:          r.ID,
		Number:      r.Number,
		SOC:         r.SOC,
		Temp:        r.Temp,
		Rating:      r.Rating,
		Cells:       r.CellCount(),
		Spread:      r.Spread(),
		MaxCellTemp: r.HighestTemp(),
		MinCellVolt: r.MinCellVoltage(),
		MaxCellVolt: r.MaxCellVoltage(),
		Balanced:    r.Balanced(),
		State:       r.State(),
		MeanVoltage: r.MeanCellVoltage(),
		VoltageStdDev: r.VoltageStdDev(),
		OpenCircuit: r.OpenCircuitVoltage(),
		Energy:      r.EnergyCapacity(),
		TempRise:    r.TempRise(25),
	}
}
