package client

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestWorldEndpoints(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/game/state":
			fmt.Fprint(w, `{"phase":"AUCTION","tick":0,
				"auctionSettings":{"startingBalance":75000,"roundDurationSeconds":6,"pollIntervalMs":250,"bidCooldownMs":500,"maxStoresPerTeam":2,"minBid":1,"maxBid":90000},
				"teamDisplayNames":{"Team Alpha":"House Alpha"},
				"stores":[{"id":51,"name":"Exchange","rating":3.4,"owner":"Team Alpha"},{"id":72,"name":"Depot","rating":3,"owner":null}],
				"zones":[{"id":5,"name":"North","population":260,"storeIds":[51,72]},{"id":6,"name":"South","population":140,"storeIds":[]},{"id":7,"name":"West","population":90}]}`)
		case "/stores/51":
			fmt.Fprint(w, `{"id":51,"name":"Exchange","rating":3.4,"owner":"Team Alpha","shelfCapacity":270,"inventory":null}`)
		case "/game/map":
			fmt.Fprint(w, `{"mapId":4,"data":{"stores":[{"name":"Exchange","shelfCapacity":270,"zones":["North"],"lng":1.2,"lat":2.3}]}}`)
		default:
			http.NotFound(w, req)
		}
	}))
	defer server.Close()
	c := New(server.URL, "")
	ctx := context.Background()

	state, err := c.GetGameState(ctx)
	if err != nil {
		t.Fatal(err)
	}
	wantSettings := AuctionSettings{
		StartingBalance: 75000, RoundDurationSeconds: 6, PollIntervalMs: 250,
		BidCooldownMs: 500, MaxStoresPerTeam: 2, MinBid: 1, MaxBid: 90000,
	}
	wantStores := []PublicStore{
		{Id: 51, Name: "Exchange", Rating: 3.4, Owner: "Team Alpha"},
		{Id: 72, Name: "Depot", Rating: 3},
	}
	wantZones := []ZoneInfo{
		{Id: 5, Name: "North", Population: 260, StoreIds: []int64{51, 72}},
		{Id: 6, Name: "South", Population: 140, StoreIds: []int64{}},
		{Id: 7, Name: "West", Population: 90},
	}
	if state.Phase != "AUCTION" || state.Tick != 0 || state.AuctionSettings != wantSettings ||
		state.TeamDisplayNames["Team Alpha"] != "House Alpha" ||
		!reflect.DeepEqual(state.Stores, wantStores) || !reflect.DeepEqual(state.Zones, wantZones) {
		t.Fatalf("unexpected game state: %+v", state)
	}

	store, err := c.GetStore(ctx, 51)
	if err != nil || *store != (StoreDetail{PublicStore: wantStores[0], ShelfCapacity: 270}) {
		t.Fatalf("unexpected store: %+v, %v", store, err)
	}
	geo, err := c.GetMap(ctx)
	wantGeo := []GeoStore{{Name: "Exchange", ShelfCapacity: 270, Zones: []string{"North"}}}
	if err != nil || geo.MapId == nil || *geo.MapId != 4 || geo.Data == nil || !reflect.DeepEqual(geo.Data.Stores, wantGeo) {
		t.Fatalf("unexpected map: %+v, %v", geo, err)
	}
}
