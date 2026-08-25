package console

import (
	"net/http"
	"time"
)

type meterView struct {
	RackCount            int     `json:"rack_count"`
	CellCount            int     `json:"cell_count"`
	StationCapacity      int     `json:"station_capacity"`
	AverageSOC           float64 `json:"average_soc"`
	ChargeUtilization    float64 `json:"charge_utilization"`
	DischargeUtilization float64 `json:"discharge_utilization"`
	TotalUsed            float64 `json:"total_used"`
	AuditRecent          int     `json:"audit_recent"`
	PackVoltage          float64 `json:"pack_voltage"`
	PackTemp             float64 `json:"pack_temp"`
	RatedEnergy          float64 `json:"rated_energy"`
}

func (c *Controller) apiMeter(w http.ResponseWriter, req *http.Request) {
	cellCount := 0
	socSum := 0.0
	for _, r := range c.racks {
		cellCount += r.CellCount()
		socSum += r.SOC
	}
	averageSOC := 0.0
	if len(c.racks) > 0 {
		averageSOC = socSum / float64(len(c.racks))
	}
	recent := c.audit.Since(time.Now().Add(-24 * time.Hour))
	packVoltage := 0.0
	packTemp := 0.0
	ratedEnergy := 0.0
	if len(c.racks) > 0 {
		packVoltage = c.racks[0].PackVoltage()
		packTemp = c.racks[0].PackTempAverage()
		ratedEnergy = c.racks[0].RatedEnergy()
	}
	writeJSON(w, http.StatusOK, meterView{
		RackCount:            c.station.RackCount(),
		CellCount:            cellCount,
		StationCapacity:      c.station.Capacity(),
		AverageSOC:           averageSOC,
		ChargeUtilization:    c.quota.ChargeUtilization(),
		DischargeUtilization: c.quota.DischargeUtilization(),
		TotalUsed:            c.quota.TotalUsed(),
		AuditRecent:          len(recent),
		PackVoltage:          packVoltage,
		PackTemp:             packTemp,
		RatedEnergy:          ratedEnergy,
	})
}

func (c *Controller) apiAuditSummary(w http.ResponseWriter, req *http.Request) {
	first, hasFirst := c.audit.First()
	last, hasLast := c.audit.Last()
	writeJSON(w, http.StatusOK, map[string]any{
		"total":       len(c.audit.List()),
		"has_first":   hasFirst,
		"first_kind":  first.Kind,
		"has_last":    hasLast,
		"last_kind":   last.Kind,
		"station_empty": c.station.Empty(),
	})
}

func (c *Controller) apiQuotaReset(w http.ResponseWriter, req *http.Request) {
	c.quota.ResetUsage()
	writeJSON(w, http.StatusOK, map[string]float64{"total_used": c.quota.TotalUsed()})
}
