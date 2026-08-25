package bms

func (b *BMS) SetReady(value bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.ready = value
}

func (b *BMS) Ready() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.ready
}

func (b *BMS) Confirm() {
	b.SetReady(true)
}
