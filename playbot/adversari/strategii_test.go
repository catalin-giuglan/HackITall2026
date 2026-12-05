package main

import (
	"math"
	"testing"
	"time"

	"github.com/hackathon/playbot/internal/client"
)

var threatNames = []string{"allin", "sniper", "vanatorplafon", "subcotator", "eficient", "valoare", "elita"}

func TestThreatProfilesLoadButStayOutOfDefaultSeats(t *testing.T) {
	for _, name := range threatNames {
		p, err := loadProfile(name)
		if err != nil {
			t.Fatal(err)
		}
		if p.Auction.Strategy == "" || p.Supply.Strategy == "" {
			t.Errorf("%s: %+v", name, p)
		}
		for i := range 100 {
			if err := vary(p, 0.25, uint64(i), 1).validate(); err != nil {
				t.Fatalf("%s, seed %d: %v", name, i, err)
			}
		}
		for _, seat := range profileNames() {
			if seat == name {
				t.Errorf("%s nu trebuie să ocupe locuri implicit", name)
			}
		}
	}
}

func TestStrategyLimits(t *testing.T) {
	allin := AuctionProfile{Strategy: "allin", Fraction: 0.62, MaxStores: 2}
	hunter := AuctionProfile{Strategy: "plafon", Fraction: 0.62, MaxStores: 2}
	value := AuctionProfile{Strategy: "valoare", Fraction: 0.28, MaxStores: 2}
	base := situation{roundNo: 1, total: 40, cash: 100000, start: 100000, quality: 1.5}
	late := func(s *situation) { s.roundNo, s.late = 30, true }
	for _, c := range []struct {
		name   string
		p      AuctionProfile
		change func(s *situation)
		want   int64
	}{
		{"primul", allin, func(s *situation) {}, 62000},
		{"primul cu rezerva", allin, func(s *situation) { s.cash = 60000 }, 30000},
		{"primul, notă mică", allin, func(s *situation) { s.quality = 1.2 }, 0},
		{"primul, ultima treime", allin, func(s *situation) { late(s); s.quality = 1.0 }, 62000},
		{"al doilea", allin, func(s *situation) { s.owned, s.cash, s.quality = 1, 50000, 1.1 }, 42000},
		{"al doilea, notă mică", allin, func(s *situation) { s.owned, s.quality = 1, 1.0 }, 0},
		{"gunoi", allin, func(s *situation) { late(s); s.quality = 0.7 }, 0},
		{"ultima șansă", allin, func(s *situation) { s.roundNo, s.quality = 33, 0.3 }, 97000},
		{"rezerve la jumătate", allin, func(s *situation) { s.cash, s.start = 50000, 50000 }, 31000},
		{"plafon peste limită", hunter, func(s *situation) { s.quality, s.rivalCap = 1.3, 80000 }, 80001},
		{"plafon cu rezervă", hunter, func(s *situation) { s.quality, s.rivalCap = 1.3, 99000 }, 95000},
		{"plafon, notă mică", hunter, func(s *situation) { s.quality = 1.1 }, 0},
		{"valoare", value, func(s *situation) {}, 42000},
		{"valoare, plafonată", value, func(s *situation) { s.quality = 3 }, 60000},
		{"valoare, sub 1", value, func(s *situation) { s.quality = 0.9 }, 0},
		{"valoare, ultimul sfert", value, func(s *situation) { s.roundNo, s.quality = 31, 0.7 }, 19600},
		{"monopol", AuctionProfile{Strategy: "allin", Fraction: 0.62, Monopoly: true},
			func(s *situation) { s.monopoly = 1.1 }, 68200},
		{"zona lui", allin, func(s *situation) { s.owned, s.quality, s.preference = 1, 0.9, 1.25 }, 92000},
	} {
		s := base
		c.change(&s)
		if got := strategyLimit(c.p, s); got < c.want-1 || got > c.want+1 {
			t.Errorf("%s: %d, așteptat %d", c.name, got, c.want)
		}
	}
}

func TestStrategyBidTiming(t *testing.T) {
	jump := AuctionProfile{Strategy: "allin", Fraction: 0.6, MaxStores: 2, SecondsBefore: 2}
	sniper := AuctionProfile{Strategy: "allin", Fraction: 0.6, MaxStores: 2, SnipeMs: 300}
	base := situation{roundNo: 1, total: 40, maxStores: 2, cash: 100000, start: 100000, quality: 1.5,
		minBid: 1, high: 20000, timeLeft: 1500 * time.Millisecond}
	for _, c := range []struct {
		name   string
		p      AuctionProfile
		change func(s *situation)
		want   int64
	}{
		{"pas de o șesime", jump, func(s *situation) {}, 30000},
		{"prea devreme", jump, func(s *situation) { s.timeLeft = 3 * time.Second }, 0},
		{"oferă iar după ce e depășit", jump, func(s *situation) { s.high, s.fired = 59000, true }, 60000},
		{"peste limită", jump, func(s *situation) { s.high = 60000 }, 0},
		{"luneta așteaptă", sniper, func(s *situation) {}, 0},
		{"luneta trage", sniper, func(s *situation) { s.timeLeft = 290 * time.Millisecond }, 32000},
		{"o singură dată", sniper, func(s *situation) { s.timeLeft, s.fired = 200*time.Millisecond, true }, 0},
		{"a doua doar dacă mai e timp", sniper, func(s *situation) {
			s.snipe, s.timeLeft, s.fired = 700*time.Millisecond, 600*time.Millisecond, true
		}, 60000},
		{"conduce", sniper, func(s *situation) { s.timeLeft, s.leading = 290*time.Millisecond, true }, 0},
	} {
		s := base
		c.change(&s)
		if got := nextBid(c.p, s); got != c.want {
			t.Errorf("%s: %d, așteptat %d", c.name, got, c.want)
		}
	}
	hunter := AuctionProfile{Strategy: "plafon", Fraction: 0.62, MaxStores: 2, SecondsBefore: 1}
	s := base
	s.rivalCap, s.timeLeft = 50000, 900*time.Millisecond
	if got := nextBid(hunter, s); got != 50001 {
		t.Errorf("vânător de plafon: %d", got)
	}
}

func TestRivalCapAndZones(t *testing.T) {
	board := []client.LeaderboardEntry{{TeamName: "eu", Balance: 100000}, {TeamName: "a", Balance: 100000},
		{TeamName: "b", Balance: 60000}, {TeamName: "c", Balance: 40000}, {TeamName: "plin", Balance: 90000}}
	owned := map[string]int{"c": 1, "plin": 2}
	// a: 50.000, b: 36.000, c: 20.000 (are unul); mediana e a lui b.
	if got := rivalCap(board, owned, "eu", 1.3, 100000); got != 36000 {
		t.Errorf("plafon: %d", got)
	}
	if got := rivalCap(board, owned, "eu", 0.8, 100000); got != 50000 {
		t.Errorf("cine are unul nu vrea avanposturi slabe: %d", got)
	}
	state := &client.GameStateInfo{
		Stores: []client.PublicStore{{Id: 1, Name: "A", Owner: "eu"}, {Id: 2, Name: "B"}, {Id: 3, Name: "C", Owner: "ei"}, {Id: 4, Name: "D"}},
		Zones:  []client.ZoneInfo{{Population: 1000, StoreIds: []int64{1, 2}}, {Population: 500, StoreIds: []int64{3, 4}}},
	}
	near, free := zoneFactors(state, "eu", "B")
	far, contested := zoneFactors(state, "eu", "D")
	if near <= far || free <= contested || math.Abs(free-1.15) > 1e-9 || math.Abs(contested-0.85) > 1e-9 {
		t.Errorf("preferință %v/%v, monopol %v/%v", near, far, free, contested)
	}
}

func TestThreatPriceAndOrders(t *testing.T) {
	cheap := PriceProfile{Optimal: true, Undercut: 0.75}
	// R = 66, cost = 19: prețul de profit este 42,5.
	for _, c := range []struct {
		tick         int64
		rating, want float64
	}{{10, 3, 31.875}, {200, 3, 31.875}, {200, 4.6, 38.25}} {
		if got := targetPrice(cheap, 66, 19, c.tick, c.rating); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("tick %d: %v", c.tick, got)
		}
	}
	if got := targetPrice(cheap, 60, 30, 1, 3); got != 42 {
		t.Errorf("pragul de cost: %v", got)
	}
	if got := sellPrice(42.5, 66, 10, 100); got != 60 {
		t.Errorf("marfă puțină: %d", got)
	}
	if got := neededUnits(50, 0, 300, 20, 10); got != 40 {
		t.Errorf("comandă: %d", got)
	}
	if got := neededUnits(50, 290, 300, 20, 0); got != 10 {
		t.Errorf("nu peste raft: %d", got)
	}
	// 3 tick-uri rămase: se mai vând 100, din care 60 sunt deja pe drum sau pe raft.
	if got := endgameCap(50, 50, 20, 40, 3, 3); got != 20 {
		t.Errorf("final: %d", got)
	}
	if got := endgameCap(50, 50, 200, 0, 3, 3); got != 0 {
		t.Errorf("stoc destul: %d", got)
	}
	if got := calibrate(1, 40, 50, false); math.Abs(got-0.96) > 1e-9 {
		t.Errorf("corecție: %v", got)
	}
	if got := calibrate(1, 40, 50, true); got != 1 {
		t.Errorf("raft gol nu scade cererea: %v", got)
	}

	suppliers := []client.Supplier{{Id: 1, PricePerUnit: 18, CapacityPerTick: 100}, {Id: 2, PricePerUnit: 22, CapacityPerTick: 100}}
	got := planOrders(60, 20, 100000, suppliers, map[int64]int{1: 25, 2: 100}, map[int64]int64{2: 1}, false)
	if len(got) != 2 || got[0].QuantityPerTick != 25 || got[0].OfferedPrice != 18 || got[1].QuantityPerTick != 35 || got[1].OfferedPrice != 23 {
		t.Errorf("de la cel mai ieftin cu loc: %+v", got)
	}
	if got := planOrders(60, 20, 100000, suppliers, map[int64]int{}, nil, false); len(got) != 0 {
		t.Errorf("fără loc nu stă la coadă: %+v", got)
	}
	got = planOrders(60, 20, 100000, suppliers, map[int64]int{}, nil, true)
	// 60 de unități în două bucăți de cel mult 40.
	if len(got) != 2 || got[0].SupplierId != 1 || got[0].OfferedPrice != 25 || got[0].QuantityPerTick != 40 || got[1].QuantityPerTick != 20 {
		t.Errorf("coadă plătită: %+v", got)
	}
	if got := planOrders(60, 5, 900, suppliers, map[int64]int{1: 100}, nil, false); len(got) != 1 || got[0].QuantityPerTick != 10 {
		t.Errorf("în limita banilor: %+v", got)
	}
}

func TestContractTerms(t *testing.T) {
	if contractLimit(1000, 500, 0) != 50 || contractLimit(20, 500, 0) != 20 || contractLimit(1000, 150, 0.2) != 30 {
		t.Error("limita de durată")
	}
	b := &bot{tick: 100, matchTicks: 110, contracts: []client.ContractState{
		{StoreId: 1, Status: "ACTIVE", QuantityPerTick: 10, DurationTicks: 20, EndTick: 103},
		{StoreId: 1, Status: "ACTIVE", QuantityPerTick: 20, DurationTicks: 20, EndTick: 104},
		{StoreId: 1, Status: "QUEUED", QuantityPerTick: 5, DurationTicks: 5, EndTick: 102},
	}}
	if b.incoming(1) != 30 {
		t.Errorf("livrează la tick-ul următor: %d", b.incoming(1))
	}
	// Un contract scurt se anulează înainte să expire în coadă (altfel se pierde tot).
	short := client.ContractState{DurationTicks: 5}
	if got := b.patience(6, short); got != 6 {
		t.Errorf("profil simplu, neschimbat: %d", got)
	}
	b.profile.Supply.Strategy = "continua"
	if got := b.patience(6, short); got != 4 {
		t.Errorf("răbdare: %d", got)
	}
	// Contractul care expiră în 3 tick-uri trebuie deja înlocuit.
	if got := b.replacing(1); got != 25 {
		t.Errorf("de înlocuit: %d", got)
	}
	if got := b.pipeline(1); got != 10*3+20*4+5*1 || b.ticksLeft() != 10 {
		t.Errorf("pe drum: %d", got)
	}
}
