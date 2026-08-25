package verifycase

import (
	"testing"

	"batterystore/internal/bms"
	"batterystore/internal/rack"
)

func TestBtRackMappingFresh(t *testing.T) {
	r := rack.New(1, 12)
	m := rack.NewMapping([]*rack.Rack{r})
	b := bms.New()
	if n, ok := b.RouteAlarm(m, r.ID); !ok || n != 1 {
		t.Fatalf("expected initial number 1, got %d ok=%v", n, ok)
	}
	m.Renumber(r.ID, 2)
	if n, ok := b.RouteAlarm(m, r.ID); !ok || n != 2 {
		t.Fatalf("expected refreshed number 2, got %d ok=%v", n, ok)
	}
}
