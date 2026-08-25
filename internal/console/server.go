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
	"batterystore/internal/store"
	"batterystore/internal/temp"
)

type Controller struct {
	store     *store.FileStore
	namespace *ns.Namespace
	station   *ns.Station
	racks     []*rack.Rack
	bmsByRack map[string]*bms.BMS
	pcs       *pcs.PCS
	thermal   *temp.Thermal
	grid      *grid.Grid
	soc       *soc.Soc
	balance   *balance.Balance
	quota     *quota.Quota
	audit     *audit.Audit
	fire      *fire.Fire
	mapping   *rack.Mapping
	webDir    string
}

func NewController(webDir, dataDir string) (*Controller, error) {
	fileStore, err := store.NewFileStore(dataDir)
	if err != nil {
		return nil, err
	}
	racks := []*rack.Rack{
		rack.New(1, 12),
		rack.New(2, 12),
		rack.New(3, 12),
	}
	bmsByRack := map[string]*bms.BMS{}
	for _, r := range racks {
		item := bms.New()
		item.Confirm()
		bmsByRack[r.ID] = item
	}
	thermal := temp.NewThermal(3.2)
	p := pcs.New()
	p.BindThermal(thermal)
	station := ns.NewStation(ns.New("station-1", "BatteryStore"))
	c := &Controller{
		store:     fileStore,
		namespace: ns.New("station-1", "BatteryStore"),
		station:   station,
		racks:     racks,
		bmsByRack: bmsByRack,
		pcs:       p,
		thermal:   thermal,
		grid:      grid.New(1000),
		soc:       soc.NewSoc(),
		balance:   balance.New(),
		quota:     quota.New(5000, 5000),
		audit:     audit.New(),
		fire:      fire.New(),
		mapping:   rack.NewMapping(racks),
		webDir:    webDir,
	}
	c.balance.Run()
	for _, r := range racks {
		c.station.AddRack(r.ID)
	}
	_ = c.LoadAudit()
	return c, nil
}

func (c *Controller) Router() http.Handler {
	r := newRouter(c)
	return r
}

func (c *Controller) BMS(rackID string) *bms.BMS {
	if item, ok := c.bmsByRack[rackID]; ok {
		return item
	}
	return nil
}

func (c *Controller) PCS() *pcs.PCS {
	return c.pcs
}

func (c *Controller) Thermal() *temp.Thermal {
	return c.thermal
}

func (c *Controller) Grid() *grid.Grid {
	return c.grid
}

func (c *Controller) Soc() *soc.Soc {
	return c.soc
}

func (c *Controller) Balance() *balance.Balance {
	return c.balance
}

func (c *Controller) Quota() *quota.Quota {
	return c.quota
}

func (c *Controller) Audit() *audit.Audit {
	return c.audit
}

func (c *Controller) Fire() *fire.Fire {
	return c.fire
}

func (c *Controller) Mapping() *rack.Mapping {
	return c.mapping
}

func (c *Controller) Racks() []*rack.Rack {
	return c.racks
}

func (c *Controller) Store() *store.FileStore {
	return c.store
}

func (c *Controller) Namespace() *ns.Namespace {
	return c.namespace
}

func (c *Controller) Station() *ns.Station {
	return c.station
}
