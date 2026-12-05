package brain

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hackathon/playbot/internal/client"
)

// fakeServer răspunde la cererile botului și ține minte ce i s-a cerut.
type fakeServer struct {
	mu          sync.Mutex
	state       string
	requests    []string
	bidResponse func(http.ResponseWriter)
}

func (f *fakeServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.requests = append(f.requests, r.Method+" "+r.URL.Path)
	switch r.URL.Path {
	case "/game/state":
		w.Write([]byte(f.state))
	case "/teams/me":
		w.Write([]byte(`{"teamName":"noi","balance":100000}`))
	case "/leaderboard":
		w.Write([]byte(`[]`))
	case "/suppliers":
		w.Write([]byte(`[{"id":1,"productCategory":"PRODUCE","qualityTier":"STANDARD","pricePerUnit":18,"capacityPerTick":100}]`))
	case "/auction/bid":
		if f.bidResponse != nil {
			f.bidResponse(w)
			f.bidResponse = nil
			return
		}
		w.WriteHeader(http.StatusOK)
	default:
		w.Write([]byte(`{}`))
	}
}

func (f *fakeServer) count(prefix string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, r := range f.requests {
		if strings.HasPrefix(r, prefix) {
			n++
		}
	}
	return n
}

// testRunner are o hartă cu trei avanposturi și runde de 10 secunde.
func testRunner(t *testing.T) (*Runner, *fakeServer) {
	t.Helper()
	fake := &fakeServer{state: `{"phase":"AUCTION","stores":[{"id":1,"name":"Unu"},{"id":2,"name":"Doi"},{"id":3,"name":"Trei"}]}`}
	server := httptest.NewServer(fake)
	t.Cleanup(server.Close)

	state := &client.GameStateInfo{
		Phase:            "AUCTION",
		AuctionSettings:  client.AuctionSettings{MaxStoresPerTeam: 2, RoundDurationSeconds: 10, MinBid: 1},
		TeamDisplayNames: map[string]string{"noi": "", "ei": ""},
		Stores:           []client.PublicStore{{Id: 1, Name: "Unu"}, {Id: 2, Name: "Doi"}, {Id: 3, Name: "Trei"}},
	}
	r := &Runner{Client: client.New(server.URL, "cheie")}
	r.World.MyName, r.World.Cash = "noi", 100000
	r.World.Suppliers = []client.Supplier{{Id: 1, ProductCategory: "PRODUCE", QualityTier: "STANDARD", PricePerUnit: 18, CapacityPerTick: 100}}
	r.World.Map = NewMapModel(state, r.World.Suppliers)
	r.loaded, r.maxDuration, r.decidedTick, r.marketTick = true, 10, -1, -1
	r.stores = make(map[int64]*storeMemory)
	return r, fake
}

// opened este o rundă deschisă acum age timp, cu durata de 10 s.
func opened(id int64, name string, age time.Duration, high int64) client.AuctionEvent {
	return client.AuctionEvent{RoundId: id, StoreName: name, Status: "OPEN", CurrentHighBid: high,
		EndsAtEpochMs: time.Now().Add(10*time.Second - age).UnixMilli()}
}

func TestCalibrateClock(t *testing.T) {
	r, _ := testRunner(t)
	// Prima rundă are deja oferte: poate am intrat la mijlocul ei.
	r.onAuctionEvent(context.Background(), opened(1, "Unu", 6*time.Second, 500))
	if r.haveOffset {
		t.Fatalf("nu trebuia calibrat din prima rundă cu oferte: %v", r.clockOffset)
	}
	// A doua rundă calibrează chiar dacă a oferit cineva înaintea primului eveniment.
	r.onAuctionEvent(context.Background(), opened(2, "Doi", 2*time.Second, 500))
	if !r.haveOffset || r.clockOffset < 1500*time.Millisecond || r.clockOffset > 2500*time.Millisecond {
		t.Fatalf("diferență: %v (%v)", r.clockOffset, r.haveOffset)
	}
	// O observație mai bună înlocuiește una mai slabă, niciodată invers.
	r.onAuctionEvent(context.Background(), opened(3, "Trei", 0, 0))
	if r.clockOffset > 500*time.Millisecond {
		t.Errorf("diferență: %v", r.clockOffset)
	}
}

func TestOwnersReadAtEveryNewRound(t *testing.T) {
	r, fake := testRunner(t)
	// Am câștigat „Unu”, dar evenimentul de închidere s-a pierdut.
	fake.state = `{"phase":"AUCTION","stores":[{"id":1,"name":"Unu","owner":"noi"},{"id":2,"name":"Doi"}]}`
	r.onAuctionEvent(context.Background(), opened(2, "Doi", 0, 0))
	if r.World.myStores() != 1 {
		t.Fatalf("avanposturi: %d", r.World.myStores())
	}
	if fake.count("PUT /stores/1/pricing") == 0 {
		t.Error("avanpostul nou trebuie să primească imediat un preț")
	}
}

func TestMissedRoundsForceMinimumBid(t *testing.T) {
	r, _ := testRunner(t)
	r.World.Map.Teams = 1 // marjă mare: altfel nimic nu ne obligă
	first := opened(1, "Unu", 0, 0)
	r.onAuctionEvent(context.Background(), first)
	if r.blind || r.auctionInput(first).MustBid {
		t.Fatal("nu am pierdut nimic")
	}
	r.onAuctionEvent(context.Background(), opened(2, "Doi", 0, 0))
	if r.blind {
		t.Fatal("runde consecutive")
	}
	a := opened(7, "Trei", 0, 0)
	r.onAuctionEvent(context.Background(), a)
	if !r.blind || !r.auctionInput(a).MustBid {
		t.Fatalf("după un salt de runde trebuie să oferim: blind=%v", r.blind)
	}
	// Cu un avanpost deja câștigat nu mai e nevoie.
	r.World.Map.Outposts["Unu"].Owner = "noi"
	if r.auctionInput(a).MustBid {
		t.Error("avem un avanpost, nu suntem obligați")
	}
}

func TestBidPauseFollowsServerCooldown(t *testing.T) {
	for cooldown, want := range map[int64]time.Duration{
		0: 600 * time.Millisecond, 500: 600 * time.Millisecond, 2000: 2100 * time.Millisecond,
	} {
		if got := bidPause(AuctionSettings{BidCooldownMs: cooldown}); got != want {
			t.Errorf("pauza %d ms: %v, așteptat %v", cooldown, got, want)
		}
	}
}

func TestRunnerMakesOneBidAttemptPerRound(t *testing.T) {
	for _, response := range []string{"accepted", "rejected", "response lost"} {
		t.Run(response, func(t *testing.T) {
			r, fake := testRunner(t)
			fake.mu.Lock()
			switch response {
			case "rejected":
				fake.bidResponse = func(w http.ResponseWriter) { w.WriteHeader(http.StatusBadRequest) }
			case "response lost":
				fake.bidResponse = func(w http.ResponseWriter) {
					conn, _, err := w.(http.Hijacker).Hijack()
					if err != nil {
						t.Errorf("hijack bid response: %v", err)
						return
					}
					conn.Close()
				}
			}
			fake.mu.Unlock()
			r.haveOffset = true
			ctx := context.Background()
			bidOn := func(a client.AuctionEvent, want int) {
				t.Helper()
				r.handle(ctx, client.Event{Auction: &a})
				r.lastBid = time.Time{} // the cooldown has elapsed between observations
				r.onAuction(ctx)
				if got := fake.count("POST /auction/bid"); got != want {
					t.Fatalf("round %d: %d bid requests, want %d", a.RoundId, got, want)
				}
			}

			// A decision outside the bidding window must not consume the attempt.
			bidOn(opened(1, "Unu", time.Second, 0), 0)
			first := opened(1, "Unu", 9*time.Second, 0)
			bidOn(first, 1)

			outbid := first
			outbid.CurrentLeader, outbid.CurrentHighBid = "ei", 25000
			bidOn(outbid, 1)
			bidOn(first, 1) // duplicated OPEN or its replay after an SSE reconnect

			bidOn(opened(2, "Doi", 9*time.Second, 0), 2)
			bidOn(first, 2) // the guard remembers older rounds after a later bid
		})
	}
}

func TestTradingWaitsForStockOfTheTick(t *testing.T) {
	r, fake := testRunner(t)
	r.played = true
	ctx := context.Background()
	tick := client.Event{Tick: &client.TickEvent{Tick: 5, Phase: "PLAYING"}}
	contracts := client.Event{Contracts: &client.ContractsEvent{}}
	market := client.Event{Market: &client.MarketEvent{Stores: []client.StoreState{{StoreId: 1, StoreName: "Unu", ShelfCapacity: 300}}}}
	zones := client.Event{ZoneStats: &client.ZoneStatsEvent{Zones: []client.ZoneStat{{ZoneName: "Z", Population: 400,
		Stores: []client.StoreStat{{StoreId: 1, StoreName: "Unu", Rating: 3, OwnerTeam: "noi"}}}}}}

	r.handle(ctx, tick)
	r.handle(ctx, zones)
	r.handle(ctx, contracts) // de la o anulare: stocul tick-ului nu a venit
	if r.decidedTick == 5 || fake.count("POST /contracts") != 0 {
		t.Fatal("am decis fără stocul tick-ului")
	}
	r.handle(ctx, market)
	r.handle(ctx, contracts)
	if r.decidedTick != 5 || fake.count("POST /contracts") == 0 {
		t.Fatalf("trebuia să decidem: tick %d, contracte %d", r.decidedTick, fake.count("POST /contracts"))
	}
	// După FINISHED nu mai scriem nimic.
	writes := fake.count("POST") + fake.count("PUT") + fake.count("DELETE")
	if !r.handle(ctx, client.Event{Tick: &client.TickEvent{Tick: 6, Phase: "FINISHED"}}) {
		t.Fatal("meciul trebuia să se încheie")
	}
	r.handle(ctx, market)
	r.handle(ctx, contracts)
	if got := fake.count("POST") + fake.count("PUT") + fake.count("DELETE"); got != writes {
		t.Errorf("cereri de scriere după FINISHED: %d", got-writes)
	}
}
