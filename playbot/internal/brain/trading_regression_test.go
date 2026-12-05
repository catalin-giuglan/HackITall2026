package brain

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hackathon/playbot/internal/client"
)

func TestPlanContractsWithTwoTickServerLimit(t *testing.T) {
	in := supplyCase()
	in.MaxDuration = 2
	got := PlanContracts(in)
	if len(got) != 1 || got[0].DurationTicks != 2 {
		t.Fatalf("productive two-tick contract: %+v", got)
	}
	in.TicksLeft = 1
	if got := PlanContracts(in); len(got) != 0 {
		t.Fatalf("cannot deliver before the end: %+v", got)
	}
	in.TicksLeft, in.MaxDuration = 10, 1
	if got := PlanContracts(in); len(got) != 0 {
		t.Fatalf("a one-tick contract cannot deliver: %+v", got)
	}
}

func TestCancelQueuedBeforeItExpires(t *testing.T) {
	r, fake := testRunner(t)
	r.World.Tick = 11
	r.World.Contracts = []client.ContractState{
		{ContractId: 1, Status: "QUEUED", DurationTicks: 2, EndTick: 12},
		{ContractId: 2, Status: "QUEUED", DurationTicks: 3, EndTick: 12},
		{ContractId: 3, Status: "QUEUED", DurationTicks: 4, EndTick: 14},
		{ContractId: 4, Status: "ACTIVE", DurationTicks: 2, EndTick: 12},
		{ContractId: 5, Status: "QUEUED", DurationTicks: 3, EndTick: 11},
	}
	r.cancelStuck(context.Background())
	r.cancelStuck(context.Background()) // reconnect repeated the queued snapshot
	for id, want := range map[string]int{"1": 1, "2": 1, "3": 0, "4": 0, "5": 0} {
		if got := fake.count("DELETE /contracts/" + id); got != want {
			t.Errorf("contract %s: %d cancellations, want %d", id, got, want)
		}
	}
}

func TestTradingRequiresConfirmedPositivePrice(t *testing.T) {
	r, _ := testRunner(t)
	var orders atomic.Int64
	var priceAccepted atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/suppliers":
			w.Write([]byte(`[{"id":1,"productCategory":"PRODUCE","qualityTier":"STANDARD","pricePerUnit":18,"capacityPerTick":100}]`))
		case "/stores/1/pricing":
			if !priceAccepted.Load() {
				w.WriteHeader(http.StatusBadGateway)
			}
		case "/contracts":
			orders.Add(1)
		}
	}))
	t.Cleanup(server.Close)
	r.Client = client.New(server.URL, "key")
	r.World.Stores = []client.StoreState{{StoreId: 1, ShelfCapacity: 300}}
	r.World.Zones = []client.ZoneStat{{Population: 300, Stores: []client.StoreStat{{StoreId: 1, Rating: 3, OwnerTeam: "noi"}}}}
	r.Config.PlayingTicks = 100
	ctx := context.Background()

	r.World.Tick = 1
	r.onPlayingTick(ctx)
	if got := orders.Load(); got != 0 {
		t.Errorf("placed %d orders without a confirmed price", got)
	}
	priceAccepted.Store(true)
	r.World.Tick = 3
	r.onPlayingTick(ctx)
	if got := orders.Load(); got != 1 {
		t.Errorf("placed %d orders after price acknowledgement, want 1", got)
	}
	r.World.Tick = 100
	r.onPlayingTick(ctx)
	if got := orders.Load(); got != 1 {
		t.Errorf("placed %d orders after reaching the configured horizon, want 1", got)
	}
}

func TestAdaptiveProcurementWaitsForFreshSupplierCapacity(t *testing.T) {
	old := procurementMode
	t.Cleanup(func() { procurementMode = old })
	set(t, "procurementMode=2")
	for _, invalid := range []string{"procurementMode=-1", "procurementMode=3", "procurementMode=1.5"} {
		if err := SetAuctionParam(invalid); err == nil {
			t.Fatalf("invalid mode accepted: %s", invalid)
		}
	}

	r, _ := testRunner(t)
	var fresh atomic.Bool
	var orders atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/suppliers":
			if !fresh.Load() {
				w.WriteHeader(http.StatusBadGateway)
				return
			}
			w.Write([]byte(`[{"id":1,"productCategory":"PRODUCE","qualityTier":"STANDARD","pricePerUnit":18,"capacityPerTick":100}]`))
		case "/contracts":
			orders.Add(1)
		}
	}))
	t.Cleanup(server.Close)
	r.Client = client.New(server.URL, "key")
	r.Config.PlayingTicks = 100
	r.World.Stores = []client.StoreState{{StoreId: 1, ShelfCapacity: 300}}
	r.World.Zones = []client.ZoneStat{{Population: 300, Stores: []client.StoreStat{{StoreId: 1, Rating: 3, OwnerTeam: "noi"}}}}
	r.World.Tick = 1
	r.onPlayingTick(context.Background())
	if got := orders.Load(); got != 0 {
		t.Fatalf("placed %d orders using stale capacity", got)
	}
	fresh.Store(true)
	r.World.Tick = 2
	r.onPlayingTick(context.Background())
	if got := orders.Load(); got == 0 {
		t.Fatal("fresh supplier capacity did not trigger a profitable order")
	}
}

func TestAdaptiveProcurementDoesNotWriteFromSupersededTick(t *testing.T) {
	old := procurementMode
	t.Cleanup(func() { procurementMode = old })
	set(t, "procurementMode=1")

	r, _ := testRunner(t)
	var writes atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path == "/stream" {
			w.Header().Set("Content-Type", "text/event-stream")
			w.Write([]byte("event:tick\ndata:{\"tick\":12,\"phase\":\"PLAYING\"}\n\n"))
			w.(http.Flusher).Flush()
			<-req.Context().Done()
			return
		}
		if req.Method != http.MethodGet {
			writes.Add(1)
		}
	}))
	t.Cleanup(server.Close)
	r.Client = client.New(server.URL, "key")

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	select {
	case <-r.Client.StreamEvents(ctx):
	case <-ctx.Done():
		t.Fatal("did not receive the later tick")
	}
	r.World.Phase, r.World.Tick = "PLAYING", 10
	r.World.Contracts = []client.ContractState{
		{ContractId: 1, Status: "QUEUED", DurationTicks: 5, EndTick: 11},
	}
	r.timedPlayingTick(ctx)
	if got := writes.Load(); got != 0 {
		t.Fatalf("made %d writes after receiving a later tick", got)
	}
}
