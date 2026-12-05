package brain

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/hackathon/playbot/internal/client"
)

func TestMapRESTMembership(t *testing.T) {
	m := NewMapModel(&client.GameStateInfo{
		Stores: []client.PublicStore{{Id: 52, Name: "Exchange"}, {Id: 23, Name: "Depot"}},
		Zones: []client.ZoneInfo{
			{Id: 1, Name: "North", Population: 260, StoreIds: []int64{52, 52, 999}},
			{Id: 2, Name: "South", Population: 140, StoreIds: []int64{52}},
			{Id: 3, Name: "West", Population: 90, StoreIds: []int64{}},
		},
	}, nil)
	m.SetGeo([]client.GeoStore{
		{Name: "Exchange", ShelfCapacity: 270, Zones: []string{"West"}},
		{Name: "Depot", Zones: []string{"North"}},
	})
	m.ObserveAuction(client.AuctionEvent{StoreName: "Exchange", ZoneNames: []string{"West"}, ShelfCapacity: 300})
	m.ObserveZoneStats(client.ZoneStatsEvent{Zones: []client.ZoneStat{{
		ZoneId: 3, ZoneName: "Legacy West", Population: 90,
		Stores: []client.StoreStat{{StoreId: 52, StoreName: "Depot", OwnerTeam: "Team Alpha"}},
	}}})

	exchange, depot := m.Outposts["Exchange"], m.Outposts["Depot"]
	if !m.MembershipComplete() || len(m.Outposts) != 2 || !slices.Equal(exchange.Zones, []string{"North", "South"}) ||
		exchange.Capacity != 300 || exchange.Owner != "Team Alpha" || depot.Owner != "" || len(m.Population) != 3 {
		t.Fatalf("unexpected map: exchange=%+v depot=%+v complete=%t", exchange, depot, m.MembershipComplete())
	}
	if demand, ok := demandByZones(m, depot); !ok || demand != 0 || len(depot.Zones) != 0 {
		t.Fatalf("explicitly empty memberships: depot=%+v demand=%v known=%t", depot, demand, ok)
	}
}

func TestGeometryFillsOnlyMissingMemberships(t *testing.T) {
	m := NewMapModel(&client.GameStateInfo{
		Stores: []client.PublicStore{{Id: 52, Name: "Exchange"}, {Id: 23, Name: "Depot"}},
		Zones: []client.ZoneInfo{
			{Id: 1, Name: "North", StoreIds: []int64{52}},
			{Id: 2, Name: "South", StoreIds: []int64{}},
			{Id: 3, Name: "West"},
		},
	}, nil)
	if m.MembershipComplete() {
		t.Fatal("omitted storeIds must leave membership incomplete")
	}
	m.SetGeo([]client.GeoStore{
		{Name: "Exchange", ShelfCapacity: 270, Zones: []string{"South", "West", "West"}},
		{Name: "Depot", Zones: []string{"North", "South"}},
	})
	if !m.MembershipComplete() || !slices.Equal(m.Outposts["Exchange"].Zones, []string{"North", "West"}) ||
		len(m.Outposts["Depot"].Zones) != 0 {
		t.Fatalf("geometry changed authoritative relationships: exchange=%+v depot=%+v",
			m.Outposts["Exchange"], m.Outposts["Depot"])
	}
}

func TestLoadMapWithoutGeometry(t *testing.T) {
	for _, tt := range []struct {
		name      string
		storeIds  string
		wantKnown bool
	}{
		{name: "SAP without geometry", storeIds: `,"storeIds":[52]`, wantKnown: true},
		{name: "legacy without geometry"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/game/state":
					fmt.Fprintf(w, `{"phase":"AUCTION","stores":[{"id":52,"name":"Exchange"}],"zones":[{"id":1,"name":"North","population":90%s}]}`, tt.storeIds)
				case "/suppliers":
					fmt.Fprint(w, `[{"id":1,"pricePerUnit":20}]`)
				case "/stores/52":
					fmt.Fprint(w, `{"id":52,"name":"Exchange","shelfCapacity":270}`)
				case "/game/map":
					if tt.wantKnown {
						t.Error("REST membership should be sufficient without fetching geometry")
					}
					fmt.Fprint(w, `{"mapId":1,"data":null}`)
				default:
					http.NotFound(w, r)
				}
			}))
			defer server.Close()
			m, err := LoadMap(context.Background(), client.New(server.URL, ""))
			if err != nil {
				t.Fatal(err)
			}
			o := m.Outposts["Exchange"]
			if o == nil || o.Capacity != 270 || m.MembershipComplete() != tt.wantKnown || len(m.Suppliers) != 1 || m.Phase != "AUCTION" {
				t.Fatalf("unexpected map: outpost=%+v complete=%t suppliers=%v phase=%s", o, m.MembershipComplete(), m.Suppliers, m.Phase)
			}
			if !tt.wantKnown {
				if _, known := demandByZones(m, o); known {
					t.Fatal("missing membership should allow valuation fallback")
				}
				m.ObserveAuction(client.AuctionEvent{StoreName: "Exchange", ZoneNames: []string{"North"}})
			}
			if !m.MembershipComplete() || !slices.Equal(o.Zones, []string{"North"}) {
				t.Fatalf("membership could not be resolved: %+v", o)
			}
		})
	}
}
