package console

import (
	"net/http"

	"batterystore/internal/audit"
	"batterystore/internal/balance"
	"batterystore/internal/bms"
	"batterystore/internal/fire"
	"batterystore/internal/grid"
	"batterystore/internal/ns"
	"batterystore/internal/pcs"
	"batterystore/internal/quota"
	"batterystore/internal/rack"
	"batterystore/internal/soc"
	"batterystore/internal/temp"
)

type stationStatus struct {
	Station  ns.Snapshot        `json:"station"`
	Racks    []rack.Snapshot    `json:"racks"`
	BMS      []bms.Snapshot     `json:"bms"`
	PCS      pcs.Snapshot       `json:"pcs"`
	Thermal  temp.Snapshot      `json:"thermal"`
	Grid     grid.Snapshot      `json:"grid"`
	SOC      soc.Snapshot       `json:"soc"`
	Balance  balance.Snapshot   `json:"balance"`
	Quota    quota.Snapshot     `json:"quota"`
	Fire     fire.Snapshot      `json:"fire"`
	Audit    audit.Snapshot     `json:"audit"`
}

func (c *Controller) apiStatus(w http.ResponseWriter, req *http.Request) {
	racks := make([]rack.Snapshot, 0, len(c.racks))
	bmsSnapshots := make([]bms.Snapshot, 0, len(c.racks))
	for _, r := range c.racks {
		racks = append(racks, r.Snapshot())
		if item := c.BMS(r.ID); item != nil {
			bmsSnapshots = append(bmsSnapshots, item.Snapshot())
		}
	}
	writeJSON(w, http.StatusOK, stationStatus{
		Station: c.station.Snapshot(),
		Racks:   racks,
		BMS:     bmsSnapshots,
		PCS:     c.pcs.Snapshot(),
		Thermal: c.thermal.Snapshot(),
		Grid:    c.grid.Snapshot(),
		SOC:     c.soc.Snapshot(),
		Balance: c.balance.Snapshot(),
		Quota:   c.quota.Snapshot(),
		Fire:    c.fire.Snapshot(),
		Audit:   c.audit.Snapshot(),
	})
}
