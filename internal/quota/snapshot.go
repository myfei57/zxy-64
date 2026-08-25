package quota

type Snapshot struct {
	ChargeMax      float64 `json:"charge_max"`
	DischargeMax   float64 `json:"discharge_max"`
	ChargeUsed     float64 `json:"charge_used"`
	DischargeUsed  float64 `json:"discharge_used"`
	RemainingCharge    float64 `json:"remaining_charge"`
	RemainingDischarge float64 `json:"remaining_discharge"`
}

func (q *Quota) Snapshot() Snapshot {
	return Snapshot{
		ChargeMax:          q.ChargeMax,
		DischargeMax:       q.DischargeMax,
		ChargeUsed:         q.ChargeUsed,
		DischargeUsed:      q.DischargeUsed,
		RemainingCharge:    q.RemainingCharge(),
		RemainingDischarge: q.RemainingDischarge(),
	}
}

func (q *Quota) Rollover(chargeMax, dischargeMax float64) {
	q.ChargeMax = chargeMax
	q.DischargeMax = dischargeMax
	q.ChargeUsed = 0
	q.DischargeUsed = 0
}
