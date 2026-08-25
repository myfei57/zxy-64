package grid

import "math"

func (g *Grid) PowerFactor(active, reactive float64) float64 {
	apparent := math.Sqrt(active*active + reactive*reactive)
	if apparent == 0 {
		return 1
	}
	return active / apparent
}

func (g *Grid) FrequencyOK(frequency, tolerance float64) bool {
	return math.Abs(frequency-50) <= tolerance
}
