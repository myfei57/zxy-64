package console

import (
	"net/http"
	"strconv"
)

func (c *Controller) apiSetThermalBaseline(w http.ResponseWriter, req *http.Request) {
	value, err := strconv.ParseFloat(req.URL.Query().Get("value"), 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid value"})
		return
	}
	c.thermal.UpdateBaseline(value)
	writeJSON(w, http.StatusOK, map[string]float64{"baseline": c.thermal.CurrentBaseline()})
}

func (c *Controller) apiReplaceCells(w http.ResponseWriter, req *http.Request) {
	r := c.rackByID(req.URL.Query().Get("rack"))
	if r == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown rack"})
		return
	}
	cells, err := strconv.Atoi(req.URL.Query().Get("cells"))
	if err != nil || cells <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid cells"})
		return
	}
	rating, err := strconv.ParseFloat(req.URL.Query().Get("rating"), 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid rating"})
		return
	}
	r.ReplaceCells(cells, rating)
	// A fresh cell rating is the new derate baseline. Refresh the thermal
	// baseline immediately so subsequent derating uses the latest rating
	// instead of the pre-replacement value — otherwise a normal operating
	// temperature is judged against the old, lower baseline and clamps charge.
	if rating > 0 {
		c.thermal.UpdateBaseline(rating)
	}
	c.audit.Mark("rack", r.ID, "cells replaced")
	_ = c.SaveAudit()
	writeJSON(w, http.StatusOK, map[string]any{
		"cells":    r.CellCount(),
		"baseline": c.thermal.CurrentBaseline(),
	})
}

func (c *Controller) apiSetVoltageOK(w http.ResponseWriter, req *http.Request) {
	item := c.BMS(req.URL.Query().Get("rack"))
	if item == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown rack"})
		return
	}
	ok, err := strconv.ParseBool(req.URL.Query().Get("value"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid value"})
		return
	}
	item.SetVoltageOK(ok)
	writeJSON(w, http.StatusOK, map[string]bool{"voltage_ok": item.VoltageOK()})
}

func (c *Controller) apiSetGridLimit(w http.ResponseWriter, req *http.Request) {
	value, err := strconv.ParseFloat(req.URL.Query().Get("value"), 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid value"})
		return
	}
	c.grid.SetLimit(value)
	writeJSON(w, http.StatusOK, map[string]float64{"limit": c.grid.Limit()})
}

func (c *Controller) apiSetGridConnected(w http.ResponseWriter, req *http.Request) {
	value, err := strconv.ParseBool(req.URL.Query().Get("value"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid value"})
		return
	}
	c.grid.SetConnected(value)
	writeJSON(w, http.StatusOK, map[string]bool{"connected": c.grid.Connected()})
}

func (c *Controller) apiSetPcsTemp(w http.ResponseWriter, req *http.Request) {
	value, err := strconv.ParseFloat(req.URL.Query().Get("value"), 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid value"})
		return
	}
	c.pcs.SetTemp(value)
	writeJSON(w, http.StatusOK, map[string]float64{"temp": c.pcs.Temp()})
}

func (c *Controller) apiBalanceReset(w http.ResponseWriter, req *http.Request) {
	c.balance.Reset()
	writeJSON(w, http.StatusOK, map[string]bool{"done": c.balance.Done()})
}
