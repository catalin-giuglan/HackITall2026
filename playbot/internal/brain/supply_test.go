package brain

import (
	"testing"

	"github.com/hackathon/playbot/internal/client"
)

func supplyCase() SupplyInput {
	return SupplyInput{
		Tick: 100, TicksLeft: 500, MaxDuration: 20, Cash: 100000,
		Stores:    []StoreSupply{{ID: 7, Capacity: 600, ExpectedSales: 54}},
		Suppliers: []client.Supplier{{Id: 2, PricePerUnit: 18, CapacityPerTick: 593}},
	}
}

func running(quantity int, endTick int64) []client.ContractState {
	return []client.ContractState{{StoreId: 7, SupplierId: 2, QuantityPerTick: quantity, EndTick: endTick, Status: "ACTIVE"}}
}

func TestPlanContracts(t *testing.T) {
	cases := []struct {
		name   string
		change func(in *SupplyInput)
		want   int // cantitatea totală comandată
	}{
		{"fără stoc", func(in *SupplyInput) {}, 54},
		{"contract care mai ține", func(in *SupplyInput) { in.Stores[0].Contracts = running(54, 110) }, 0},
		{"se termină la tick-ul următor", func(in *SupplyInput) { in.Stores[0].Contracts = running(54, 101) }, 54},
		{"cash puțin: contract scurt", func(in *SupplyInput) { in.Cash = 5000 }, 54},
		{"cash foarte puțin", func(in *SupplyInput) { in.Cash = 900 }, 10},
		{"final de meci", func(in *SupplyInput) { in.TicksLeft = 2 }, 0},
		{"completare prea mică", func(in *SupplyInput) { in.Stores[0].Contracts = running(51, 110) }, 0},
		{"stoc mare", func(in *SupplyInput) { in.Stores[0].Stock = 600 }, 27},
	}
	for _, c := range cases {
		in := supplyCase()
		c.change(&in)
		got := 0
		for _, r := range PlanContracts(in) {
			got += r.QuantityPerTick
		}
		if got != c.want {
			t.Errorf("%s: %d unități, așteptat %d", c.name, got, c.want)
		}
	}
}

func TestPlanContractsFillsBothStoresWhenCashIsShort(t *testing.T) {
	in := supplyCase()
	in.Cash = 10000
	in.Stores = []StoreSupply{{ID: 7, ExpectedSales: 54}, {ID: 8, ExpectedSales: 54}}
	got := PlanContracts(in)
	if len(got) != 2 || got[0].QuantityPerTick != 54 || got[1].QuantityPerTick != 54 || got[0].DurationTicks != 5 {
		t.Errorf("comenzi: %+v", got)
	}
}

func TestPlanContractsSpreadsOverSuppliers(t *testing.T) {
	in := supplyCase()
	in.Suppliers = []client.Supplier{
		{Id: 1, PricePerUnit: 23, CapacityPerTick: 700},
		{Id: 2, PricePerUnit: 18, CapacityPerTick: 593, UsedCapacity: 573}, // 20 libere
	}
	got := PlanContracts(in)
	if len(got) != 2 || got[0].SupplierId != 2 || got[0].QuantityPerTick != 20 ||
		got[1].SupplierId != 1 || got[1].QuantityPerTick != 34 {
		t.Errorf("comenzi: %+v", got)
	}
}

func queued(id, supplier, submitted int64) client.ContractState {
	return client.ContractState{ContractId: id, SupplierId: supplier, Status: "QUEUED",
		DurationTicks: 20, EndTick: submitted + 20}
}

func TestQueuePremiums(t *testing.T) {
	var q QueuePremiums
	check := func(what string, got map[int64]int64, want int64) {
		t.Helper()
		if got[2] != want {
			t.Errorf("%s: adaos %d, așteptat %d", what, got[2], want)
		}
	}
	check("abia trimis", q.Observe(100, []client.ContractState{queued(1, 2, 100)}), 0)
	check("a pierdut un rând", q.Observe(101, []client.ContractState{queued(1, 2, 100)}), 1)
	check("același contract nu se numără iar", q.Observe(102, []client.ContractState{queued(1, 2, 100)}), 1)
	check("două blocate deodată urcă o dată", q.Observe(110, []client.ContractState{queued(2, 2, 105), queued(3, 2, 105)}), 2)
	for i := range int64(20) {
		q.Observe(120+i, []client.ContractState{queued(10+i, 2, 100)})
	}
	check("plafon", q.Observe(140, nil), maxPremium)
	check("coboară după liniște", q.Observe(139+premiumDecayTicks, nil), maxPremium-1)
}

func TestPlanContractsOutbidsOrSwitches(t *testing.T) {
	in := supplyCase()
	in.Suppliers = []client.Supplier{
		{Id: 2, PricePerUnit: 18, CapacityPerTick: 593},
		{Id: 4, PricePerUnit: 19, CapacityPerTick: 621},
	}
	for premium, want := range map[int64]struct{ supplier, price int64 }{
		0: {2, 18},
		1: {4, 19}, // la același preț oferit, mergem unde nu ne-am blocat
		3: {4, 19},
	} {
		in.Premiums = map[int64]int64{2: premium}
		got := PlanContracts(in)
		if len(got) != 1 || got[0].SupplierId != want.supplier || got[0].OfferedPrice != want.price {
			t.Errorf("adaos %d: %+v", premium, got)
		}
	}
	in.Suppliers = in.Suppliers[:1]
	in.Premiums = map[int64]int64{2: 2}
	if got := PlanContracts(in); len(got) != 1 || got[0].OfferedPrice != 20 {
		t.Errorf("un singur foraj: %+v", got)
	}
}

func TestPlanContractsQueuesWhenAllFull(t *testing.T) {
	in := supplyCase()
	in.Suppliers[0].UsedCapacity = 593
	got := PlanContracts(in)
	if len(got) != 1 || got[0].OfferedPrice != 19 || got[0].QuantityPerTick != 54 {
		t.Errorf("comenzi: %+v", got)
	}
}
