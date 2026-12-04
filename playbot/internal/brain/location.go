package brain

import (
	"context"
	"log/slog"

	"github.com/hackathon/playbot/internal/client"
)

// Ce știm despre locații. Parte comună.
//
// Apartenența avanposturilor la zone poate veni din patru locuri:
//   - GET /game/state (zones[].storeIds), înainte de licitație, pentru toate;
//   - GET /game/map, înainte de licitație (doar pentru hărți cu geometrie);
//   - evenimentul auction, pentru avanpostul scos la licitație;
//   - evenimentul zone-stats, pentru toate, dar abia în PLAYING.

// UnknownOwner marchează un avanpost vândut cuiva pe care încă nu îl știm.
const UnknownOwner = "?"

// Outpost este un avanpost și ce știm despre el.
type Outpost struct {
	ID        int64
	Name      string
	Capacity  int      // 0 = necunoscută
	Zones     []string // gol cât timp nu le știm
	Owner     string   // gol = fără proprietar
	Offered   bool     // a fost scos la licitație (poate fi chiar cel curent)
	Auctioned bool     // runda lui s-a încheiat
}

// MapModel este harta, așa cum o știm acum. Nu e sigur pentru acces concurent.
type MapModel struct {
	Population map[string]int // zonă -> populație
	Outposts   map[string]*Outpost
	Suppliers  []client.Supplier
	Settings   client.AuctionSettings
	Teams      int    // echipe din joc
	Phase      string // faza în care era jocul când am citit harta
}

// NewMapModel construiește harta din GET /game/state și GET /suppliers.
func NewMapModel(state *client.GameStateInfo, suppliers []client.Supplier) *MapModel {
	m := &MapModel{
		Population: make(map[string]int),
		Outposts:   make(map[string]*Outpost),
		Suppliers:  suppliers,
		Settings:   state.AuctionSettings,
		Teams:      len(state.TeamDisplayNames),
		Phase:      state.Phase,
	}
	// În LOBBY și FINISHED proprietarii pot fi rămași de la meciul anterior.
	running := state.Phase == "AUCTION" || state.Phase == "PLAYING"
	byID := make(map[int64]*Outpost, len(state.Stores))
	for _, s := range state.Stores {
		o := &Outpost{ID: s.Id, Name: s.Name}
		if running && s.Owner != "" {
			o.Owner, o.Auctioned = s.Owner, true
		}
		m.Outposts[s.Name] = o
		byID[s.Id] = o
	}
	for _, z := range state.Zones {
		m.Population[z.Name] = z.Population
		for _, id := range z.StoreIds {
			if o := byID[id]; o != nil {
				o.Zones = append(o.Zones, z.Name)
			}
		}
	}
	return m
}

// SetGeo completează zonele și capacitățile din geometria hărții.
func (m *MapModel) SetGeo(stores []client.GeoStore) {
	for _, g := range stores {
		if o := m.Outposts[g.Name]; o != nil {
			o.Zones = g.Zones
			if g.ShelfCapacity > 0 {
				o.Capacity = g.ShelfCapacity
			}
		}
	}
}

// ObserveAuction reține ce aflăm dintr-un eveniment de licitație.
func (m *MapModel) ObserveAuction(ev client.AuctionEvent) {
	o := m.Outposts[ev.StoreName]
	if o == nil {
		return
	}
	o.Offered = true
	if len(ev.ZoneNames) > 0 {
		o.Zones = ev.ZoneNames
	}
	if ev.ShelfCapacity > 0 {
		o.Capacity = ev.ShelfCapacity
	}
	if ev.Status != "CLOSED" {
		return
	}
	o.Auctioned = true
	// currentLeader e cea mai mare ofertă, nu neapărat câștigătorul.
	switch ev.WinOutcome {
	case "HIGH_BIDDER":
		o.Owner = ev.CurrentLeader
	case "FALLBACK":
		o.Owner = UnknownOwner
	}
}

// ObserveZoneStats ia apartenența completă și proprietarii (în PLAYING).
func (m *MapModel) ObserveZoneStats(ev client.ZoneStatsEvent) {
	zones := make(map[string][]string)
	for _, z := range ev.Zones {
		m.Population[z.ZoneName] = z.Population
		for _, s := range z.Stores {
			zones[s.StoreName] = append(zones[s.StoreName], z.ZoneName)
			if o := m.Outposts[s.StoreName]; o != nil {
				o.Owner = s.OwnerTeam
			}
		}
	}
	for name, z := range zones {
		if o := m.Outposts[name]; o != nil {
			o.Zones = z
		}
	}
}

// MembershipComplete spune dacă știm zonele tuturor avanposturilor.
func (m *MapModel) MembershipComplete() bool {
	for _, o := range m.Outposts {
		if len(o.Zones) == 0 {
			return false
		}
	}
	return len(m.Outposts) > 0
}

// LoadMap citește de la server tot ce se poate afla despre hartă.
func LoadMap(ctx context.Context, c *client.Client) (*MapModel, error) {
	state, err := c.GetGameState(ctx)
	if err != nil {
		return nil, err
	}
	suppliers, err := c.GetSuppliers(ctx)
	if err != nil {
		return nil, err
	}
	m := NewMapModel(state, suppliers)

	// Geometria e un bonus: fără ea aflăm zonele pe parcurs.
	if info, err := c.GetMap(ctx); err != nil {
		slog.Warn("harta: nu am putut citi geometria", "err", err)
	} else if info.Data != nil {
		m.SetGeo(info.Data.Stores)
	}

	for _, o := range m.Outposts {
		if o.Capacity > 0 {
			continue
		}
		detail, err := c.GetStore(ctx, o.ID)
		if err != nil {
			slog.Warn("harta: nu am putut citi avanpostul", "name", o.Name, "err", err)
			continue
		}
		o.Capacity = detail.ShelfCapacity
	}
	return m, nil
}
