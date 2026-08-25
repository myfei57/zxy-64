package grid

func (g *Grid) ExportPower(requested float64) float64 {
	if !g.connected {
		return 0
	}
	return g.CapPower(requested)
}

func (g *Grid) ImportPower(requested float64) float64 {
	if !g.connected {
		return 0
	}
	if requested < 0 {
		return 0
	}
	return requested
}
