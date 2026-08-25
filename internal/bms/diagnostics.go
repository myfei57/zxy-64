package bms

func (b *BMS) DiagnosticSummary() map[string]any {
	return map[string]any{
		"ready":      b.Ready(),
		"voltage_ok": b.VoltageOK(),
		"health":     b.HealthScore(),
		"faults":     len(b.LatchedFaults()),
		"critical":   b.HasCriticalFault(),
	}
}

func (b *BMS) NeedsService() bool {
	return b.HealthScore() < 80
}

func (b *BMS) Commissioned() bool {
	return b.Ready() && b.VoltageOK()
}
