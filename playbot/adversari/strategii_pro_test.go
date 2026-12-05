package main

import (
	"testing"
	"time"

	"github.com/hackathon/playbot/internal/client"
)

var proNames = []string{"premium", "profet", "aprovizionare-expert", "campion"}

func TestProProfilesLoadButStayOutOfDefaultSeats(t *testing.T) {
	for _, name := range proNames {
		p, err := loadProfile(name)
		if err != nil {
			t.Fatal(err)
		}
		if p.Supply.Strategy != "expert" {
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

func TestProLimits(t *testing.T) {
	premium := AuctionProfile{Strategy: "premium", Fraction: 0.66, MaxStores: 2}
	profet := AuctionProfile{Strategy: "profet", Fraction: 0.66, MaxStores: 2}
	secure := AuctionProfile{Strategy: "pereche", Fraction: 0.5, MaxStores: 2, SecureSecond: true}
	base := situation{roundNo: 1, total: 40, cash: 100000, start: 100000, quality: 1.6,
		better: 20, predictedHigh: 60000}
	for _, c := range []struct {
		name   string
		p      AuctionProfile
		change func(s *situation)
		want   int64
	}{
		{"premium, primul", premium, func(s *situation) {}, 64000},
		{"premium, rezerva pentru al doilea", premium, func(s *situation) { s.cash = 60000 }, 24000},
		{"premium, notă mică la început", premium, func(s *situation) { s.quality = 1.3 }, 0},
		{"premium, al doilea", premium, func(s *situation) { s.owned, s.cash, s.quality = 1, 30000, 1.2 }, 24000},
		{"premium, al doilea sigur", premium, func(s *situation) { s.owned, s.cash, s.quality, s.roundNo = 1, 30000, 0.2, 35 }, 27000},
		{"profet, multe ocazii", profet, func(s *situation) { s.predictedHigh = 50000 }, 55000},
		{"profet, puține ocazii", profet, func(s *situation) { s.better, s.predictedHigh = 1, 50000 }, 64000},
		{"profet, peste rezervă", profet, func(s *situation) { s.better, s.predictedHigh = 1, 90000 }, 64000},
		{"profet, a așteptat prea mult", profet, func(s *situation) { s.roundNo, s.predictedHigh = 15, 40000 }, 52800},
		{"profet, sub prag dar fără alternative", profet, func(s *situation) { s.quality, s.better = 1.2, 0 }, 64000},
		{"profet, sub prag", profet, func(s *situation) { s.quality = 1.2 }, 0},
		{"profet, gunoi", profet, func(s *situation) { s.quality, s.better = 0.5, 0 }, 0},
		{"pereche cu al doilea sigur", secure, func(s *situation) { s.owned, s.cash, s.quality, s.roundNo = 1, 30000, 0.2, 35 }, 27000},
		{"pereche cu al doilea sigur, devreme", secure, func(s *situation) { s.owned, s.quality = 1, 0.5 }, 0},
	} {
		s := base
		c.change(&s)
		if got := strategyLimit(c.p, s); got < c.want-1 || got > c.want+1 {
			t.Errorf("%s: %d, așteptat %d", c.name, got, c.want)
		}
	}
}

func TestProBid(t *testing.T) {
	p := AuctionProfile{Strategy: "premium", Fraction: 0.66, MaxStores: 2, SecondsBefore: 1.2}
	s := situation{roundNo: 1, total: 40, maxStores: 2, cash: 100000, start: 100000, quality: 1.6,
		minBid: 1, high: 20000, timeLeft: 3 * time.Second}
	if got := strategyBid(p, s); got != 0 {
		t.Errorf("prea devreme: %d", got)
	}
	s.timeLeft = time.Second
	if got := strategyBid(p, s); got != 51200 { // 80% din 64000
		t.Errorf("prima ofertă: %d", got)
	}
	s.fired, s.high = true, 60000
	if got := strategyBid(p, s); got != 64000 {
		t.Errorf("a doua ofertă: %d", got)
	}
	s.richest = 61000
	if got := strategyBid(p, s); got != 61001 {
		t.Errorf("peste cel mai bogat rival: %d", got)
	}
	s.richest, s.high = 0, 65000
	if got := strategyBid(p, s); got != 0 {
		t.Errorf("peste limită: %d", got)
	}
}

func TestProPrediction(t *testing.T) {
	if got := predictPrice(nil, 0.6, 1.5, 100000); got != 60000 {
		t.Errorf("fără date: %d", got)
	}
	ratios := []float64{0.2, 0.3, 0.4, 0.5, 0.6}
	if low, high := predictPrice(ratios, 0.6, 1, 100000), predictPrice(ratios, 0.9, 1, 100000); low != 50000 || high != 60000 {
		t.Errorf("cuantile: %d %d", low, high)
	}
	state := &client.GameStateInfo{Stores: []client.PublicStore{
		{Name: "a"}, {Name: "b"}, {Name: "c", Owner: "X"}, {Name: "d"}, {Name: "e"}}}
	scores := map[string]float64{"a": 1.5, "b": 1.6, "c": 1.7, "d": 1.8, "e": 1}
	if got := betterLeft(state, scores, map[string]bool{"d": true}, "a"); got != 1 {
		t.Errorf("mai bune rămase: %d", got)
	}
	board := []client.LeaderboardEntry{{TeamName: "eu", Balance: 90}, {TeamName: "plin", Balance: 80}, {TeamName: "liber", Balance: 50}}
	if got := richestRival(board, map[string]int{"plin": 2}, "eu", 2); got != 50 {
		t.Errorf("cel mai bogat: %d", got)
	}
}

func TestExpertSupply(t *testing.T) {
	if got := expertTerm(100, 20, 1000000, 50, 400); got != expertMaxTerm {
		t.Errorf("bani destui: %d", got)
	}
	if got := expertTerm(100, 20, 4000, 50, 400); got != expertMinTerm {
		t.Errorf("bani puțini: %d", got)
	}
	if got := expertTerm(100, 20, 1000000, 50, 7); got != 7 {
		t.Errorf("final: %d", got)
	}
	suppliers := []client.Supplier{{Id: 1, PricePerUnit: 18, CapacityPerTick: 100}, {Id: 2, PricePerUnit: 20, CapacityPerTick: 500}}
	free := map[int64]int{1: 50, 2: 500}
	orders := planExpert(120, 30, 1000000, 35, suppliers, free, map[int64]int64{}, map[int64]float64{})
	units := 0
	terms := map[int]bool{}
	for _, o := range orders {
		units += o.QuantityPerTick
		terms[o.DurationTicks] = true
		if o.QuantityPerTick > maxChunk {
			t.Errorf("bucată prea mare: %+v", o)
		}
	}
	if units != 120 || orders[0].SupplierId != 1 || len(terms) < 2 {
		t.Errorf("împărțire: %+v", orders)
	}
	// Un foraj unde rămânem la coadă trece în urma unuia puțin mai scump.
	orders = planExpert(40, 30, 1000000, 35, suppliers, map[int64]int{1: 100, 2: 500},
		map[int64]int64{}, map[int64]float64{1: 0.3})
	if len(orders) != 1 || orders[0].SupplierId != 2 {
		t.Errorf("șansa de activare: %+v", orders)
	}
	// Totul plin: o singură bucată la coadă, cu adaos.
	orders = planExpert(100, 30, 1000000, 35, suppliers, map[int64]int{}, map[int64]int64{}, map[int64]float64{})
	if len(orders) != 1 || orders[0].OfferedPrice != 18+expertMaxExtra || orders[0].QuantityPerTick != maxChunk {
		t.Errorf("coadă: %+v", orders)
	}
	// Peste ce merită plătit nu cumpără deloc.
	if orders := planExpert(100, 30, 1000000, 17, suppliers, map[int64]int{1: 50}, map[int64]int64{}, map[int64]float64{}); len(orders) != 0 {
		t.Errorf("prea scump: %+v", orders)
	}
	if maxOffer(42, 30) != 35 || queuePatience(30) != 5 || queuePatience(5) != 2 {
		t.Errorf("praguri: %d %d %d", maxOffer(42, 30), queuePatience(30), queuePatience(5))
	}
}
