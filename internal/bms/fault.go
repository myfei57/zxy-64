package bms

type FaultSeverity string

const (
	SeverityWarning  FaultSeverity = "warning"
	SeverityCritical FaultSeverity = "critical"
)

type FaultCode string

const (
	FaultOverVoltage  FaultCode = "over_voltage"
	FaultUnderVoltage FaultCode = "under_voltage"
	FaultOverTemp     FaultCode = "over_temp"
	FaultCommLoss     FaultCode = "comm_loss"
)

func (b *BMS) ClearFault(faultID string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.faults, faultID)
}

func (b *BMS) HealthScore() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	score := 100
	score -= len(b.faults) * 10
	if !b.ready {
		score -= 20
	}
	if score < 0 {
		return 0
	}
	return score
}

func (b *BMS) HasCriticalFault() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, code := range []FaultCode{FaultOverVoltage, FaultOverTemp} {
		if b.faults[string(code)] {
			return true
		}
	}
	return false
}

func (b *BMS) Severity(faultID string) FaultSeverity {
	if faultID == string(FaultOverVoltage) || faultID == string(FaultOverTemp) {
		return SeverityCritical
	}
	return SeverityWarning
}
