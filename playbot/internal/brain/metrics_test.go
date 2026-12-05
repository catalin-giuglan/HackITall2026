package brain

import (
	"context"
	"testing"

	"github.com/hackathon/playbot/internal/client"
	"github.com/hackathon/playbot/internal/telemetry"
)

func TestContractLifecycleIsCounted(t *testing.T) {
	r, _ := testRunner(t)
	m := telemetry.New()
	r.Config.Metrics, r.track = m, newTracker()
	r.World.Phase, r.World.Tick = "PLAYING", 10
	state := func(id int64, status string, price int64) client.ContractState {
		return client.ContractState{ContractId: id, SupplierId: 1, StoreId: 1, QuantityPerTick: 2,
			OfferedPrice: price, DurationTicks: 10, EndTick: 20, Status: status}
	}
	r.observeContracts(client.ContractsEvent{Contracts: []client.ContractState{
		state(1, "QUEUED", 19), state(2, "QUEUED", 18), state(3, "QUEUED", 18)}})
	start := int64(13)
	active := state(1, "ACTIVE", 19)
	active.StartTick = &start
	r.World.Tick = 13
	r.observeContracts(client.ContractsEvent{Contracts: []client.ContractState{active}, Expired: []int64{2}, Cancelled: []int64{3}})
	// Aceleași ID-uri vin în fiecare instantaneu: se numără o singură dată.
	r.observeContracts(client.ContractsEvent{Expired: []int64{1, 2}, Cancelled: []int64{3}})

	got := m.Report()
	want := map[string]int64{"contracts.seen": 3, "contracts.activated": 1, "contracts.completed": 1,
		"contracts.expired_queued": 1, "contracts.cost_expired_queued": 360,
		"contracts.cancelled": 1, "contracts.cost_cancelled": 360}
	for name, value := range want {
		if got.Counters[name] != value {
			t.Errorf("%s = %d, așteptat %d", name, got.Counters[name], value)
		}
	}
	if wait := got.Dists["contracts.queue_wait_ticks"]; wait.Max != 3 {
		t.Errorf("așteptare în coadă: %+v", wait)
	}
}

func TestSkippedAndDuplicateTicks(t *testing.T) {
	r, _ := testRunner(t)
	m := telemetry.New()
	r.Config.Metrics, r.track = m, newTracker()
	for _, tick := range []int64{0, 1, 1, 4, 3, 5} {
		r.measuredHandle(context.Background(), client.Event{Tick: &client.TickEvent{Tick: tick, Phase: "PLAYING"}}, 0)
	}
	got := m.Report().Counters
	if got["ticks.seen"] != 4 || got["ticks.skipped"] != 2 || got["ticks.duplicate"] != 1 || got["ticks.outdated"] != 1 {
		t.Errorf("%v", got)
	}
}

func TestStoreSalesAreEstimatedFromStock(t *testing.T) {
	r, _ := testRunner(t)
	m := telemetry.New()
	r.Config.Metrics, r.track = m, newTracker()
	store := client.StoreState{StoreId: 1, StoreName: "Unu", ShelfCapacity: 100}
	r.World.Tick = 1
	r.observeStore(store, 90, storeMemory{}, 50, nil)
	// Aveam 90 și veneau 30: încap 10, 20 se pierd. Rămân 95, deci s-au vândut 5.
	r.World.Tick = 2
	r.observeStore(store, 95, storeMemory{tick: 1, stock: 90, incoming: 30}, 50, nil)
	r.finishMetrics()
	s := m.Report().Records["stores"][0].(StoreRecord)
	if s.Delivered != 10 || s.Overflow != 20 || s.Units != 5 || s.Revenue != 250 || s.Ticks != 2 {
		t.Errorf("%+v", s)
	}
}
