package console

import (
	"net/http"
	"strconv"
)

type alarmView struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"`
	Subject string `json:"subject"`
	Message string `json:"message"`
}

func (c *Controller) alarmsPage(w http.ResponseWriter, req *http.Request) {
	c.servePage(w, "alarms.html")
}

func (c *Controller) apiAlarms(w http.ResponseWriter, req *http.Request) {
	records := c.audit.List()
	if kind := req.URL.Query().Get("kind"); kind != "" {
		records = c.audit.Filter(kind)
	}
	if limit := req.URL.Query().Get("limit"); limit != "" {
		n, err := strconv.Atoi(limit)
		if err == nil {
			records = c.audit.Latest(n)
		}
	}
	views := make([]alarmView, 0, len(records))
	for _, r := range records {
		views = append(views, alarmView{
			ID:      r.ID,
			Kind:    r.Kind,
			Subject: r.Subject,
			Message: r.Message,
		})
	}
	writeJSON(w, http.StatusOK, views)
}

func (c *Controller) apiCharge(w http.ResponseWriter, req *http.Request) {
	rackID := req.URL.Query().Get("rack")
	b := c.BMS(rackID)
	if b == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown rack"})
		return
	}
	if err := b.StartCharge(c.balance); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	c.audit.Mark("charge", rackID, "charge started")
	_ = c.SaveAudit()
	writeJSON(w, http.StatusOK, map[string]string{"status": "charging"})
}

func (c *Controller) apiFire(w http.ResponseWriter, req *http.Request) {
	c.fire.Trigger(c.pcs, c.audit)
	_ = c.SaveAudit()
	writeJSON(w, http.StatusOK, map[string]bool{"valve_open": c.fire.ValveOpen(), "cut": c.pcs.Mode() == "off"})
}

func (c *Controller) apiCalibrate(w http.ResponseWriter, req *http.Request) {
	offset, err := strconv.ParseFloat(req.URL.Query().Get("offset"), 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid offset"})
		return
	}
	rackID := req.URL.Query().Get("rack")
	b := c.BMS(rackID)
	if b == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown rack"})
		return
	}
	b.Calibrate(c.soc, offset)
	c.audit.Mark("soc", rackID, "soc calibrated")
	_ = c.SaveAudit()
	writeJSON(w, http.StatusOK, map[string]float64{"offset": c.soc.Offset(), "corrected": c.soc.Corrected(50)})
}
