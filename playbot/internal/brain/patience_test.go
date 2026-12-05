package brain

import (
	"fmt"
	"math/rand/v2"
	"testing"
)

// weakMust este un avanpost slab pe care regula de siguranță l-ar lua.
func weakMust(margin int) AuctionInput {
	in := round()
	in.Estimate.Quality, in.MustBid, in.Margin = 0.5, true, margin
	return in
}

func TestPatienceIsOffByDefault(t *testing.T) {
	if got, ok := DecideBid(weakMust(1)); !ok || got != 1 {
		t.Errorf("implicit oferim minimul: %d (%v)", got, ok)
	}
	if got := BidLimit(weakMust(0)); got != 60000 {
		t.Errorf("implicit luptăm fără marjă: %d", got)
	}
}

func TestPatienceSkipsWeakOutpostsEarly(t *testing.T) {
	restoreParams(t)
	mustMinQuality = 0.9
	for _, margin := range []int{1, 0, -3} {
		if got, ok := DecideBid(weakMust(margin)); ok {
			t.Errorf("marja %d: nu trebuia să oferim %d", margin, got)
		}
	}
	// Un avanpost peste prag se licitează obișnuit, nu cu limita disperată.
	in := weakMust(-3)
	in.Estimate.Quality = 1
	if got := BidLimit(in); got != 30000 {
		t.Errorf("limita pe un avanpost mediu: %d", got)
	}
	// Sub pragul de calitate al limitei, dar peste pragul răbdării: minimul rămâne.
	mustMinQuality = 0.4
	if got, ok := DecideBid(weakMust(1)); !ok || got != 1 {
		t.Errorf("peste prag oferim minimul: %d (%v)", got, ok)
	}
}

func TestPatienceEnds(t *testing.T) {
	restoreParams(t)
	mustMinQuality = 0.9
	for name, change := range map[string]func(in *AuctionInput){
		"a doua jumătate":  func(in *AuctionInput) { in.RoundsLeft = 20 },
		"runde pierdute":   func(in *AuctionInput) { in.Blind = true },
		"total necunoscut": func(in *AuctionInput) { in.TotalStores = 0 },
	} {
		in := weakMust(1)
		change(&in)
		if got, ok := DecideBid(in); !ok || got != 1 {
			t.Errorf("%s: oferim minimul: %d (%v)", name, got, ok)
		}
	}
}

// La sfârșitul răbdării marja e negativă: oferim minimul, nu jumătate din
// limita disperată. Disperarea rămâne pentru ultimele runde.
func TestPatienceEndDoesNotOverpay(t *testing.T) {
	restoreParams(t)
	mustMinQuality = 0.9
	in := weakMust(-3)
	in.RoundsLeft = 20
	if got, ok := DecideBid(in); !ok || got != 1 {
		t.Errorf("imediat după răbdare: %d (%v), așteptat 1", got, ok)
	}
	// Pe unul mediu se licitează obișnuit.
	in.Estimate.Quality = 1
	if got := BidLimit(in); got != 30000 {
		t.Errorf("limita pe un avanpost mediu: %d", got)
	}
	for name, change := range map[string]func(in *AuctionInput){
		"ultimele runde": func(in *AuctionInput) { in.RoundsLeft = 8 },
		"runde pierdute": func(in *AuctionInput) { in.Blind = true },
		"fără răbdare":   func(in *AuctionInput) { mustMinQuality = 0 },
	} {
		in := weakMust(-3)
		in.RoundsLeft = 20
		change(&in)
		if got := BidLimit(in); got != 60000 {
			t.Errorf("%s: limita disperată: %d", name, got)
		}
		mustMinQuality = 0.9
	}
}

// Cu răbdare, dacă măcar un avanpost din a doua parte nu e cerut de nimeni,
// tot terminăm cu unul. Garanția completă din safety.go nu mai există.
func TestPatienceStillBuysLate(t *testing.T) {
	restoreParams(t)
	mustMinQuality = 0.9
	for seed := range uint64(2000) {
		rng := rand.New(rand.NewPCG(seed, 2))
		m, names := contest(40, 20)
		mine := 0
		for i, name := range names {
			open(m, name)
			in := weakMust(SafetyMargin(m, name, mine))
			in.MustBid, in.RoundsLeft, in.MyStores = MustBid(m, name, mine), len(names)-i, mine
			_, ok := DecideBid(in)
			switch {
			case rng.Float64() < 0.3 && i < 30:
				closeRound(m, name, fmt.Sprint("rival ", rng.IntN(19)))
			case ok:
				if in.RoundsLeft > 20 {
					t.Fatalf("seed %d: am luat unul slab cu %d runde rămase", seed, in.RoundsLeft)
				}
				mine++
				closeRound(m, name, "noi")
			default:
				closeRound(m, name, "")
			}
		}
		if mine == 0 {
			t.Fatalf("seed %d: am rămas fără avanpost", seed)
		}
	}
}
