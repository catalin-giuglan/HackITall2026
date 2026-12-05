package brain

import (
	"cmp"
	"math"
	"slices"

	"github.com/hackathon/playbot/internal/client"
)

const (
	procurementOrdersPerTick = 6
	procurementProbeCashDiv  = 10
	// The planning estimate uses the practice default. The exposure limit
	// still counts the entire upfront cost, even if a game refunds less.
	procurementCancelShare = 0.20
)

// ProcurementState uses public supplier snapshots and acknowledged own orders.
// A free-capacity snapshot is evidence of a possible fit, not a reservation.
type ProcurementState struct {
	suppliers  map[int64]procurementSupplier
	submitted  []procurementAttempt
	probeAfter int64
}

type procurementSupplier struct {
	free, lastOpening  int
	openingTick        int64
	fitWins, fitMisses int
}

type procurementAttempt struct {
	tick    int64
	request client.ContractRequest
}

type procurementQuote struct {
	supplier  client.Supplier
	free      int
	signal    procurementSupplier
	contested bool
}

// RecordSubmitted keeps only acknowledged requests that initially fitted the
// observed capacity. Stalled speculative orders cannot increase the premium.
func (p *ProcurementState) RecordSubmitted(tick int64, request client.ContractRequest) {
	if request.QuantityPerTick <= p.suppliers[request.SupplierId].free {
		p.submitted = append(p.submitted, procurementAttempt{tick, request})
	}
}

func (p *ProcurementState) observe(in SupplyInput) {
	if p.suppliers == nil {
		p.suppliers = make(map[int64]procurementSupplier, len(in.Suppliers))
	}
	for _, s := range in.Suppliers {
		signal := p.suppliers[s.Id]
		signal.free = max(0, s.CapacityPerTick-s.UsedCapacity)
		if signal.free > 0 {
			signal.lastOpening, signal.openingTick = signal.free, in.Tick
		}
		p.suppliers[s.Id] = signal
	}

	awaiting := p.submitted[:0]
	for _, attempt := range p.submitted {
		if age := in.Tick - attempt.tick; age <= 0 {
			awaiting = append(awaiting, attempt)
			continue
		} else if age > 2 {
			continue
		}
		request := attempt.request
		resolved := false
		for _, store := range in.Stores {
			if store.ID != request.StoreId {
				continue
			}
			for _, c := range store.Contracts {
				if c.ContractId <= 0 || c.SupplierId != request.SupplierId ||
					c.EndTick-int64(c.DurationTicks) != attempt.tick ||
					c.QuantityPerTick != request.QuantityPerTick ||
					c.DurationTicks != request.DurationTicks || c.OfferedPrice != request.OfferedPrice {
					continue
				}
				signal := p.suppliers[c.SupplierId]
				switch {
				case c.Status == "ACTIVE":
					signal.fitWins = min(8, signal.fitWins+1)
					signal.fitMisses = max(0, signal.fitMisses-1)
				case c.Status == "QUEUED" && signal.free >= c.QuantityPerTick:
					// Apparent fit persisted. Another request or a release
					// after queue processing may explain the stalled order.
					signal.fitMisses = min(8, signal.fitMisses+1)
				}
				p.suppliers[c.SupplierId] = signal
				resolved = true
				break
			}
			break
		}
		if !resolved {
			awaiting = append(awaiting, attempt)
		}
	}
	p.submitted = awaiting
}

func (q procurementQuote) fitCost(duration int64) (price int64, cost float64) {
	price = q.supplier.PricePerUnit + min(maxPremium, int64(q.signal.fitMisses/2))
	chance := float64(q.signal.fitWins+3) / float64(q.signal.fitWins+q.signal.fitMisses+4)
	return price, procurementEffectiveCost(price, duration, duration-1, chance)
}

func procurementEffectiveCost(price, duration, deliveries int64, chance float64) float64 {
	// The success cases pay the full price. Failed cases contribute the
	// expected cancellation loss, never units. Chance is a planning estimate.
	return float64(price) * float64(duration) / float64(deliveries) *
		(1 + procurementCancelShare*(1-chance)/chance)
}

// Plan preserves the requested ceiling. It shortens contracts under liquidity
// pressure and treats queued quantities only as exposure and potential overflow.
func (p *ProcurementState) Plan(in SupplyInput, prices map[int64]int64, fresh, allowProbe bool) []client.ContractRequest {
	duration := min(int64(in.MaxDuration), in.TicksLeft)
	minimum := minContractTicks
	if in.MaxDuration == 2 {
		minimum = 2
	}
	if !fresh || duration < minimum || in.Cash <= 0 || len(in.Suppliers) == 0 {
		return nil
	}
	p.observe(in)

	ownedQueue := make(map[int64]int)
	var queuedCost int64
	for _, store := range in.Stores {
		for _, c := range store.Contracts {
			if c.Status == "QUEUED" && c.EndTick > in.Tick && c.QuantityPerTick > 0 && c.OfferedPrice > 0 {
				ownedQueue[c.SupplierId] += c.QuantityPerTick
				queuedCost += int64(c.QuantityPerTick) * c.OfferedPrice * int64(c.DurationTicks)
			}
		}
	}
	quotes := make([]procurementQuote, 0, len(in.Suppliers))
	lowest := int64(math.MaxInt64)
	for _, s := range in.Suppliers {
		if s.PricePerUnit <= 0 || s.CapacityPerTick <= 0 {
			continue
		}
		signal := p.suppliers[s.Id]
		quotes = append(quotes, procurementQuote{
			supplier: s, free: max(0, signal.free-ownedQueue[s.Id]), signal: signal,
			contested: signal.fitMisses > 0 || (s.QueuedQuantity != nil && *s.QueuedQuantity > int64(ownedQueue[s.Id])),
		})
		lowest = min(lowest, s.PricePerUnit)
	}
	if len(quotes) == 0 {
		return nil
	}

	var costPerTick int64
	for _, store := range in.Stores {
		costPerTick += int64(procurementNeed(store, in.Tick, duration)) * lowest
	}
	if costPerTick > 0 && in.Cash/costPerTick < duration {
		duration = max(min(shortContract, duration), in.Cash/costPerTick, minimum)
	}

	slices.SortStableFunc(quotes, func(a, b procurementQuote) int {
		_, ac := a.fitCost(duration)
		_, bc := b.fitCost(duration)
		return cmp.Compare(ac, bc)
	})
	available := in.Cash
	if queuedCost > 0 {
		// Avoid compounding unresolved exposure when a fresh opportunity appears.
		available = max(0, min(in.Cash, in.Cash-in.Cash/3-queuedCost/3))
	}
	var requests []client.ContractRequest
	for i, store := range in.Stores {
		need := procurementNeed(store, in.Tick, duration)
		storeBudget := available
		if costPerTick > 0 && available/costPerTick < duration {
			storeBudget /= int64(len(in.Stores) - i)
		}
		for k := range quotes {
			if need <= 0 || len(requests) >= procurementOrdersPerTick {
				break
			}
			q := &quotes[k]
			price, effectiveCost := q.fitCost(duration)
			if q.free <= 0 || float64(prices[store.ID]) <= effectiveCost {
				continue
			}
			quantity := min(need, q.free, int(storeBudget/price/duration))
			if q.contested {
				quantity = min(quantity, max(1, q.supplier.CapacityPerTick/2))
			}
			if quantity <= 0 {
				continue
			}
			requests = append(requests, client.ContractRequest{
				SupplierId: q.supplier.Id, StoreId: store.ID, QuantityPerTick: quantity,
				OfferedPrice: price, DurationTicks: int(duration),
			})
			cost := int64(quantity) * price * duration
			storeBudget, available = storeBudget-cost, available-cost
			q.free, need = q.free-quantity, need-quantity
		}
	}
	if len(requests) > 0 || !allowProbe || queuedCost > 0 || in.Tick < p.probeAfter {
		return requests
	}
	if probe, ok := procurementProbe(in, quotes, prices, duration, minimum); ok {
		p.probeAfter = in.Tick + int64(probe.DurationTicks)
		return append(requests, probe)
	}
	return requests
}

func procurementNeed(store StoreSupply, tick, duration int64) int {
	var active, queued int
	for _, c := range store.Contracts {
		if c.EndTick < tick+2 {
			continue
		}
		switch c.Status {
		case "ACTIVE":
			active += c.QuantityPerTick
		case "QUEUED":
			queued += c.QuantityPerTick
		}
	}
	sales := store.ExpectedSales
	if store.Capacity > 0 {
		sales = math.Min(sales, float64(store.Capacity))
	}
	excess := math.Max(0, float64(store.Stock)-sales)
	want := sales - float64(active) - excess/float64(duration)
	if want < math.Max(1, topUpShare*sales) {
		return 0
	}
	quantity := int(math.Round(want))
	if store.Capacity > 0 {
		// If queued orders all activate, don't order beyond the remaining shelf.
		quantity = min(quantity, max(0, store.Capacity-int(excess)-active-queued))
	}
	return quantity
}

func procurementProbe(in SupplyInput, quotes []procurementQuote, prices map[int64]int64, duration, minimum int64) (client.ContractRequest, bool) {
	duration = min(duration, max(shortContract, minimum))
	if duration <= 2 {
		return client.ContractRequest{}, false // activation a tick late would deliver nothing
	}
	budget := in.Cash / procurementProbeCashDiv
	bestValue := 0.0
	var best client.ContractRequest
	for _, q := range quotes {
		if q.free > 0 {
			continue
		}
		// An observed opening or one of our own imminent releases is evidence.
		// Other teams' contract schedules are invisible. A price cannot free slots.
		opening := 0
		if in.Tick-q.signal.openingTick <= shortContract {
			opening = q.signal.lastOpening
		}
		for _, store := range in.Stores {
			for _, c := range store.Contracts {
				if c.SupplierId == q.supplier.Id && c.Status == "ACTIVE" && c.EndTick == in.Tick+1 {
					opening = max(opening, c.QuantityPerTick)
				}
			}
		}
		if opening <= 0 {
			continue
		}
		price := q.supplier.PricePerUnit
		const probeChance = 0.5
		deliveries := duration - 2
		effectiveCost := procurementEffectiveCost(price, duration, deliveries, probeChance)
		for _, store := range in.Stores {
			need := procurementNeed(store, in.Tick, duration)
			quantity := min(need, opening, max(1, q.supplier.CapacityPerTick/8), int(budget/price/duration))
			value := (float64(prices[store.ID]) - effectiveCost) * float64(quantity) * float64(deliveries) * probeChance
			if quantity <= 0 || value <= bestValue {
				continue
			}
			bestValue = value
			best = client.ContractRequest{
				SupplierId: q.supplier.Id, StoreId: store.ID, QuantityPerTick: quantity,
				OfferedPrice: price, DurationTicks: int(duration),
			}
		}
	}
	return best, bestValue > 0
}
