package console

import (
	"net/http"
	"strconv"
)

func (c *Controller) apiPowerOperation(w http.ResponseWriter, req *http.Request) {
	target, err := strconv.ParseFloat(req.URL.Query().Get("target"), 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid target"})
		return
	}
	mode := req.URL.Query().Get("mode")
	var power float64
	switch mode {
	case "charge":
		power = c.pcs.ChargePower(target)
	case "discharge":
		power = c.pcs.DischargePower(target)
	case "idle":
		power = c.pcs.IdlePower()
	default:
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid mode"})
		return
	}
	c.audit.Mark("pcs", mode, "power operation")
	_ = c.SaveAudit()
	writeJSON(w, http.StatusOK, map[string]float64{"power": power})
}
