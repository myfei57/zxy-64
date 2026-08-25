package balance

func (b *Balance) Progress(steps, total int) float64 {
	if total <= 0 {
		return 1
	}
	if steps > total {
		steps = total
	}
	return float64(steps) / float64(total)
}

func (b *Balance) SelectTarget(spread float64) bool {
	return spread > 0.02
}
