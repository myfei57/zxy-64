package rack

func (r *Rack) Spread() float64 {
	if len(r.Cells) == 0 {
		return 0
	}
	min, max := r.Cells[0].Voltage, r.Cells[0].Voltage
	for _, c := range r.Cells {
		if c.Voltage < min {
			min = c.Voltage
		}
		if c.Voltage > max {
			max = c.Voltage
		}
	}
	return max - min
}

func (r *Rack) HighestTemp() float64 {
	highest := r.Temp
	for _, c := range r.Cells {
		if c.Temp > highest {
			highest = c.Temp
		}
	}
	return highest
}

func (r *Rack) CellAt(index int) (Cell, bool) {
	if index < 0 || index >= len(r.Cells) {
		return Cell{}, false
	}
	return r.Cells[index], true
}

func (r *Rack) UpdateCellVoltage(index int, voltage float64) bool {
	if index < 0 || index >= len(r.Cells) {
		return false
	}
	if voltage < 0 {
		voltage = 0
	}
	r.Cells[index].Voltage = voltage
	return true
}

func (r *Rack) SetCellTemperature(index int, temp float64) bool {
	if index < 0 || index >= len(r.Cells) {
		return false
	}
	r.Cells[index].Temp = temp
	return true
}

func (r *Rack) BalanceCell(index int) bool {
	if index < 0 || index >= len(r.Cells) {
		return false
	}
	r.Cells[index].Balanced = true
	return true
}

func (r *Rack) UnbalancedCount() int {
	total := 0
	for _, c := range r.Cells {
		if !c.Balanced {
			total++
		}
	}
	return total
}

func (r *Rack) ImbalancedCells() []int {
	out := []int{}
	for i, c := range r.Cells {
		if !c.Balanced {
			out = append(out, i)
		}
	}
	return out
}
