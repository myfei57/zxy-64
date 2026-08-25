package soc

type CalibrationPoint struct {
	RawSOC float64
	Offset float64
}

type History struct {
	points []CalibrationPoint
}

func NewHistory() *History {
	return &History{points: []CalibrationPoint{}}
}

func (h *History) Add(rawSOC, offset float64) {
	h.points = append(h.points, CalibrationPoint{RawSOC: rawSOC, Offset: offset})
}

func (h *History) Len() int {
	return len(h.points)
}

func (h *History) Latest() (CalibrationPoint, bool) {
	if len(h.points) == 0 {
		return CalibrationPoint{}, false
	}
	return h.points[len(h.points)-1], true
}
