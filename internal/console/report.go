package console

import "net/http"

type reportView struct {
	Name          string `json:"name"`
	Key           string `json:"key"`
	Racks         int    `json:"racks"`
	ReadyRacks    int    `json:"ready_racks"`
	FaultCount    int    `json:"fault_count"`
	ServiceNeeded int    `json:"service_needed"`
	Mode          string `json:"mode"`
	GridConnected bool   `json:"grid_connected"`
}

func (c *Controller) apiReport(w http.ResponseWriter, req *http.Request) {
	ready := 0
	faults := 0
	service := 0
	for _, r := range c.racks {
		item := c.BMS(r.ID)
		if item == nil {
			continue
		}
		if item.Ready() {
			ready++
		}
		faults += item.FaultCount()
		if item.NeedsService() {
			service++
		}
	}
	writeJSON(w, http.StatusOK, reportView{
		Name:          c.namespace.Name,
		Key:           c.namespace.Key(),
		Racks:         c.station.RackCount(),
		ReadyRacks:    ready,
		FaultCount:    faults,
		ServiceNeeded: service,
		Mode:          string(c.pcs.Mode()),
		GridConnected: c.grid.Connected(),
	})
}

func (c *Controller) apiCommissioned(w http.ResponseWriter, req *http.Request) {
	item := c.BMS(req.URL.Query().Get("rack"))
	if item == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown rack"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"commissioned": item.Commissioned(),
		"diagnostics":  item.DiagnosticSummary(),
	})
}
