package console

import (
	"net/http"
	"strconv"

	"batterystore/internal/bms"
	"batterystore/internal/fire"
	"batterystore/internal/soc"
)

type thermalView struct {
	Baseline         float64 `json:"baseline"`
	CoolingRequired  bool    `json:"cooling_required"`
	FanState         string  `json:"fan_state"`
	Hysteresis       bool    `json:"hysteresis"`
}

func (c *Controller) apiThermal(w http.ResponseWriter, req *http.Request) {
	threshold := 35.0
	writeJSON(w, http.StatusOK, thermalView{
		Baseline:        c.thermal.CurrentBaseline(),
		CoolingRequired: c.thermal.CoolingRequired(c.pcs.Temp(), threshold),
		FanState:        c.thermal.FanState(c.pcs.Temp(), threshold),
		Hysteresis:      c.thermal.Hysteresis(c.pcs.Temp(), c.thermal.CurrentBaseline()),
	})
}

type balanceView struct {
	Done         bool    `json:"done"`
	Progress     float64 `json:"progress"`
	NeedsBalance bool    `json:"needs_balance"`
	State        string  `json:"state"`
	Elapsed      int     `json:"elapsed"`
}

func (c *Controller) apiBalance(w http.ResponseWriter, req *http.Request) {
	spread := 0.0
	if len(c.racks) > 0 {
		spread = c.racks[0].Spread()
	}
	writeJSON(w, http.StatusOK, balanceView{
		Done:         c.balance.Done(),
		Progress:     c.balance.Progress(8, 10),
		NeedsBalance: c.balance.SelectTarget(spread),
		State:        string(c.balance.State()),
		Elapsed:      c.balance.Elapsed(8, 10),
	})
}

func (c *Controller) apiBmsHealth(w http.ResponseWriter, req *http.Request) {
	rackID := req.URL.Query().Get("rack")
	item := c.BMS(rackID)
	if item == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown rack"})
		return
	}
	var cellTemp, cellVolt float64
	for _, r := range c.racks {
		if r.ID == rackID {
			cellTemp = r.HighestTemp()
			cellVolt = r.MinCellVoltage()
			break
		}
	}
	limits := bms.DefaultProtection()
	trips := item.EvaluateProtection(cellTemp, cellVolt, limits)
	latched := false
	if faultID := req.URL.Query().Get("fault"); faultID != "" {
		latched = item.FaultLatched(faultID)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"health":      item.HealthScore(),
		"critical":    item.HasCriticalFault(),
		"faults":      item.LatchedFaults(),
		"fault_count": item.FaultCount(),
		"trips":       trips,
		"trip_count":  item.TripCount(trips),
		"ready_healthy": item.ReadyAndHealthy(),
		"derate":        item.DerateRequested(),
		"summary":       item.FaultSummary(),
		"latched":       latched,
	})
}

type rackDetailView struct {
	ID           string    `json:"id"`
	Cells        int       `json:"cells"`
	Unbalanced   int       `json:"unbalanced"`
	Imbalanced   []int     `json:"imbalanced"`
	CellVoltages []float64 `json:"cell_voltages"`
}

func (c *Controller) apiRackDetail(w http.ResponseWriter, req *http.Request) {
	r := c.rackByID(req.URL.Query().Get("rack"))
	if r == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown rack"})
		return
	}
	voltages := make([]float64, 0, r.CellCount())
	for i := 0; i < r.CellCount(); i++ {
		if cell, ok := r.CellAt(i); ok {
			voltages = append(voltages, cell.Voltage)
		}
	}
	writeJSON(w, http.StatusOK, rackDetailView{
		ID:           r.ID,
		Cells:        r.CellCount(),
		Unbalanced:   r.UnbalancedCount(),
		Imbalanced:   r.ImbalancedCells(),
		CellVoltages: voltages,
	})
}

func (c *Controller) apiCellVoltage(w http.ResponseWriter, req *http.Request) {
	r := c.rackByID(req.URL.Query().Get("rack"))
	if r == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown rack"})
		return
	}
	index, err := strconv.Atoi(req.URL.Query().Get("index"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid index"})
		return
	}
	value, err := strconv.ParseFloat(req.URL.Query().Get("value"), 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid value"})
		return
	}
	if !r.UpdateCellVoltage(index, value) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid cell"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"updated": true})
}

func (c *Controller) apiCellTemp(w http.ResponseWriter, req *http.Request) {
	r := c.rackByID(req.URL.Query().Get("rack"))
	if r == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown rack"})
		return
	}
	index, err := strconv.Atoi(req.URL.Query().Get("index"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid index"})
		return
	}
	value, err := strconv.ParseFloat(req.URL.Query().Get("value"), 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid value"})
		return
	}
	if !r.SetCellTemperature(index, value) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid cell"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"updated": true})
}

func (c *Controller) apiCellBalance(w http.ResponseWriter, req *http.Request) {
	r := c.rackByID(req.URL.Query().Get("rack"))
	if r == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown rack"})
		return
	}
	index, err := strconv.Atoi(req.URL.Query().Get("index"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid index"})
		return
	}
	if !r.BalanceCell(index) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid cell"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"balanced": true})
}

func (c *Controller) apiClearAllFaults(w http.ResponseWriter, req *http.Request) {
	item := c.BMS(req.URL.Query().Get("rack"))
	if item == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown rack"})
		return
	}
	count := item.ClearAllFaults()
	writeJSON(w, http.StatusOK, map[string]int{"cleared": count})
}

func (c *Controller) apiSocHistory(w http.ResponseWriter, req *http.Request) {
	history := soc.NewHistory()
	history.Add(45, c.soc.Offset())
	latest, ok := history.Latest()
	writeJSON(w, http.StatusOK, map[string]any{
		"len":           history.Len(),
		"has_latest":    ok,
		"latest_offset": latest.Offset,
		"latest_raw":    latest.RawSOC,
	})
}

func (c *Controller) apiStoreList(w http.ResponseWriter, req *http.Request) {
	names, err := c.Store().List()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string][]string{"files": names})
}

func (c *Controller) apiStoreDelete(w http.ResponseWriter, req *http.Request) {
	name := req.URL.Query().Get("name")
	if name == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing name"})
		return
	}
	if err := c.Store().Delete(name); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"deleted": true})
}

func (c *Controller) apiChargeRack(w http.ResponseWriter, req *http.Request) {
	rackID := req.URL.Query().Get("rack")
	amount, err := strconv.ParseFloat(req.URL.Query().Get("amount"), 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid amount"})
		return
	}
	for _, r := range c.racks {
		if r.ID == rackID {
			if !c.quota.ConsumeCharge(amount) {
				writeJSON(w, http.StatusConflict, map[string]string{"error": "charge quota exceeded"})
				return
			}
			r.Charge(amount)
			c.audit.Mark("rack", rackID, "rack charged")
			_ = c.SaveAudit()
			writeJSON(w, http.StatusOK, map[string]float64{"soc": r.SOC})
			return
		}
	}
	writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown rack"})
}

func (c *Controller) apiDischargeRack(w http.ResponseWriter, req *http.Request) {
	rackID := req.URL.Query().Get("rack")
	amount, err := strconv.ParseFloat(req.URL.Query().Get("amount"), 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid amount"})
		return
	}
	for _, r := range c.racks {
		if r.ID == rackID {
			if !c.quota.ConsumeDischarge(amount) {
				writeJSON(w, http.StatusConflict, map[string]string{"error": "discharge quota exceeded"})
				return
			}
			r.Discharge(amount)
			c.audit.Mark("rack", rackID, "rack discharged")
			_ = c.SaveAudit()
			writeJSON(w, http.StatusOK, map[string]float64{"soc": r.SOC})
			return
		}
	}
	writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown rack"})
}

func (c *Controller) apiQuotaRollover(w http.ResponseWriter, req *http.Request) {
	chargeMax, err := strconv.ParseFloat(req.URL.Query().Get("charge"), 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid charge"})
		return
	}
	dischargeMax, err := strconv.ParseFloat(req.URL.Query().Get("discharge"), 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid discharge"})
		return
	}
	c.quota.Rollover(chargeMax, dischargeMax)
	writeJSON(w, http.StatusOK, map[string]float64{"total_used": c.quota.TotalUsed()})
}

func (c *Controller) apiResetSOC(w http.ResponseWriter, req *http.Request) {
	rackID := req.URL.Query().Get("rack")
	value, err := strconv.ParseFloat(req.URL.Query().Get("value"), 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid value"})
		return
	}
	for _, r := range c.racks {
		if r.ID == rackID {
			r.ResetSOC(value)
			c.audit.Mark("rack", rackID, "soc reset")
			_ = c.SaveAudit()
			writeJSON(w, http.StatusOK, map[string]float64{"soc": r.SOC})
			return
		}
	}
	writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown rack"})
}

func (c *Controller) apiClearFault(w http.ResponseWriter, req *http.Request) {
	rackID := req.URL.Query().Get("rack")
	item := c.BMS(rackID)
	if item == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown rack"})
		return
	}
	faultID := req.URL.Query().Get("id")
	severity := item.Severity(faultID)
	item.ClearFault(faultID)
	c.audit.Mark("fault", faultID, "fault cleared")
	_ = c.SaveAudit()
	writeJSON(w, http.StatusOK, map[string]string{"severity": string(severity)})
}

func (c *Controller) apiRemoveRack(w http.ResponseWriter, req *http.Request) {
	rackID := req.URL.Query().Get("rack")
	if !c.station.HasRack(rackID) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "rack not found"})
		return
	}
	c.station.RemoveRack(rackID)
	c.audit.Mark("rack", rackID, "rack removed")
	_ = c.SaveAudit()
	writeJSON(w, http.StatusOK, map[string]int{"racks": c.station.RackCount()})
}

func (c *Controller) apiFireSummary(w http.ResponseWriter, req *http.Request) {
	zone := fire.Zone{Name: "rack-1", Temp: 60, Smoke: 0.3}
	writeJSON(w, http.StatusOK, map[string]any{
		"stage":          string(c.fire.Stage()),
		"valve_open":     c.fire.ValveOpen(),
		"detected":       c.fire.Detected(),
		"zone_triggered": zone.Triggered(45, 0.2),
	})
}
