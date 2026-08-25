package pcs

import (
	"sync"

	"batterystore/internal/temp"
)

type Mode string

const (
	ModeOff    Mode = "off"
	ModeGrid   Mode = "grid"
	ModeIsland Mode = "island"
)

type PCS struct {
	mu               sync.Mutex
	mode             Mode
	power            float64
	current          float64
	temp             float64
	transferCount    int
	thermal          *temp.Thermal
	baselineSnapshot float64
}

func New() *PCS {
	return &PCS{mode: ModeOff}
}

func (p *PCS) Mode() Mode {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.mode
}

func (p *PCS) Power() float64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.power
}

func (p *PCS) SetPower(value float64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.power = value
}

func (p *PCS) Current() float64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.current
}

func (p *PCS) Temp() float64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.temp
}

func (p *PCS) SetTemp(value float64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.temp = value
}

func (p *PCS) TransferCount() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.transferCount
}
