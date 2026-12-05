package main

import (
	"math"
	"testing"

	"github.com/hackathon/playbot/internal/client"
)

var strong = []string{"analist", "razboinic", "vanator"}

func TestStrongProfilesLoadButStayOutOfDefaultSeats(t *testing.T) {
	for _, name := range strong {
		p, err := loadProfile(name)
		if err != nil {
			t.Fatal(err)
		}
		if !p.Auction.Quality || !p.Price.Optimal || !p.Supply.FromDemand {
			t.Errorf("%s: %+v", name, p)
		}
		for _, seat := range profileNames() {
			if seat == name {
				t.Errorf("%s nu trebuie să ocupe locuri implicit", name)
			}
		}
	}
}

func TestStoreScores(t *testing.T) {
	state := &client.GameStateInfo{
		Stores: []client.PublicStore{{Id: 1, Name: "A"}, {Id: 2, Name: "B"}, {Id: 3, Name: "C"}},
		Zones: []client.ZoneInfo{
			{Population: 900, StoreIds: []int64{1}},
			{Population: 600, StoreIds: []int64{2, 3}},
		},
	}
	got := storeScores(state)
	if math.Abs(got["A"]-1.8) > 1e-9 || math.Abs(got["B"]-0.6) > 1e-9 {
		t.Errorf("%v", got)
	}
	state.Zones = nil
	if got := storeScores(state); got["A"] != 1 || got["C"] != 1 {
		t.Errorf("fără zone: %v", got)
	}
}

func TestQualityBid(t *testing.T) {
	p := AuctionProfile{Fraction: 0.25, MaxStores: 2, AllAtOnce: true, Quality: true, MinQuality: 0.9}
	base := situation{roundNo: 1, maxStores: 2, cash: 100000, timeLeft: 1, minBid: 1, quality: 1.5}
	for _, c := range []struct {
		quality float64
		late    bool
		want    int64
	}{{1.5, false, 37500}, {5, false, 50000}, {0.8, false, 0}, {0.5, true, 12500}} {
		s := base
		s.quality, s.late = c.quality, c.late
		if got := nextBid(p, s); got != c.want {
			t.Errorf("nota %v, final %v: %d, așteptat %d", c.quality, c.late, got, c.want)
		}
	}
}

func TestSmartPriceAndUnits(t *testing.T) {
	plain, cheap := PriceProfile{Optimal: true}, PriceProfile{Optimal: true, Discount: 0.1}
	if got := smartPrice(plain, 65, 19, 135, 100); got != 42 {
		t.Errorf("preț de profit: %d", got)
	}
	if got := smartPrice(plain, 65, 19, 135, 20); got != 56 {
		t.Errorf("marfă puțină: %d", got)
	}
	if got := smartPrice(cheap, 65, 19, 135, 100); got != 38 {
		t.Errorf("cu reducere: %d", got)
	}
	if got := smartUnits(plain, 65, 19, 135, 0, 100, 20); got != 48 {
		t.Errorf("unități: %d", got)
	}
	if got := smartUnits(plain, 65, 19, 135, 248, 300, 20); got != 38 {
		t.Errorf("cu surplus în stoc: %d", got)
	}
	zones := []client.ZoneStat{{Population: 300, Stores: []client.StoreStat{
		{StoreId: 1, Rating: 3, OwnerTeam: "noi"}, {StoreId: 2, Rating: 3, OwnerTeam: "ei"}, {StoreId: 3, Rating: 3}}}}
	if got := storeDemand(1, zones); got != 225 {
		t.Errorf("cerere: %v", got)
	}
}
