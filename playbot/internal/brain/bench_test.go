// Microbenchmark-uri pentru funcțiile de decizie, pe hărți de mărimi diferite:
//
//	go test -run ^$ -bench . -benchmem ./internal/brain
package brain

import (
	"fmt"
	"testing"

	"github.com/hackathon/playbot/internal/client"
)

var mapSizes = []int{24, 40, 100}

// syntheticMap are outposts avanposturi, 3 la zonă, unul din cinci în două zone.
func syntheticMap(outposts, teams int) *MapModel {
	state := &client.GameStateInfo{Phase: "LOBBY", AuctionSettings: client.AuctionSettings{MaxStoresPerTeam: 2},
		TeamDisplayNames: map[string]string{}}
	for i := range teams {
		state.TeamDisplayNames[fmt.Sprintf("echipa %d", i)] = ""
	}
	zones := max(1, outposts*3/10)
	for z := range zones {
		state.Zones = append(state.Zones, client.ZoneInfo{Name: fmt.Sprintf("z%d", z), Population: 335 * teams / zones})
	}
	for i := range outposts {
		id := int64(i + 1)
		state.Stores = append(state.Stores, client.PublicStore{Id: id, Name: fmt.Sprintf("a%d", i)})
		state.Zones[i%zones].StoreIds = append(state.Zones[i%zones].StoreIds, id)
		if i%5 == 0 {
			other := (i + 1) % zones
			state.Zones[other].StoreIds = append(state.Zones[other].StoreIds, id)
		}
	}
	var suppliers []client.Supplier
	for i, price := range []int64{18, 19, 22, 23, 23, 23, 24} {
		suppliers = append(suppliers, client.Supplier{Id: int64(i + 1), PricePerUnit: price, CapacityPerTick: 1000})
	}
	m := NewMapModel(state, suppliers)
	for i := range outposts {
		m.Outposts[fmt.Sprintf("a%d", i)].Capacity = 310 + 40*(i*7%6)
	}
	return m
}

var benchParams = ValuationParams{ContractDuration: 20, PlayingTicks: 600}

func onSizes(b *testing.B, f func(b *testing.B, m *MapModel)) {
	for _, n := range mapSizes {
		m := syntheticMap(n, 20)
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.ReportAllocs()
			f(b, m)
		})
	}
}

func BenchmarkEstimateOutpost(b *testing.B) {
	onSizes(b, func(b *testing.B, m *MapModel) {
		for range b.N {
			EstimateOutpost(m, "a1", benchParams)
		}
	})
}

func BenchmarkEstimateAll(b *testing.B) {
	onSizes(b, func(b *testing.B, m *MapModel) {
		for range b.N {
			EstimateAll(m, benchParams)
		}
	})
}

func BenchmarkRemainingPool(b *testing.B) {
	onSizes(b, func(b *testing.B, m *MapModel) {
		current := EstimateOutpost(m, "a1", benchParams)
		for range b.N {
			RemainingPool(m, current, benchParams)
		}
	})
}

func BenchmarkSafety(b *testing.B) {
	onSizes(b, func(b *testing.B, m *MapModel) {
		for range b.N {
			SafetyMargin(m, "a1", 0)
			MustBid(m, "a1", 0)
		}
	})
}

// BenchmarkAuctionDecision este tot ce face botul când revede o rundă deschisă.
func BenchmarkAuctionDecision(b *testing.B) {
	onSizes(b, func(b *testing.B, m *MapModel) {
		r := &Runner{}
		r.World.Map, r.World.Cash, r.World.MyName, r.maxDuration = m, 100000, "echipa 0", 20
		r.Config.PlayingTicks = 600
		a := client.AuctionEvent{RoundId: 1, StoreName: "a1", Status: "OPEN", CurrentHighBid: 100}
		for range b.N {
			DecideBid(r.auctionInput(a))
		}
	})
}

// zoneStats este instantaneul din PLAYING al unei hărți.
func zoneStats(m *MapModel) []client.ZoneStat {
	byZone := make(map[string]*client.ZoneStat)
	var zones []client.ZoneStat
	for name, population := range m.Population {
		byZone[name] = &client.ZoneStat{ZoneName: name, Population: population}
	}
	for _, o := range m.Outposts {
		for _, z := range o.Zones {
			byZone[z].Stores = append(byZone[z].Stores, client.StoreStat{StoreId: o.ID, Rating: 3, OwnerTeam: "x"})
		}
	}
	for _, z := range byZone {
		zones = append(zones, *z)
	}
	return zones
}

func BenchmarkMaxDemand(b *testing.B) {
	onSizes(b, func(b *testing.B, m *MapModel) {
		zones := zoneStats(m)
		for range b.N {
			MaxDemand(2, zones)
		}
	})
}

func BenchmarkPrice(b *testing.B) {
	in := PriceInput{R: 64, UnitCost: 19, Stock: 120, Incoming: 54, Capacity: 400, MaxDemand: 300,
		State: PriceState{DemandFactor: 1}}
	b.ReportAllocs()
	for range b.N {
		Price(in)
	}
}

// BenchmarkSupplierChoice și BenchmarkContractPlanning: alegerea forajului intră
// în PlanContracts, deci le măsurăm cu un avanpost și 7, respectiv 28 de foraje,
// apoi cu mai multe avanposturi.
func BenchmarkSupplierChoice(b *testing.B) {
	for _, n := range []int{7, 28} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			in := supplyCase()
			in.Suppliers = nil
			for i := range n {
				in.Suppliers = append(in.Suppliers, client.Supplier{Id: int64(i + 1), PricePerUnit: int64(18 + i%7), CapacityPerTick: 10})
			}
			b.ReportAllocs()
			for range b.N {
				PlanContracts(in)
			}
		})
	}
}

func BenchmarkContractPlanning(b *testing.B) {
	for _, stores := range []int{1, 2, 10} {
		b.Run(fmt.Sprint(stores), func(b *testing.B) {
			in := supplyCase()
			in.Stores = nil
			for i := range stores {
				in.Stores = append(in.Stores, StoreSupply{ID: int64(i + 1), Capacity: 400, ExpectedSales: 54})
			}
			b.ReportAllocs()
			for range b.N {
				PlanContracts(in)
			}
		})
	}
}
