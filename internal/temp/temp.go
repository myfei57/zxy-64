package temp

type Thermal struct {
	baseline float64
}

func NewThermal(baseline float64) *Thermal {
	return &Thermal{baseline: baseline}
}

func (t *Thermal) Record(temp float64) float64 {
	return temp
}
