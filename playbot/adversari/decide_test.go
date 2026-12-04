package main

import (
	"testing"
	"time"
)

func TestAllProfilesLoad(t *testing.T) {
	names := profileNames()
	if len(names) != 7 {
		t.Errorf("profiluri: %v", names)
	}
	for _, name := range names {
		if _, err := loadProfile(name); err != nil {
			t.Error(err)
		}
	}
	if _, err := loadProfile("nu-exista"); err == nil {
		t.Error("un profil inexistent trebuie să dea eroare")
	}
}

func TestNextBid(t *testing.T) {
	sniper := AuctionProfile{Fraction: 0.4, MaxStores: 2, SecondsBefore: 0.5}
	base := situation{roundNo: 1, maxStores: 2, cash: 100000, timeLeft: 400 * time.Millisecond, minBid: 1}
	cases := []struct {
		name   string
		change func(p *AuctionProfile, s *situation)
		want   int64
	}{
		{"deschide la jumătate din limită", func(p *AuctionProfile, s *situation) {}, 20000},
		{"urcă în pași", func(p *AuctionProfile, s *situation) { s.high = 25000 }, 29000},
		{"se oprește la limită", func(p *AuctionProfile, s *situation) { s.high = 39000 }, 40000},
		{"peste limită", func(p *AuctionProfile, s *situation) { s.high = 40000 }, 0},
		{"prea devreme", func(p *AuctionProfile, s *situation) { s.timeLeft = 3 * time.Second }, 0},
		{"conduce deja", func(p *AuctionProfile, s *situation) { s.leading = true }, 0},
		{"are destule", func(p *AuctionProfile, s *situation) { s.owned = 2 }, 0},
		{"încă așteaptă", func(p *AuctionProfile, s *situation) { p.WaitRounds = 5 }, 0},
		{"tot dintr-o dată", func(p *AuctionProfile, s *situation) { p.AllAtOnce = true }, 40000},
	}
	for _, c := range cases {
		p, s := sniper, base
		c.change(&p, &s)
		if got := nextBid(p, s); got != c.want {
			t.Errorf("%s: %d, așteptat %d", c.name, got, c.want)
		}
	}
}

func TestNextPriceAndUnits(t *testing.T) {
	m := market{cheapest: 18, dearest: 24, ceiling: 66}
	if got := nextPrice(PriceProfile{Markup: 1.8}, 0, 0, 60, false, m); got != 43 {
		t.Errorf("preț fix %d", got)
	}
	adaptive := PriceProfile{Markup: 2.2, Adaptive: true}
	if got := nextPrice(adaptive, 40, 0, 60, true, m); got != 42 {
		t.Errorf("raft gol: %d", got)
	}
	if got := nextPrice(adaptive, 40, 200, 60, true, m); got != 39 {
		t.Errorf("stoc mare: %d", got)
	}
	if got := nextPrice(adaptive, 65, 0, 60, true, m); got != 65 {
		t.Errorf("plafon: %d", got)
	}
	supply := SupplyProfile{UnitsPerTick: 60, Duration: 20, Adaptive: true}
	if got := nextUnits(supply, 60, 0, 600, false); got != 60 {
		t.Errorf("înainte de prima livrare: %.0f", got)
	}
	if got := nextUnits(supply, 60, 0, 600, true); got < 65.9 || got > 66.1 {
		t.Errorf("raft gol: %.1f", got)
	}
}
