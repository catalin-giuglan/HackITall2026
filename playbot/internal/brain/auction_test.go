package brain

import (
	"testing"
	"time"

	"github.com/hackathon/playbot/internal/client"
)

// round este o situație obișnuită: 100.000 cash, avanpost mediu, rivali liberi.
func round() AuctionInput {
	return AuctionInput{
		Round:       client.AuctionEvent{Status: "OPEN"},
		Estimate:    Estimate{Quality: 1, ContractCost: 13000},
		TimeLeft:    time.Second,
		MyName:      "noi",
		Cash:        100000,
		RoundsLeft:  30,
		TotalStores: 40,
		Margin:      2,
		Rivals:      []Rival{{Name: "rival", Cash: 100000}},
		Settings:    AuctionSettings{MaxStoresPerTeam: 2, MinBid: 1, RoundDurationSeconds: 10},
	}
}

func TestDecideBidRefuses(t *testing.T) {
	cases := map[string]func(in *AuctionInput){
		"conducem":              func(in *AuctionInput) { in.Round.CurrentLeader = "noi" },
		"avem 2 avanposturi":    func(in *AuctionInput) { in.MyStores = 2 },
		"mai sunt 8 s":          func(in *AuctionInput) { in.TimeLeft = 8 * time.Second },
		"runda a expirat":       func(in *AuctionInput) { in.TimeLeft = 0 },
		"oferta peste limită":   func(in *AuctionInput) { in.Round.CurrentHighBid, in.Round.CurrentLeader = 50000, "rival" },
		"avanpost slab":         func(in *AuctionInput) { in.Estimate.Quality = 0.4 },
		"al doilea, doar mediu": func(in *AuctionInput) { in.MyStores, in.Estimate.Quality = 1, 0.8 },
	}
	for name, change := range cases {
		in := round()
		change(&in)
		if amount, ok := DecideBid(in); ok {
			t.Errorf("%s: nu trebuia să oferim %d", name, amount)
		}
	}
}

func TestDecideBidAmounts(t *testing.T) {
	cases := []struct {
		name   string
		change func(in *AuctionInput)
		want   int64
	}{
		{"deschidere la jumătate din limită", func(in *AuctionInput) {}, 15000},
		{"supralicitare cu un pas", func(in *AuctionInput) {
			in.Round.CurrentHighBid, in.Round.CurrentLeader = 20000, "rival"
		}, 25000},
		{"ultimul pas se oprește la limită", func(in *AuctionInput) {
			in.Round.CurrentHighBid, in.Round.CurrentLeader = 28000, "rival"
		}, 30000},
		{"fără rivali eligibili", func(in *AuctionInput) { in.Rivals[0].Stores = 2 }, 1},
		{"rival sărac", func(in *AuctionInput) { in.Rivals[0].Cash = 500 }, 501},
		{"obligați de marjă, avanpost slab", func(in *AuctionInput) {
			in.Estimate.Quality, in.MustBid, in.Margin = 0.3, true, 1
		}, 1},
		{"fără marjă luptăm și pentru unul slab", func(in *AuctionInput) {
			in.Estimate.Quality, in.MustBid, in.Margin = 0.3, true, 0
		}, 30000},
		{"spre final acceptăm și unul slab", func(in *AuctionInput) {
			in.Estimate.Quality, in.RoundsLeft = 0.4, 5
		}, 6000},
	}
	for _, c := range cases {
		in := round()
		c.change(&in)
		if got, ok := DecideBid(in); !ok || got != c.want {
			t.Errorf("%s: %d (%v), așteptat %d", c.name, got, ok, c.want)
		}
	}
}

func TestBidLimitKeepsCashForContracts(t *testing.T) {
	in := round()
	in.Estimate = Estimate{Quality: 2, ContractCost: 60000}
	if got := BidLimit(in); got != 50000 { // rezerva e cel mult jumătate
		t.Errorf("limită %d", got)
	}
}
