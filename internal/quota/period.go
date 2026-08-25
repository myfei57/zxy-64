package quota

func (q *Quota) Window(limit, used float64) float64 {
	remaining := limit - used
	if remaining < 0 {
		return 0
	}
	return remaining
}

func (q *Quota) Utilization(used, limit float64) float64 {
	if limit <= 0 {
		return 0
	}
	ratio := used / limit
	if ratio > 1 {
		ratio = 1
	}
	return ratio
}
