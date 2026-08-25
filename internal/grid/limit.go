package grid

func (g *Grid) Limit() float64 {
	return g.exportLimit
}

func (g *Grid) SetLimit(value float64) {
	g.exportLimit = value
}
