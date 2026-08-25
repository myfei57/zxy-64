package quota

type Quota struct {
	ChargeMax   float64
	DischargeMax float64
	ChargeUsed  float64
	DischargeUsed float64
}

func New(chargeMax, dischargeMax float64) *Quota {
	return &Quota{ChargeMax: chargeMax, DischargeMax: dischargeMax}
}

func (q *Quota) CanCharge(amount float64) bool {
	return q.ChargeUsed+amount <= q.ChargeMax
}

func (q *Quota) CanDischarge(amount float64) bool {
	return q.DischargeUsed+amount <= q.DischargeMax
}

func (q *Quota) ConsumeCharge(amount float64) bool {
	if !q.CanCharge(amount) {
		return false
	}
	q.ChargeUsed += amount
	return true
}

func (q *Quota) ConsumeDischarge(amount float64) bool {
	if !q.CanDischarge(amount) {
		return false
	}
	q.DischargeUsed += amount
	return true
}

func (q *Quota) RemainingCharge() float64 {
	return q.ChargeMax - q.ChargeUsed
}

func (q *Quota) RemainingDischarge() float64 {
	return q.DischargeMax - q.DischargeUsed
}
