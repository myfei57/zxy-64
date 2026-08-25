package rack

import "github.com/google/uuid"

type Cell struct {
	ID       string
	Voltage  float64
	Temp     float64
	Balanced bool
}

type Rack struct {
	ID     string
	Number int
	Cells  []Cell
	SOC    float64
	Temp   float64
	Rating float64
}

func New(number, cellCount int) *Rack {
	cells := make([]Cell, 0, cellCount)
	for i := 0; i < cellCount; i++ {
		cells = append(cells, Cell{
			ID:       uuid.NewString(),
			Voltage:  3.2,
			Temp:     25,
			Balanced: true,
		})
	}
	return &Rack{
		ID:     uuid.NewString(),
		Number: number,
		Cells:  cells,
		SOC:    50,
		Temp:   25,
		Rating: 3.2,
	}
}

func (r *Rack) ReplaceCells(cellCount int, rating float64) {
	r.Cells = make([]Cell, 0, cellCount)
	for i := 0; i < cellCount; i++ {
		r.Cells = append(r.Cells, Cell{
			ID:       uuid.NewString(),
			Voltage:  3.2,
			Temp:     25,
			Balanced: true,
		})
	}
	r.Rating = rating
}

func (r *Rack) CellCount() int {
	return len(r.Cells)
}
