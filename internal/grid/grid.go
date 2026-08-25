package grid

type Grid struct {
	exportLimit float64
	connected   bool
}

func New(exportLimit float64) *Grid {
	return &Grid{exportLimit: exportLimit, connected: true}
}

func (g *Grid) Connected() bool {
	return g.connected
}

func (g *Grid) SetConnected(value bool) {
	g.connected = value
}
