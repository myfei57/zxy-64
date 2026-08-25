package bms

type ProtectionLimit struct {
	HighTemp    float64
	LowVoltage  float64
	HighVoltage float64
}

func DefaultProtection() ProtectionLimit {
	return ProtectionLimit{
		HighTemp:    45,
		LowVoltage:  2.8,
		HighVoltage: 3.6,
	}
}

func (b *BMS) EvaluateProtection(cellTemp, cellVoltage float64, limit ProtectionLimit) []string {
	trips := []string{}
	if cellTemp > limit.HighTemp {
		trips = append(trips, string(FaultOverTemp))
	}
	if cellVoltage < limit.LowVoltage {
		trips = append(trips, string(FaultUnderVoltage))
	}
	if cellVoltage > limit.HighVoltage {
		trips = append(trips, string(FaultOverVoltage))
	}
	return trips
}

func (b *BMS) TripCount(trips []string) int {
	return len(trips)
}
