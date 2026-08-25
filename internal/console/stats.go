package console

import "net/http"

type statsView struct {
	TotalRacks  int     `json:"total_racks"`
	TotalCells  int     `json:"total_cells"`
	AverageSOC  float64 `json:"average_soc"`
	AverageHealth float64 `json:"average_health"`
	TotalFaults int     `json:"total_faults"`
}

func (c *Controller) apiStats(w http.ResponseWriter, req *http.Request) {
	totalCells := 0
	socSum := 0.0
	healthSum := 0
	faults := 0
	for _, r := range c.racks {
		totalCells += r.CellCount()
		socSum += r.SOC
		item := c.BMS(r.ID)
		if item != nil {
			healthSum += item.HealthScore()
			faults += item.FaultCount()
		}
	}
	averageSOC := 0.0
	averageHealth := 0.0
	if len(c.racks) > 0 {
		averageSOC = socSum / float64(len(c.racks))
		averageHealth = float64(healthSum) / float64(len(c.racks))
	}
	writeJSON(w, http.StatusOK, statsView{
		TotalRacks:    len(c.racks),
		TotalCells:    totalCells,
		AverageSOC:    averageSOC,
		AverageHealth: averageHealth,
		TotalFaults:   faults,
	})
}
