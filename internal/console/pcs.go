package console

import (
	"net/http"
)

type pcsView struct {
	Mode              string  `json:"mode"`
	Power             float64 `json:"power"`
	Current           float64 `json:"current"`
	Temp              float64 `json:"temp"`
	OverPower         bool    `json:"over_power"`
	OverCurrent       bool    `json:"over_current"`
	ProtectionTripped bool    `json:"protection_tripped"`
	Efficiency        float64 `json:"efficiency"`
	LossPower         float64 `json:"loss_power"`
}

func (c *Controller) pcsPage(w http.ResponseWriter, req *http.Request) {
	c.servePage(w, "pcs.html")
}

func (c *Controller) apiPcs(w http.ResponseWriter, req *http.Request) {
	// Single atomic read of the PCS state so every field in the response
	// comes from the same instant. Building the view from individual
	// Mode()/Power()/Current() calls would let a concurrent Transfer or Cut
	// interleave between reads and return a torn (half-grid/half-cut) view.
	v := c.pcs.View(1200, 120)
	writeJSON(w, http.StatusOK, pcsView{
		Mode:              v.Mode,
		Power:             v.Power,
		Current:           v.Current,
		Temp:              v.Temp,
		OverPower:         v.OverPower,
		OverCurrent:       v.OverCurrent,
		ProtectionTripped: v.ProtectionTripped,
		Efficiency:        c.pcs.Efficiency(v.Power),
		LossPower:         c.pcs.LossPower(v.Power),
	})
}

func (c *Controller) apiSwitch(w http.ResponseWriter, req *http.Request) {
	rackID := req.URL.Query().Get("rack")
	b := c.BMS(rackID)
	if b == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown rack"})
		return
	}
	if err := c.pcs.SwitchToGrid(b); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	c.audit.Mark("pcs", "switch", "switched to grid")
	_ = c.SaveAudit()
	writeJSON(w, http.StatusOK, map[string]string{"mode": string(c.pcs.Mode())})
}
