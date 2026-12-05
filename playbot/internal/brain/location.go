package brain

import (
	"context"
	"log/slog"
	"slices"

	"github.com/hackathon/playbot/internal/client"
)

// Ce știm despre locații. Parte comună.
//
// GET /game/state stabilește apartenența. Geometria și evenimentele
// completează doar zonele fără storeIds în răspunsul REST.

// UnknownOwner marchează un avanpost vândut cuiva pe care încă nu îl știm.
const UnknownOwner = "?"

// Outpost este un avanpost și ce știm despre el.
type Outpost struct {
	ID        int64
	Name      string
	Capacity  int // 0 = necunoscută
	Zones     []string
	Owner     string // gol = fără proprietar
	Offered   bool   // a fost scos la licitație (poate fi chiar cel curent)
	Auctioned bool   // runda lui s-a încheiat

	membershipKnown bool // lista poate fi cunoscută și goală
}

// MapModel este harta, așa cum o știm acum. Nu e sigur pentru acces concurent.
type MapModel struct {
	Population map[string]int // zonă -> populație
	Outposts   map[string]*Outpost
	Suppliers  []client.Supplier
	Settings   client.AuctionSettings
	Teams      int    // echipe din joc
	Phase      string // faza în care era jocul când am citit harta

	outpostsByID           map[int64]*Outpost
	zoneNamesByID          map[int64]string
	restZones              map[string]bool
	restMembershipComplete bool
}

// NewMapModel construiește harta din GET /game/state și GET /suppliers.
func NewMapModel(state *client.GameStateInfo, suppliers []client.Supplier) *MapModel {
	m := &MapModel{
		Population:             make(map[string]int),
		Outposts:               make(map[string]*Outpost),
		Suppliers:              suppliers,
		Settings:               state.AuctionSettings,
		Teams:                  len(state.TeamDisplayNames),
		Phase:                  state.Phase,
		outpostsByID:           make(map[int64]*Outpost),
		zoneNamesByID:          make(map[int64]string),
		restZones:              make(map[string]bool),
		restMembershipComplete: state.Zones != nil,
	}
	// În LOBBY și FINISHED proprietarii pot fi rămași de la meciul anterior.
	running := state.Phase == "AUCTION" || state.Phase == "PLAYING"
	for _, s := range state.Stores {
		o := &Outpost{ID: s.Id, Name: s.Name}
		if running && s.Owner != "" {
			o.Owner, o.Auctioned = s.Owner, true
		}
		m.Outposts[s.Name] = o
		if s.Id > 0 {
			m.outpostsByID[s.Id] = o
		}
	}
	for _, z := range state.Zones {
		m.Population[z.Name] = z.Population
		if z.Id > 0 {
			m.zoneNamesByID[z.Id] = z.Name
		}
		if z.StoreIds == nil {
			m.restMembershipComplete = false
			continue
		}
		m.restZones[z.Name] = true
		for _, id := range z.StoreIds {
			if o := m.outpostsByID[id]; o != nil && !slices.Contains(o.Zones, z.Name) {
				o.Zones = append(o.Zones, z.Name)
			}
		}
	}
	if m.restMembershipComplete {
		for _, o := range m.Outposts {
			o.membershipKnown = true
		}
	}
	return m
}

// SetGeo completează apartenența și capacitățile care încă lipsesc.
func (m *MapModel) SetGeo(stores []client.GeoStore) {
	for _, g := range stores {
		if o := m.Outposts[g.Name]; o != nil {
			if !o.membershipKnown {
				m.setFallbackZones(o, g.Zones)
			}
			if o.Capacity == 0 && g.ShelfCapacity > 0 {
				o.Capacity = g.ShelfCapacity
			}
		}
	}
}

// setFallbackZones păstrează relațiile REST, inclusiv excluderea din zonele
// care au trimis explicit o listă goală.
func (m *MapModel) setFallbackZones(o *Outpost, zones []string) {
	if m.restMembershipComplete || zones == nil {
		return
	}
	var combined []string
	for _, name := range o.Zones {
		if m.restZones[name] {
			combined = append(combined, name)
		}
	}
	complete := true
	for _, name := range zones {
		if _, exists := m.Population[name]; !exists {
			complete = false
		} else if !m.restZones[name] && !slices.Contains(combined, name) {
			combined = append(combined, name)
		}
	}
	o.Zones, o.membershipKnown = combined, complete
}

// ObserveAuction reține ce aflăm dintr-un eveniment de licitație.
func (m *MapModel) ObserveAuction(ev client.AuctionEvent) {
	o := m.Outposts[ev.StoreName]
	if o == nil {
		return
	}
	o.Offered = true
	m.setFallbackZones(o, ev.ZoneNames)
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
	zones := make(map[*Outpost][]string)
	for _, z := range ev.Zones {
		name := m.zoneNamesByID[z.ZoneId]
		if name == "" {
			name = z.ZoneName
		}
		m.Population[name] = z.Population
		for _, s := range z.Stores {
			o := m.outpostsByID[s.StoreId]
			if s.StoreId == 0 {
				o = m.Outposts[s.StoreName]
			}
			if o != nil {
				zones[o] = append(zones[o], name)
				o.Owner = s.OwnerTeam
			}
		}
	}
	for o, memberships := range zones {
		m.setFallbackZones(o, memberships)
	}
}

// MembershipComplete spune dacă știm zonele tuturor avanposturilor.
func (m *MapModel) MembershipComplete() bool {
	for _, o := range m.Outposts {
		if !o.membershipKnown {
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

	if !m.restMembershipComplete {
		geoCtx, cancel := context.WithTimeout(ctx, requestTimeout)
		info, err := c.GetMap(geoCtx)
		cancel()
		if err != nil {
			slog.Warn("harta: nu am putut citi geometria", "err", err)
		} else if info.Data != nil {
			m.SetGeo(info.Data.Stores)
		}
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
