package brain

import (
	"encoding/json"
	"math"
	"os"
	"slices"
	"testing"

	"github.com/hackathon/playbot/internal/client"
)

// localMap reconstruiește harta locală din fișierele din repository.
func localMap(t testing.TB, teams int) *MapModel {
	t.Helper()
	raw, err := os.ReadFile("../../../player-console/assets/stores-geo.json")
	if err != nil {
		t.Fatal(err)
	}
	var geo []client.GeoStore
	if err := json.Unmarshal(raw, &geo); err != nil {
		t.Fatal(err)
	}
	state := &client.GameStateInfo{
		Phase:            "LOBBY",
		AuctionSettings:  client.AuctionSettings{MaxStoresPerTeam: 2},
		TeamDisplayNames: map[string]string{},
	}
	for i := range teams {
		state.TeamDisplayNames[string(rune('A'+i))] = ""
	}
	for name, pop := range map[string]int{
		"Sandsong Ridge": 450, "Flint Ridge": 350, "Sandgrouse Basin": 400, "Sunflare Refuge": 390,
		"Hoopoe Ridge": 290, "Aloe Refuge": 220, "Drywell Refuge": 290, "Suncrest Reach": 290,
	} {
		state.Zones = append(state.Zones, client.ZoneInfo{Name: name, Population: pop})
	}
	for i, g := range geo {
		state.Stores = append(state.Stores, client.PublicStore{Id: int64(i + 1), Name: g.Name})
	}
	var suppliers []client.Supplier
	for _, price := range []int64{23, 18, 22, 19, 23, 24, 24} {
		suppliers = append(suppliers, client.Supplier{PricePerUnit: price})
	}
	m := NewMapModel(state, suppliers)
	m.SetGeo(geo)
	return m
}

func near(t *testing.T, what string, got, want, tolerance float64) {
	t.Helper()
	if math.Abs(got-want) > tolerance {
		t.Errorf("%s = %.1f, așteptat %.1f", what, got, want)
	}
}

// Cu 20 de echipe toate avanposturile se vând; durată mare => cost aproape 18.
var crowded = ValuationParams{ContractDuration: 100000, PlayingTicks: 601}

// noGeometry este cazul de concurs: avem capacitățile rafturilor, dar nu și zonele.
func noGeometry(t *testing.T, teams int) *MapModel {
	t.Helper()
	m := localMap(t, teams)
	for _, o := range m.Outposts {
		o.Zones = nil
		o.membershipKnown = false
	}
	return m
}

func offer(m *MapModel, name string, zones ...string) Estimate {
	m.ObserveAuction(client.AuctionEvent{StoreName: name, Status: "OPEN", ZoneNames: zones})
	return EstimateOutpost(m, name, crowded)
}

func TestNoGeometryBeforeAnyRound(t *testing.T) {
	all := EstimateAll(noGeometry(t, 20), crowded)
	if len(all) != 24 {
		t.Fatalf("avanposturi evaluate: %d", len(all))
	}
	for _, e := range all {
		if e.Level != LevelCapacity || e.Quality < 0.7 || e.Quality > 1.3 {
			t.Errorf("%s: nivel %v, calitate %.2f", e.Name, e.Level, e.Quality)
		}
	}
}

func TestNoGeometryJudgesFirstRounds(t *testing.T) {
	// Harta reală: Malachite are M = 300, Duneshade 82,5, iar media e 167,5.
	good := offer(noGeometry(t, 20), "Malachite Salt Shop", "Sandsong Ridge", "Flint Ridge")
	if good.Level != LevelZones {
		t.Fatalf("nivel %v", good.Level)
	}
	near(t, "M Malachite", good.MaxDemand, 294, 3)
	near(t, "calitate Malachite", good.Quality, 1.76, 0.05)

	poor := offer(noGeometry(t, 20), "Duneshade Trade Depot", "Aloe Refuge")
	near(t, "M Duneshade", poor.MaxDemand, 95, 3)
	if poor.Quality >= 0.7 {
		t.Errorf("Duneshade ar trebui să fie slab, calitate %.2f", poor.Quality)
	}
}

// Cu zones[].storeIds din GET /game/state estimările trebuie să fie, înainte de
// prima rundă, aceleași ca atunci când avem geometria completă.
func TestZoneStoreIdsGiveFullMembership(t *testing.T) {
	var state client.GameStateInfo
	raw := `{"phase":"AUCTION","auctionSettings":{"maxStoresPerTeam":2},
		"teamDisplayNames":{"A":"","B":""},
		"stores":[{"id":7,"name":"Unu"},{"id":9,"name":"Doi"}],
		"zones":[{"id":1,"name":"Nord","population":400,"storeIds":[7,9]},
		         {"id":2,"name":"Sud","population":200,"storeIds":[9,99]}]}`
	if err := json.Unmarshal([]byte(raw), &state); err != nil {
		t.Fatal(err)
	}
	m := NewMapModel(&state, []client.Supplier{{PricePerUnit: 18}})
	if !m.MembershipComplete() {
		t.Fatal("zonele ar trebui să fie cunoscute pentru toate avanposturile")
	}
	for name, want := range map[string][]string{"Unu": {"Nord"}, "Doi": {"Nord", "Sud"}} {
		if got := m.Outposts[name].Zones; !slices.Equal(got, want) {
			t.Errorf("%s: zone %v, așteptat %v", name, got, want)
		}
	}
	if e := EstimateOutpost(m, "Doi", crowded); e.Level != LevelZones {
		t.Errorf("nivel %v", e.Level)
	}
}

// Cu 4 echipe se vând doar 8 avanposturi; vecinii se numără dintre cumpărători.
func TestNoGeometryFewTeams(t *testing.T) {
	// Cu geometria completă: Sandfire M = 338, Badlands M = 592.
	m := noGeometry(t, 4)
	near(t, "M Sandfire", offer(m, "Sandfire Exchange", "Sandsong Ridge").MaxDemand, 338, 50)
	near(t, "M Badlands", offer(noGeometry(t, 4), "Badlands Spice Vault", "Sandgrouse Basin", "Sunflare Refuge").MaxDemand, 592, 40)
}

func TestSoldNeighboursLowerDemand(t *testing.T) {
	m := noGeometry(t, 20)
	before := offer(m, "Gazelle Supply Counter", "Sandsong Ridge")
	for _, name := range []string{"Malachite Salt Shop", "Ginger Salt Shop", "Sandfire Exchange"} {
		m.ObserveAuction(client.AuctionEvent{StoreName: name, Status: "CLOSED",
			ZoneNames: []string{"Sandsong Ridge"}, CurrentLeader: "rival", WinOutcome: "HIGH_BIDDER"})
	}
	after := EstimateOutpost(m, "Gazelle Supply Counter", crowded)
	if after.MaxDemand >= before.MaxDemand {
		t.Errorf("trei vecini vânduți trebuie să scadă M: %.0f >= %.0f", after.MaxDemand, before.MaxDemand)
	}
}

func TestMissingDataStillGivesAnswer(t *testing.T) {
	for what, e := range map[string]Estimate{
		"avanpost necunoscut": EstimateOutpost(noGeometry(t, 20), "Nu există", crowded),
		"fără foraje": func() Estimate {
			m := noGeometry(t, 20)
			m.Suppliers = nil
			return EstimateOutpost(m, "Malachite Salt Shop", crowded)
		}(),
	} {
		if e.Level != LevelNone || e.Quality != 1 {
			t.Errorf("%s: nivel %v, calitate %.2f", what, e.Level, e.Quality)
		}
	}
	// Zone cu nume pe care nu le cunoaștem: ne întoarcem la capacitatea raftului.
	if e := offer(noGeometry(t, 20), "Malachite Salt Shop", "Zonă nouă"); e.Level != LevelCapacity {
		t.Errorf("zonă necunoscută: nivel %v", e.Level)
	}
}

func TestWithGeometryEstimatesAreExact(t *testing.T) {
	m := localMap(t, 20)
	best := EstimateOutpost(m, "Malachite Salt Shop", crowded)
	near(t, "M Malachite", best.MaxDemand, 300, 0.1)
	near(t, "vânzări Malachite", best.Sales, 108.8, 0.5)
	near(t, "profit Malachite", best.ProfitPerTick, 2589, 5)
	near(t, "valoare Malachite", best.Value, best.ProfitPerTick*600, 0.1)
	near(t, "vânzări Duneshade", EstimateOutpost(m, "Duneshade Trade Depot", crowded).Sales, 29.9, 0.5)
	if all := EstimateAll(m, crowded); all[0].Name != best.Name {
		t.Errorf("primul în clasament: %q", all[0].Name)
	}
}

func TestFewerTeamsRaiseValue(t *testing.T) {
	many := EstimateOutpost(localMap(t, 20), "Malachite Salt Shop", crowded)
	few := EstimateOutpost(localMap(t, 3), "Malachite Salt Shop", crowded)
	if few.ProfitPerTick <= many.ProfitPerTick {
		t.Errorf("cu mai puține echipe profitul trebuie să crească: %.0f <= %.0f", few.ProfitPerTick, many.ProfitPerTick)
	}
}

func TestShelfCapacityLimitsSales(t *testing.T) {
	m := localMap(t, 20)
	m.Outposts["Malachite Salt Shop"].Capacity = 50
	e := EstimateOutpost(m, "Malachite Salt Shop", crowded)
	near(t, "vânzări limitate de raft", e.Sales, 50, 0.1)
	near(t, "preț ridicat de raft", e.Price, ReservationPrice(m.Suppliers)*(1-50.0/300), 0.1)
}

func TestSecondMarginalValueAccountsForSharedDemand(t *testing.T) {
	first := &Outpost{Name: "first", Owner: "ours", Capacity: 1000, Zones: []string{"shared", "west"}}
	second := &Outpost{Name: "second", Capacity: 1000, Zones: []string{"shared", "east"}}
	rival := &Outpost{Name: "rival", Owner: "rival", Capacity: 1000, Zones: []string{"shared"}}
	m := &MapModel{
		Outposts:   map[string]*Outpost{first.Name: first, second.Name: second, rival.Name: rival},
		Population: map[string]int{"shared": 200, "west": 120, "east": 60},
		Suppliers:  []client.Supplier{{PricePerUnit: 20}},
	}
	// With unit cost 40 and reservation price 60, the optimal price is 50.
	// Demand at price zero for our first store goes from 330 to 280, while
	// the candidate adds 190. Profit per tick is (190 - 50) * (50 - 40) / 6.
	p := ValuationParams{ContractDuration: 2, PlayingTicks: 31}
	got, ok := estimateSecondMarginalValue(m, first, second, p)
	if !ok {
		t.Fatal("expected a forecast with known memberships and horizon")
	}
	near(t, "partially overlapping forecast", got, 7000, 1e-8)

	second.Zones = []string{"east"}
	got, ok = estimateSecondMarginalValue(m, first, second, p)
	if !ok {
		t.Fatal("expected a forecast without overlap")
	}
	near(t, "disjoint forecast", got, 4500, 1e-8)

	// If we only split our own demand with a duplicate store, there is no gain.
	delete(m.Outposts, rival.Name)
	first.Zones, second.Zones = []string{"shared"}, []string{"shared"}
	got, ok = estimateSecondMarginalValue(m, first, second, p)
	if !ok {
		t.Fatal("zero incremental profit is a known forecast")
	}
	near(t, "fully overlapping forecast", got, 0, 1e-8)

	if _, ok := estimateSecondMarginalValue(m, first, second, ValuationParams{}); ok {
		t.Error("forecast with unknown horizon")
	}
	second.Zones = []string{"shared", "unknown"}
	if _, ok := estimateSecondMarginalValue(m, first, second, p); ok {
		t.Error("forecast with an unknown zone population")
	}
}

func TestMaxDemandSplitsByRating(t *testing.T) {
	zones := []client.ZoneStat{{Population: 400, Stores: []client.StoreStat{
		{StoreId: 1, Rating: 2.5, OwnerTeam: "noi"},
		{StoreId: 2, Rating: 3.0, OwnerTeam: "rival"},
		{StoreId: 3, Rating: 3.0}, // fără proprietar: nu ia clienți
	}}}
	near(t, "M", MaxDemand(1, zones), 273, 0.1) // 182 clienți × 1,5
}
