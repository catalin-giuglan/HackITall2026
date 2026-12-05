package brain

import (
	"testing"

	"github.com/hackathon/playbot/internal/client"
)

// sell trece prin piață o rundă pe un avanpost mediu (reper 30.000) vândut cu price.
func sell(m *market, round, price int64) {
	m.open(round, AuctionInput{Cash: 100000, Estimate: Estimate{Quality: 1}})
	m.close(client.AuctionEvent{RoundId: round, CurrentHighBid: price}, 1)
}

func TestMarketFactor(t *testing.T) {
	restoreParams(t)
	marketCap = 1.5
	var m market
	sell(&m, 1, 36000)
	sell(&m, 2, 39000)
	if got := m.factor(); got != 1 {
		t.Errorf("sub trei vânzări: %v", got)
	}
	sell(&m, 3, 42000)
	if got := m.factor(); got != 1.3 {
		t.Errorf("mediana: %v", got)
	}
	// Minimul și repetarea unui eveniment nu se numără.
	sell(&m, 4, 1)
	m.close(client.AuctionEvent{RoundId: 3, CurrentHighBid: 90000}, 1)
	if got := m.factor(); got != 1.3 {
		t.Errorf("după vânzări care nu contează: %v", got)
	}
	for round := range int64(3) {
		sell(&m, 10+round, 90000)
	}
	if got := m.factor(); got != 1.5 {
		t.Errorf("plafon: %v", got)
	}
	// Piața ieftină nu coboară limita, iar vânzările vechi ies din fereastră.
	for round := range int64(marketWindow) {
		sell(&m, 20+round, 9000)
	}
	if got := m.factor(); got != 1 {
		t.Errorf("piață ieftină: %v", got)
	}
}

// Cash-ul de reper rămâne cel de la început, chiar după ce cheltuim.
func TestMarketKeepsStartingCash(t *testing.T) {
	restoreParams(t)
	marketCap = 2
	var m market
	for round := range int64(3) {
		m.open(round, AuctionInput{Cash: 40000, Rivals: []Rival{{Cash: 100000}}, Estimate: Estimate{Quality: 1}})
		m.close(client.AuctionEvent{RoundId: round, CurrentHighBid: 36000}, 1)
	}
	if got := m.factor(); got != 1.2 {
		t.Errorf("factor %v, așteptat 1.2", got)
	}
}

func TestMarketRaisesOnlyVeryGoodOutposts(t *testing.T) {
	in := round()
	in.Market, in.Estimate.Quality = 1.2, 1.5
	if got := BidLimit(in); got != 45000 {
		t.Errorf("implicit oprit: %d", got)
	}
	restoreParams(t)
	marketCap = 1.5
	if got := BidLimit(in); got != 50000 {
		t.Errorf("1,5 ridicat până la jumătate din cash: %d", got)
	}
	in.Estimate.Quality = 1.4
	if got := BidLimit(in); got != 42000 {
		t.Errorf("sub prag nu ridicăm: %d", got)
	}
	// Peste jumătate din cash fără piață: rămâne cum era.
	in.Estimate.Quality = 1.8
	if got := BidLimit(in); got != 54000 {
		t.Errorf("limita obișnuită nu scade: %d", got)
	}
}
