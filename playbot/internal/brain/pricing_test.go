package brain

import "testing"

func TestPrice(t *testing.T) {
	base := PriceInput{R: 65.57, UnitCost: 18.95, Capacity: 600, MaxDemand: 150, State: PriceState{DemandFactor: 1}}
	for stock, want := range map[int]int64{80: 43, 30: 53, 0: 66} {
		in := base
		in.Stock = stock
		if got := Price(in); got != want {
			t.Errorf("stoc %d: preț %d, așteptat %d", stock, got, want)
		}
	}
	in := base
	in.MaxDemand = 0
	if got := Price(in); got != 66 {
		t.Errorf("fără cerere: %d", got)
	}
	in = base
	in.Stock, in.UnitCost, in.State.Discount = 600, 60, 0.15
	if got := Price(in); got < 60 {
		t.Errorf("sub cost: %d", got)
	}
}

func TestAdapt(t *testing.T) {
	s := PriceState{DemandFactor: 1}
	// Am vândut 60 din 50 prognozate și avem încă marfă: cererea e mai mare.
	up := Adapt(s, Observation{PrevStock: 20, Delivered: 60, Stock: 20, ForecastSales: 50})
	near(t, "factor", up.DemandFactor, 1.04, 0.001)
	// Raft gol: nu învățăm nimic despre cerere.
	empty := Adapt(s, Observation{PrevStock: 0, Delivered: 30, Stock: 0, ForecastSales: 50})
	near(t, "factor la raft gol", empty.DemandFactor, 1, 0.001)

	behind := Observation{Stock: 5, Rating: 2.8, ZoneAvgRating: 3, HasRivals: true}
	for range 50 {
		s = Adapt(s, behind)
	}
	near(t, "reducere maximă", s.Discount, 0.15, 0.001)
	near(t, "singuri în zonă", Adapt(s, Observation{}).Discount, 0, 0.001)
}
