package brain

import "testing"

// Rezerva mai mică lasă o limită mai mare doar când rezerva era cea care oprea.
func TestMaxReserveShare(t *testing.T) {
	defer func(exp, share float64) { qualityExponent, maxReserveShare = exp, share }(qualityExponent, maxReserveShare)

	great := AuctionInput{Cash: 100000, Margin: 5, TotalStores: 40, RoundsLeft: 30,
		Estimate: Estimate{Quality: 1.9, ContractCost: 60000}}
	average := great
	average.Estimate.Quality = 1

	if got := BidLimit(great); got != 50000 {
		t.Fatalf("implicit, avanpost foarte bun: %d", got)
	}
	before := BidLimit(average)

	qualityExponent, maxReserveShare = 2, 0.3
	if got := BidLimit(great); got != 70000 {
		t.Errorf("cu rezervă mică: %d", got)
	}
	if got := BidLimit(average); got != before {
		t.Errorf("avanpostul mediu nu se schimbă: %d față de %d", got, before)
	}
}
