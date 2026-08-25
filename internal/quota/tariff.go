package quota

type Period struct {
	Name   string
	Charge float64
}

func (q *Quota) PeriodCost(periods []Period) float64 {
	total := 0.0
	for _, p := range periods {
		total += p.Charge
	}
	return total
}

func (q *Quota) PeriodCount(periods []Period) int {
	return len(periods)
}
