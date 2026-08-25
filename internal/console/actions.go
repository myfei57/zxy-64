package console

import (
	"net/http"
	"strconv"

	"batterystore/internal/bms"
)

func (c *Controller) apiTransfer(w http.ResponseWriter, req *http.Request) {
	rackID := req.URL.Query().Get("rack")
	item := c.BMS(rackID)
	if item == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown rack"})
		return
	}
	mode := req.URL.Query().Get("mode")
	command := bms.NewTransferCommand(mode)
	if !command.Valid() {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid mode"})
		return
	}
	if err := c.pcs.Transfer(command); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	c.audit.Mark("pcs", "transfer", "mode transferred")
	_ = c.SaveAudit()
	writeJSON(w, http.StatusOK, map[string]string{"mode": string(c.pcs.Mode())})
}

func (c *Controller) apiStepCurrent(w http.ResponseWriter, req *http.Request) {
	rackID := req.URL.Query().Get("rack")
	item := c.BMS(rackID)
	if item == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown rack"})
		return
	}
	target, err := strconv.ParseFloat(req.URL.Query().Get("target"), 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid target"})
		return
	}
	if err := c.pcs.StepCurrent(item, target); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	c.audit.Mark("pcs", "current", "current stepped")
	_ = c.SaveAudit()
	writeJSON(w, http.StatusOK, map[string]float64{"current": c.pcs.Current()})
}

func (c *Controller) apiFault(w http.ResponseWriter, req *http.Request) {
	rackID := req.URL.Query().Get("rack")
	item := c.BMS(rackID)
	if item == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown rack"})
		return
	}
	faultID := req.URL.Query().Get("id")
	if faultID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing fault id"})
		return
	}
	if !item.LatchFault(faultID, c.audit) {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "fault already latched"})
		return
	}
	_ = c.SaveAudit()
	writeJSON(w, http.StatusOK, map[string]int{"faults": item.FaultCount()})
}

func (c *Controller) apiRoute(w http.ResponseWriter, req *http.Request) {
	rackID := req.URL.Query().Get("rack")
	item := c.BMS(rackID)
	if item == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown rack"})
		return
	}
	number, ok := item.RouteAlarm(c.mapping, rackID)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "rack not mapped"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"number": number})
}

func (c *Controller) apiRenumber(w http.ResponseWriter, req *http.Request) {
	rackID := req.URL.Query().Get("rack")
	number, err := strconv.Atoi(req.URL.Query().Get("number"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid number"})
		return
	}
	c.mapping.Renumber(rackID, number)
	for _, r := range c.racks {
		if r.ID == rackID {
			r.Number = number
		}
	}
	physical, ok := c.mapping.Physical(number)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "number not mapped"})
		return
	}
	c.audit.Mark("rack", rackID, "rack renumbered")
	_ = c.SaveAudit()
	writeJSON(w, http.StatusOK, map[string]string{"physical": physical})
}

func (c *Controller) apiSocEstimate(w http.ResponseWriter, req *http.Request) {
	raw, err := strconv.ParseFloat(req.URL.Query().Get("raw"), 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid raw soc"})
		return
	}
	low, high := c.soc.EstimateRange(raw, 0.5)
	writeJSON(w, http.StatusOK, map[string]float64{
		"estimate":  c.soc.Corrected(raw),
		"integrated": c.soc.Integrate(raw, 5, 0.5),
		"drift":     c.soc.Drift(raw),
		"low":       low,
		"high":      high,
		"clamped":   c.soc.Clamp(raw),
		"average":   c.soc.Average([]float64{raw, raw + 1, raw + 2}),
	})
}
