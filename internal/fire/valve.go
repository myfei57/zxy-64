package fire

import (
	"batterystore/internal/audit"
	"batterystore/internal/pcs"
)

func (f *Fire) OpenValve() {
	f.valveOpen = true
}

func (f *Fire) ValveOpen() bool {
	return f.valveOpen
}

func (f *Fire) Trigger(p *pcs.PCS, a *audit.Audit) {
	f.OpenValve()
	a.Mark("fire", "valve", "suppression valve opened")
	p.Cut()
	a.Mark("fire", "pcs", "pcs output cut")
}
