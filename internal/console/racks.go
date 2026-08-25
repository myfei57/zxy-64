package console

import (
	"net/http"
)

type rackView struct {
	ID            string  `json:"id"`
	Number        int     `json:"number"`
	SOC           float64 `json:"soc"`
	Temp          float64 `json:"temp"`
	Rating        float64 `json:"rating"`
	Cells         int     `json:"cells"`
	Spread        float64 `json:"spread"`
	Ready         bool    `json:"ready"`
	OverTemp      bool    `json:"over_temp"`
	UnderVoltage  bool    `json:"under_voltage"`
	SpreadAlarm   bool    `json:"spread_alarm"`
	LowSOC        bool    `json:"low_soc"`
}

func (c *Controller) racksPage(w http.ResponseWriter, req *http.Request) {
	c.servePage(w, "racks.html")
}

func (c *Controller) apiRacks(w http.ResponseWriter, req *http.Request) {
	views := make([]rackView, 0, len(c.racks))
	for _, r := range c.racks {
		b := c.BMS(r.ID)
		ready := false
		if b != nil {
			ready = b.Ready()
		}
		views = append(views, rackView{
			ID:           r.ID,
			Number:       r.Number,
			SOC:          r.SOC,
			Temp:         r.HighestTemp(),
			Rating:       r.Rating,
			Cells:        r.CellCount(),
			Spread:       r.Spread(),
			Ready:        ready,
			OverTemp:     r.OverTempAlarm(45),
			UnderVoltage: r.UnderVoltageAlarm(2.8),
			SpreadAlarm:  r.SpreadAlarm(0.2),
			LowSOC:       r.LowSOCAlarm(10),
		})
	}
	writeJSON(w, http.StatusOK, views)
}
