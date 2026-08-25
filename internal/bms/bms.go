package bms

import "sync"

type BMS struct {
	mu        sync.Mutex
	ready     bool
	faults    map[string]bool
	offset    float64
	voltageOK bool
}

func New() *BMS {
	return &BMS{
		faults:    map[string]bool{},
		voltageOK: true,
	}
}
