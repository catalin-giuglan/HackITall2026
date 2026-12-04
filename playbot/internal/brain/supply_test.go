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

func TestPlanContractsQueuesWhenAllFull(t *testing.T) {
	in := supplyCase()
	in.Suppliers[0].UsedCapacity = 593
	got := PlanContracts(in)
	if len(got) != 1 || got[0].OfferedPrice != 19 || got[0].QuantityPerTick != 54 {
		t.Errorf("comenzi: %+v", got)
	}
}
