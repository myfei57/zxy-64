package bms

func (b *BMS) SetVoltageOK(value bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.voltageOK = value
}

func (b *BMS) VoltageOK() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.voltageOK
}
