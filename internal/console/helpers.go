package console

import "batterystore/internal/rack"

func (c *Controller) rackByID(id string) *rack.Rack {
	for _, r := range c.racks {
		if r.ID == id {
			return r
		}
	}
	return nil
}
