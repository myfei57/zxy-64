package bms

import "batterystore/internal/soc"

func (b *BMS) Calibrate(s *soc.Soc, newOffset float64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.offset = newOffset
	s.SetOffset(newOffset)
}

func (b *BMS) Offset() float64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.offset
}
