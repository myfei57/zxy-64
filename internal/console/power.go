package console

import (
	"net/http"
	"strconv"

	"batterystore/internal/quota"
)

type powerView struct {
	GridLimit       float64 `json:"grid_limit"`
	GridConnected   bool    `json:"grid_connected"`
	Power           float64 `json:"power"`
	ChargeQuota     float64 `json:"charge_quota"`
	DischargeQuota  float64 `json:"discharge_quota"`
	ExportPower     float64 `json:"export_power"`
	ImportPower     float64 `json:"import_power"`
	QuotaWindow     float64 `json:"quota_window"`
	QuotaUtilization float64 `json:"quota_utilization"`
	PowerFactor     float64 `json:"power_factor"`
	FrequencyOK     bool    `json:"frequency_ok"`
	PeriodCost      float64 `json:"period_cost"`
	PeriodCount     int     `json:"period_count"`
}

func (c *Controller) powerPage(w http.ResponseWriter, req *http.Request) {
	c.servePage(w, "power.html")
}

func (c *Controller) apiPower(w http.ResponseWriter, req *http.Request) {
	periods := []quota.Period{{Name: "peak", Charge: 1.2}, {Name: "off-peak", Charge: 0.6}}
	writeJSON(w, http.StatusOK, powerView{
		GridLimit:        c.grid.Limit(),
		GridConnected:    c.grid.Connected(),
		Power:            c.pcs.Power(),
		ChargeQuota:      c.quota.RemainingCharge(),
		DischargeQuota:   c.quota.RemainingDischarge(),
		ExportPower:      c.grid.ExportPower(c.pcs.Power()),
		ImportPower:      c.grid.ImportPower(200),
		QuotaWindow:      c.quota.Window(c.quota.ChargeMax, c.quota.ChargeUsed),
		QuotaUtilization: c.quota.Utilization(c.quota.ChargeUsed, c.quota.ChargeMax),
		PowerFactor:      c.grid.PowerFactor(800, 100),
		FrequencyOK:      c.grid.FrequencyOK(50.05, 0.2),
		PeriodCost:       c.quota.PeriodCost(periods),
		PeriodCount:      c.quota.PeriodCount(periods),
	})
}

func (c *Controller) apiRamp(w http.ResponseWriter, req *http.Request) {
	target, err := strconv.ParseFloat(req.URL.Query().Get("target"), 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid target"})
		return
	}
	target = c.pcs.SetpointTarget(target)
	power := c.pcs.Ramp(c.grid, target)
	c.audit.Mark("pcs", "ramp", "power ramped")
	_ = c.SaveAudit()
	writeJSON(w, http.StatusOK, map[string]float64{"power": power})
}

func (c *Controller) apiRampLimited(w http.ResponseWriter, req *http.Request) {
	target, err := strconv.ParseFloat(req.URL.Query().Get("target"), 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid target"})
		return
	}
	step, err := strconv.ParseFloat(req.URL.Query().Get("step"), 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid step"})
		return
	}
	power := c.pcs.RampRateLimited(c.grid, c.pcs.SetpointTarget(target), step)
	c.audit.Mark("pcs", "ramp", "power ramp limited")
	_ = c.SaveAudit()
	writeJSON(w, http.StatusOK, map[string]float64{"power": power})
}
