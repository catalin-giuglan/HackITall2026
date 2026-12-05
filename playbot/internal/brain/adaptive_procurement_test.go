package brain

import (
	"slices"
	"testing"

	"github.com/hackathon/playbot/internal/client"
)

func TestAdaptiveProcurementKeepsHealthyOrder(t *testing.T) {
	in := supplyCase()
	p := ProcurementState{}
	got := p.Plan(in, map[int64]int64{7: 55}, true, true)
	if want := PlanContracts(in); !slices.Equal(got, want) {
		t.Fatalf("healthy order: got %+v, want %+v", got, want)
	}
}

func TestAdaptiveProcurementUsesAlternativesWhileOwnOrderWaits(t *testing.T) {
	in := supplyCase()
	in.Suppliers[0].UsedCapacity = in.Suppliers[0].CapacityPerTick
	in.Suppliers = append(in.Suppliers, client.Supplier{Id: 3, PricePerUnit: 19, CapacityPerTick: 150})
	in.Stores[0].Contracts = []client.ContractState{
		{ContractId: 2, SupplierId: 2, Status: "QUEUED", QuantityPerTick: 54, DurationTicks: 10, OfferedPrice: 18, EndTick: 108},
	}
	p := ProcurementState{}
	got := p.Plan(in, map[int64]int64{7: 55}, true, true)
	if len(got) != 1 || got[0].SupplierId != 3 || got[0].QuantityPerTick != 54 {
		t.Fatalf("waiting inventory blocked an observable fit: %+v", got)
	}
}

func TestAdaptiveProcurementSplitsLargeFits(t *testing.T) {
	in := supplyCase()
	queued := int64(45)
	in.Suppliers = []client.Supplier{
		{Id: 2, PricePerUnit: 18, CapacityPerTick: 80, UsedCapacity: 30, QueuedQuantity: &queued},
		{Id: 3, PricePerUnit: 20, CapacityPerTick: 80, UsedCapacity: 65},
	}
	p := ProcurementState{}
	got := p.Plan(in, map[int64]int64{7: 60}, true, false)
	if len(got) != 2 || got[0].QuantityPerTick != 40 || got[1].QuantityPerTick != 14 {
		t.Fatalf("split must fit fragment sizes 50 and 15: %+v", got)
	}
}

func TestAdaptiveProcurementProbeRequiresRecentOpeningAndBoundedExposure(t *testing.T) {
	in := supplyCase()
	in.Cash = 1000
	in.Suppliers[0].CapacityPerTick = 100
	prices := map[int64]int64{7: 60}
	p := ProcurementState{}
	open := in.Suppliers[0]
	in.Suppliers[0].UsedCapacity = 100
	if got := p.Plan(in, prices, true, true); len(got) > 0 {
		t.Fatalf("probe without observations of openings: %+v", got)
	}
	in.Tick++
	in.Suppliers[0] = open
	p.Plan(in, prices, true, true)
	in.Tick++
	in.Suppliers[0].UsedCapacity = 100
	if got := p.Plan(in, prices, false, true); len(got) > 0 {
		t.Fatalf("purchase using stale capacity: %+v", got)
	}
	if got := p.Plan(in, prices, true, false); len(got) > 0 {
		t.Fatalf("probe in observed-fit mode: %+v", got)
	}
	got := p.Plan(in, prices, true, true)
	if len(got) != 1 || got[0].OfferedPrice != 18 || got[0].DurationTicks != 5 ||
		int64(got[0].QuantityPerTick*got[0].DurationTicks)*got[0].OfferedPrice > in.Cash/procurementProbeCashDiv {
		t.Fatalf("bounded nominal probe: %+v", got)
	}
	p.RecordSubmitted(in.Tick, got[0])
	in.Tick += stuckQueueTicks
	if got := p.Plan(in, prices, true, true); len(got) > 0 {
		t.Fatalf("immediate repeat after presumed cancellation: %+v", got)
	}
}

func TestAdaptiveProcurementDoesNotLearnPremiumFromPhysicalSaturation(t *testing.T) {
	in := supplyCase()
	p := ProcurementState{}
	prices := map[int64]int64{7: 60}
	for i := 0; i < 2; i++ {
		in.Suppliers[0].UsedCapacity = 0
		got := p.Plan(in, prices, true, false)
		if len(got) != 1 || got[0].OfferedPrice != 18 {
			t.Fatalf("unexpected premium from physical saturation: %+v", got)
		}
		order := got[0]
		p.RecordSubmitted(in.Tick, order)
		in.Stores[0].Contracts = []client.ContractState{
			{ContractId: int64(i + 1), SupplierId: order.SupplierId, Status: "QUEUED", QuantityPerTick: order.QuantityPerTick,
				OfferedPrice: order.OfferedPrice, DurationTicks: order.DurationTicks, EndTick: in.Tick + int64(order.DurationTicks)},
		}
		in.Tick++
		in.Suppliers[0].UsedCapacity = in.Suppliers[0].CapacityPerTick
		p.Plan(in, prices, true, false)
		in.Tick += 3
		in.Stores[0].Contracts = nil
	}
	in.Suppliers[0].UsedCapacity = 0
	got := p.Plan(in, prices, true, false)
	if len(got) != 1 || got[0].OfferedPrice != 18 {
		t.Fatalf("unexpected premium from physical saturation: %+v", got)
	}
}

func TestAdaptiveProcurementPremiumNeedsRepeatedFitMissesAndMargin(t *testing.T) {
	in := supplyCase()
	p := ProcurementState{}
	high := map[int64]int64{7: 60}
	for i := 0; i < 2; i++ {
		got := p.Plan(in, high, true, false)
		if len(got) != 1 || got[0].OfferedPrice != 18 {
			t.Fatalf("premium before repeated misses: %+v", got)
		}
		order := got[0]
		p.RecordSubmitted(in.Tick, order)
		in.Stores[0].Contracts = []client.ContractState{
			{ContractId: int64(i + 1), SupplierId: order.SupplierId, Status: "QUEUED",
				QuantityPerTick: order.QuantityPerTick, OfferedPrice: order.OfferedPrice,
				DurationTicks: order.DurationTicks, EndTick: in.Tick + int64(order.DurationTicks)},
		}
		in.Tick++
		p.Plan(in, high, true, false) // the observed capacity still fits the queued order
		in.Stores[0].Contracts = nil
		in.Tick += 3
	}
	if got := p.Plan(in, high, true, false); len(got) != 1 || got[0].OfferedPrice != 19 {
		t.Fatalf("expected a bounded premium after repeated misses: %+v", got)
	}
	if got := p.Plan(in, map[int64]int64{7: 19}, true, false); len(got) != 0 {
		t.Fatalf("premium leaves insufficient margin: %+v", got)
	}
}

func TestAdaptiveProcurementRespectsCashShortHorizonAndMargin(t *testing.T) {
	in := supplyCase()
	in.Cash = 725
	in.TicksLeft = 4
	in.Stores = append(in.Stores, StoreSupply{ID: 8, Capacity: 100, ExpectedSales: 54})
	p := ProcurementState{}
	got := p.Plan(in, map[int64]int64{7: 60, 8: 60}, true, true)
	var cost int64
	for _, order := range got {
		cost += order.OfferedPrice * int64(order.QuantityPerTick*order.DurationTicks)
		if int64(order.DurationTicks) > in.TicksLeft {
			t.Fatalf("order runs past the horizon: %+v", order)
		}
	}
	if len(got) != 2 || cost > in.Cash {
		t.Fatalf("expected replenishment for two stores within cash: orders %+v, cost %d", got, cost)
	}
	if got := p.Plan(in, map[int64]int64{7: 19, 8: 19}, true, true); len(got) > 0 {
		t.Fatalf("uneconomic orders: %+v", got)
	}
}
