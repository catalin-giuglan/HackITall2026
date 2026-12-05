package brain

import (
	"context"
	"testing"

	"github.com/hackathon/playbot/internal/client"
)

func restoreTradeParams(t *testing.T) {
	t.Helper()
	numbers := make(map[string]float64)
	for name, p := range tradeNumbers {
		numbers[name] = *p.value
	}
	counts := make(map[string]int64)
	for name, p := range tradeCounts {
		counts[name] = *p.value
	}
	t.Cleanup(func() {
		for name, p := range tradeNumbers {
			*p.value = numbers[name]
		}
		for name, p := range tradeCounts {
			*p.value = counts[name]
		}
	})
}

func set(t *testing.T, spec string) {
	t.Helper()
	if err := SetAuctionParam(spec); err != nil {
		t.Fatal(err)
	}
}

func TestTradeParamDefaults(t *testing.T) {
	numbers := map[string]float64{"maxDiscount": 0.15, "discountStep": 0.01, "learnRate": 0.2,
		"topUpShare": 0.1, "priceFactor": 1}
	counts := map[string]int64{"maxPremium": 6, "premiumDecayTicks": 40, "shortContract": 5,
		"minContractTicks": 3, "stuckQueueTicks": 3}
	if len(numbers) != len(tradeNumbers) || len(counts) != len(tradeCounts) {
		t.Fatal("lista de parametri s-a schimbat")
	}
	for name, want := range numbers {
		if got := *tradeNumbers[name].value; got != want {
			t.Errorf("%s = %v, așteptat %v", name, got, want)
		}
	}
	for name, want := range counts {
		if got := *tradeCounts[name].value; got != want {
			t.Errorf("%s = %v, așteptat %v", name, got, want)
		}
	}
}

func TestTradeParamRejects(t *testing.T) {
	restoreTradeParams(t)
	for _, spec := range []string{"priceFactor=0", "priceFactor=NaN", "learnRate=2", "maxPremium=-1",
		"maxPremium=1.5", "minContractTicks=1", "shortContract=0", "stuckQueueTicks=0"} {
		if err := SetAuctionParam(spec); err == nil {
			t.Errorf("%q ar fi trebuit respins", spec)
		}
	}
}

func TestPriceFactor(t *testing.T) {
	restoreTradeParams(t)
	in := PriceInput{R: 40, UnitCost: 20, Stock: 100, MaxDemand: 100}
	base := Price(in)
	if base != 30 {
		t.Fatalf("implicit %d", base)
	}
	set(t, "priceFactor=0.9")
	if got := Price(in); got != 27 {
		t.Errorf("0.9: %d", got)
	}
	set(t, "priceFactor=1.1")
	if got := Price(in); got <= base {
		t.Errorf("1.1: %d", got)
	}
	set(t, "priceFactor=0.1")
	if got := Price(PriceInput{R: 2, UnitCost: 1, Stock: 100, MaxDemand: 100}); got != 1 {
		t.Errorf("sub 1: %d", got)
	}
}

func TestAdaptParams(t *testing.T) {
	restoreTradeParams(t)
	seen := Observation{PrevStock: 100, Stock: 50, ForecastSales: 100, Rating: 1, ZoneAvgRating: 2, HasRivals: true}
	state := PriceState{DemandFactor: 1, Discount: 0.1}
	base := Adapt(state, seen)
	set(t, "learnRate=0.5")
	if got := Adapt(state, seen); got.DemandFactor >= base.DemandFactor {
		t.Errorf("learnRate: %v", got)
	}
	set(t, "discountStep=0.03")
	if got := Adapt(state, seen); got.Discount <= base.Discount {
		t.Errorf("discountStep: %v", got)
	}
	set(t, "maxDiscount=0")
	if got := Adapt(state, seen); got.Discount != 0 {
		t.Errorf("maxDiscount: %v", got)
	}
}

func TestPremiumParams(t *testing.T) {
	restoreTradeParams(t)
	queued := []client.ContractState{{ContractId: 1, SupplierId: 1, Status: "QUEUED", DurationTicks: 10, EndTick: 10}}
	var base QueuePremiums
	if got := base.Observe(1, queued)[1]; got != 1 {
		t.Fatalf("implicit %d", got)
	}
	if got := base.Observe(11, nil)[1]; got != 1 {
		t.Fatalf("implicit nu coboară așa devreme: %d", got)
	}
	set(t, "premiumDecayTicks=10")
	if got := base.Observe(12, nil)[1]; got != 0 {
		t.Errorf("premiumDecayTicks: %d", got)
	}
	set(t, "maxPremium=0")
	var none QueuePremiums
	if got := none.Observe(1, queued)[1]; got != 0 {
		t.Errorf("maxPremium: %d", got)
	}
}

func TestPlanContractParams(t *testing.T) {
	restoreTradeParams(t)
	input := func(cash, ticks int64, stock int) SupplyInput {
		in := SupplyInput{Tick: 1, TicksLeft: ticks, MaxDuration: 20, Cash: cash,
			Suppliers: []client.Supplier{{Id: 1, PricePerUnit: 10, CapacityPerTick: 1000}},
			Stores:    []StoreSupply{{ID: 1, Capacity: 1000, ExpectedSales: 100}}}
		if stock > 0 { // acoperit în proporție de 95% de un contract
			in.Stores[0].Contracts = []client.ContractState{{Status: "ACTIVE", EndTick: 100, QuantityPerTick: stock}}
		}
		return in
	}
	if got := PlanContracts(input(2000, 100, 0)); len(got) != 1 || got[0].DurationTicks != 5 {
		t.Fatalf("implicit, bani puțini: %+v", got)
	}
	set(t, "shortContract=3")
	if got := PlanContracts(input(2000, 100, 0)); len(got) != 1 || got[0].DurationTicks != 3 {
		t.Errorf("shortContract: %+v", got)
	}
	if got := PlanContracts(input(1e6, 100, 95)); len(got) != 0 {
		t.Fatalf("implicit nu completează 5%%: %+v", got)
	}
	set(t, "topUpShare=0.02")
	if got := PlanContracts(input(1e6, 100, 95)); len(got) != 1 {
		t.Errorf("topUpShare: %+v", got)
	}
	if got := PlanContracts(input(1e6, 3, 0)); len(got) != 1 {
		t.Fatalf("implicit semnează la 3 tick-uri: %+v", got)
	}
	set(t, "minContractTicks=4")
	if got := PlanContracts(input(1e6, 3, 0)); len(got) != 0 {
		t.Errorf("minContractTicks: %+v", got)
	}
}

func TestStuckQueueParam(t *testing.T) {
	restoreTradeParams(t)
	r, fake := testRunner(t)
	r.World.Tick = 2
	// Trimis la tick-ul 0, încă în coadă după 2 tick-uri.
	r.World.Contracts = []client.ContractState{{ContractId: 7, Status: "QUEUED", DurationTicks: 10, EndTick: 10}}
	r.cancelStuck(context.Background())
	if got := fake.count("DELETE"); got != 0 {
		t.Fatalf("implicit anulează prea devreme: %d", got)
	}
	set(t, "stuckQueueTicks=1")
	r.cancelStuck(context.Background())
	if got := fake.count("DELETE"); got != 1 {
		t.Errorf("stuckQueueTicks: %d anulări", got)
	}
}
