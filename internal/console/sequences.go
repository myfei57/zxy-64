package console

import (
	"net/http"
)

type sequenceResult struct {
	Steps []string `json:"steps"`
	OK    bool     `json:"ok"`
}

func (c *Controller) gridConnectSequence(rackID string) sequenceResult {
	steps := []string{}
	item := c.BMS(rackID)
	if item == nil {
		return sequenceResult{Steps: []string{"rack_unknown"}, OK: false}
	}
	if !item.Ready() {
		steps = append(steps, "bms_not_ready")
		return sequenceResult{Steps: steps, OK: false}
	}
	steps = append(steps, "bms_confirmed")
	if err := c.pcs.SwitchToGrid(item); err != nil {
		steps = append(steps, "switch_failed")
		return sequenceResult{Steps: steps, OK: false}
	}
	steps = append(steps, "pcs_switched")
	if !c.grid.Connected() {
		steps = append(steps, "grid_offline")
		return sequenceResult{Steps: steps, OK: false}
	}
	steps = append(steps, "grid_connected")
	return sequenceResult{Steps: steps, OK: true}
}

func (c *Controller) thermalDerateSequence() sequenceResult {
	steps := []string{}
	steps = append(steps, "temp_recorded")
	baseline := c.thermal.CurrentBaseline()
	steps = append(steps, "baseline_read")
	power := c.pcs.Derate()
	steps = append(steps, "derate_applied")
	if baseline <= 0 {
		return sequenceResult{Steps: steps, OK: false}
	}
	return sequenceResult{Steps: steps, OK: power >= 0}
}

func (c *Controller) fireInterlockSequence() sequenceResult {
	steps := []string{}
	steps = append(steps, "smoke_detected")
	c.fire.SetDetected(true)
	c.fire.Trigger(c.pcs, c.audit)
	steps = append(steps, "valve_opened")
	steps = append(steps, "pcs_cut")
	steps = append(steps, "audit_recorded")
	_ = c.SaveAudit()
	return sequenceResult{Steps: steps, OK: c.fire.ValveOpen() && c.pcs.Mode() == "off"}
}

func (c *Controller) apiGridConnect(w http.ResponseWriter, req *http.Request) {
	result := c.gridConnectSequence(req.URL.Query().Get("rack"))
	writeJSON(w, http.StatusOK, result)
}

func (c *Controller) apiThermalDerate(w http.ResponseWriter, req *http.Request) {
	result := c.thermalDerateSequence()
	writeJSON(w, http.StatusOK, result)
}

func (c *Controller) apiFireInterlock(w http.ResponseWriter, req *http.Request) {
	result := c.fireInterlockSequence()
	writeJSON(w, http.StatusOK, result)
}
