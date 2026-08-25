package quota

func (q *Quota) ChargeUtilization() float64 {
	return q.Utilization(q.ChargeUsed, q.ChargeMax)
}

func (q *Quota) DischargeUtilization() float64 {
	return q.Utilization(q.DischargeUsed, q.DischargeMax)
}

func (q *Quota) TotalUsed() float64 {
	return q.ChargeUsed + q.DischargeUsed
}

func (q *Quota) ResetUsage() {
	q.ChargeUsed = 0
	q.DischargeUsed = 0
}
