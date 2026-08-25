package bms

import "batterystore/internal/rack"

func (b *BMS) RouteAlarm(mapping *rack.Mapping, physicalID string) (int, bool) {
	return mapping.Resolve(physicalID)
}
