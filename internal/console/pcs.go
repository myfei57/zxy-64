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
	writeJSON(w, http.StatusOK, pcsView{
		Mode:              string(c.pcs.Mode()),
		Power:             c.pcs.Power(),
		Current:           c.pcs.Current(),
		Temp:              c.pcs.Temp(),
		OverPower:         c.pcs.OverPower(1200),
		OverCurrent:       c.pcs.OverCurrent(120),
		ProtectionTripped: c.pcs.ProtectionTripped(1200, 120),
		Efficiency:        c.pcs.Efficiency(c.pcs.Power()),
		LossPower:         c.pcs.LossPower(c.pcs.Power()),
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
