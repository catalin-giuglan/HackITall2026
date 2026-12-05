package brain

import (
	"context"
	"log/slog"
	"math"
	"regexp"
	"strconv"
	"time"

	"github.com/hackathon/playbot/internal/client"
)

// Tranzacționarea văzută din Runner. La fiecare tick de joc, pentru fiecare
// avanpost al nostru (tradeStore):
//
//  1. învățăm din ce s-a vândut în tick-ul trecut (Adapt, pricing.go);
//  2. punem prețul de vânzare (Price, pricing.go);
//  3. notăm cât ne așteptăm să vindem și cât trebuie aprovizionat.
//
// Apoi semnăm contractele pentru toate avanposturile deodată (PlanContracts,
// supply.go) și anulăm contractele rămase blocate în coadă.

// goods sunt datele despre marfă, comune tuturor avanposturilor într-un tick.
type goods struct {
	ours        sku     // singura marfă pe care o vindem
	reservation float64 // R: prețul la care nu mai cumpără nimeni
	low         float64 // cel mai mic preț de foraj pentru ea
	ticksLeft   int64
}

// timedPlayingTick este onPlayingTick plus cât a durat: în total, doar calculul
// și de la sosirea tick-ului până la ultima cerere.
func (r *Runner) timedPlayingTick(ctx context.Context) {
	m := r.Config.Metrics
	if m == nil {
		r.onPlayingTick(ctx)
		return
	}
	if !r.track.tickAt.IsZero() {
		m.Duration("sse.snapshot_age", time.Since(r.track.tickAt))
	}
	busy, start := m.Busy(), time.Now()
	r.onPlayingTick(ctx)
	total := time.Since(start)
	m.Add("ticks.decided", 1)
	m.Duration("decision.tick_total", total)
	m.Duration("decision.tick_compute", max(0, total-(m.Busy()-busy)))
	if !r.track.tickAt.IsZero() {
		m.Duration("cycle.tick", time.Since(r.track.tickAt))
	}
}

// onPlayingTick rulează o dată pe tick în PLAYING.
func (r *Runner) onPlayingTick(ctx context.Context) {
	w := &r.World
	// După o (re)conectare, zonele vin abia la tick-ul următor; fără ele cererea
	// ar ieși zero și am pune un preț la care nu cumpără nimeni.
	if len(w.Stores) == 0 || len(w.Zones) == 0 {
		r.Config.Metrics.Add("ticks.incomplete_state", 1)
		return
	}
	r.refreshSuppliers(ctx)
	if len(w.Suppliers) == 0 {
		return
	}

	// Vindem o singură marfă: a celui mai ieftin foraj.
	ours := skuOf(cheapest(w.Suppliers))
	suppliers := suppliersOf(w.Suppliers, ours)
	market := goods{
		ours:        ours,
		reservation: ReservationPrice(suppliers),
		low:         float64(cheapest(suppliers).PricePerUnit),
		ticksLeft:   r.ticksLeft(),
	}

	contracts := r.contracts()
	supply := SupplyInput{
		Tick: w.Tick, TicksLeft: market.ticksLeft, MaxDuration: r.maxDuration,
		Cash: w.Cash, Suppliers: suppliers,
		Premiums: r.queue.Observe(w.Tick, w.Contracts),
	}
	for _, store := range w.Stores {
		supply.Stores = append(supply.Stores, r.tradeStore(ctx, store, contracts, market))
	}

	for _, request := range PlanContracts(supply) {
		r.submit(ctx, request)
	}
	r.cancelStuck(ctx)
}

// tradeStore pune prețul unui avanpost și întoarce ce trebuie aprovizionat.
func (r *Runner) tradeStore(ctx context.Context, store client.StoreState, contracts []client.ContractState, market goods) StoreSupply {
	w := &r.World
	memory := r.memory(store.StoreId)
	stock := stockOf(store, market.ours)
	mine, incoming := contractsOf(contracts, store.StoreId, w.Tick)
	unitCost := r.unitCost(mine, market)
	maxDemand := MaxDemand(store.StoreId, w.Zones)
	rating, average, hasRivals := neighbours(store.StoreId, w.MyName, w.Zones)

	// 1. Învățăm din tick-ul trecut, dacă l-am văzut.
	if memory.tick > 0 && w.Tick == memory.tick+1 {
		delivered := min(memory.incoming, max(0, store.ShelfCapacity-memory.stock))
		memory.state = Adapt(memory.state, Observation{
			PrevStock: memory.stock, Delivered: delivered, Stock: stock, ForecastSales: memory.forecast,
			Rating: rating, ZoneAvgRating: average, HasRivals: hasRivals,
		})
	}

	// 2. Prețul.
	price := Price(PriceInput{
		R: market.reservation, UnitCost: unitCost, Stock: stock, Incoming: incoming,
		Capacity: store.ShelfCapacity, MaxDemand: maxDemand, State: memory.state,
	})
	r.setPrice(ctx, store.StoreId, memory, market.ours, price)
	for _, k := range skus(w.Suppliers) {
		if k != market.ours { // ce nu vindem primește preț fără cerere
			r.setPrice(ctx, store.StoreId, memory, k, emptyShelfPrice(w.Suppliers, k))
		}
	}

	// 3. Ce ne așteptăm să vindem până la tick-ul următor.
	r.observeStore(store, stock, *memory, price, w.Zones)
	demand := adjustedDemand(maxDemand, memory.state)
	memory.tick, memory.stock, memory.incoming = w.Tick, stock, incoming
	memory.forecast = math.Min(DemandAt(float64(price), market.reservation, demand),
		float64(min(stock+incoming, store.ShelfCapacity)))
	r.logTick(store, stock, incoming, price, rating, maxDemand, memory.state)

	// Comandăm pentru prețul de profit, nu pentru cel de moment.
	base := profitPrice(market.reservation, unitCost, memory.state.Discount)
	return StoreSupply{
		ID: store.StoreId, Capacity: store.ShelfCapacity, Stock: stock, Contracts: mine,
		ExpectedSales: math.Min(DemandAt(base, market.reservation, demand), float64(store.ShelfCapacity)),
	}
}

// refreshSuppliers recitește forajele, pentru capacitatea ocupată. Dacă cererea
// nu reușește, rămânem cu ce știam.
func (r *Runner) refreshSuppliers(ctx context.Context) {
	c, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	if fresh, err := r.Client.GetSuppliers(c); err == nil {
		r.World.Suppliers = fresh
	}
}

// ticksLeft spune câte tick-uri mai sunt; foarte mult dacă nu știm lungimea.
func (r *Runner) ticksLeft() int64 {
	if total := int64(r.Config.PlayingTicks); total > r.World.Tick {
		return total - r.World.Tick
	}
	return math.MaxInt32
}

// stockOf este câtă marfă de-a noastră e pe raft.
func stockOf(store client.StoreState, k sku) int {
	stock := 0
	for _, item := range store.Inventory {
		if (sku{item.ProductCategory, item.QualityTier}) == k {
			stock = item.Quantity
		}
	}
	return stock
}

// contractsOf întoarce contractele unui avanpost și câte unități sosesc sigur în
// tick-ul următor (doar cele active; cele din coadă pot întârzia).
func contractsOf(contracts []client.ContractState, storeID, tick int64) (mine []client.ContractState, incoming int) {
	for _, k := range contracts {
		if k.StoreId != storeID {
			continue
		}
		mine = append(mine, k)
		if k.Status == "ACTIVE" && k.EndTick >= tick+1 {
			incoming += k.QuantityPerTick
		}
	}
	return mine, incoming
}

// unitCost este cât ne costă o unitate livrată, după contractele avanpostului.
// Primul tick al unui contract nu livrează, de aceea d / (d − 1). În ultimele
// două tick-uri folosim prețul de listă, fără acest adaos.
func (r *Runner) unitCost(mine []client.ContractState, market goods) float64 {
	quantity, cost := 0, 0.0
	for _, k := range mine {
		if d := float64(k.DurationTicks); d > 1 {
			quantity += k.QuantityPerTick
			cost += float64(k.QuantityPerTick) * float64(k.OfferedPrice) * d / (d - 1)
		}
	}
	unit := market.low * float64(r.maxDuration) / float64(r.maxDuration-1)
	if quantity > 0 {
		unit = cost / float64(quantity)
	}
	if market.ticksLeft <= 2 {
		unit = market.low
	}
	return unit
}

// memory întoarce ce ținem minte despre un avanpost, creând la prima folosire.
func (r *Runner) memory(storeID int64) *storeMemory {
	m := r.stores[storeID]
	if m == nil {
		m = &storeMemory{state: PriceState{DemandFactor: 1}, prices: make(map[string]int64)}
		r.stores[storeID] = m
	}
	return m
}

// setPrice trimite un preț doar dacă diferă de ultimul acceptat de server.
func (r *Runner) setPrice(ctx context.Context, storeID int64, m *storeMemory, k sku, price int64) {
	key := k.category + ":" + k.tier
	if price <= 0 || m.prices[key] == price {
		return
	}
	c, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	err := r.Client.SetPricing(c, storeID, client.PricingRequest{ProductCategory: k.category, QualityTier: k.tier, Price: price})
	if err != nil {
		slog.Warn("preț respins", "avanpost", storeID, "pret", price, "err", err)
		return
	}
	m.prices[key] = price
}

// contracts întoarce contractele din instantaneu plus cele abia trimise.
func (r *Runner) contracts() []client.ContractState {
	all := r.World.Contracts
	var waiting []pendingContract
	for _, p := range r.pending {
		seen := false
		for _, c := range r.World.Contracts {
			if c.StoreId == p.request.StoreId && c.SupplierId == p.request.SupplierId &&
				c.QuantityPerTick == p.request.QuantityPerTick && c.EndTick-int64(c.DurationTicks) >= p.tick {
				seen = true
			}
		}
		if seen || r.World.Tick-p.tick > 1 {
			continue
		}
		waiting = append(waiting, p)
		all = append(all[:len(all):len(all)], client.ContractState{
			SupplierId: p.request.SupplierId, StoreId: p.request.StoreId,
			QuantityPerTick: p.request.QuantityPerTick, OfferedPrice: p.request.OfferedPrice,
			DurationTicks: p.request.DurationTicks, EndTick: p.tick + int64(p.request.DurationTicks), Status: "QUEUED",
		})
	}
	r.pending = waiting
	return all
}

var durationLimit = regexp.MustCompile(`must not exceed the limit of (\d+)`)

// submit trimite un contract. Dacă serverul spune că durata e prea mare, o
// reținem pe cea acceptată pentru comenzile următoare.
func (r *Runner) submit(ctx context.Context, request client.ContractRequest) {
	c, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	err := r.Client.SubmitContract(c, request)
	r.observeSubmit(request, err)
	if err != nil {
		if found := durationLimit.FindStringSubmatch(err.Error()); found != nil {
			if limit, e := strconv.Atoi(found[1]); e == nil && limit < r.maxDuration {
				r.maxDuration = max(limit, 2)
				slog.Info("durata maximă a contractului", "tickuri", limit)
				return
			}
		}
		slog.Warn("contract respins", "cerere", request, "err", err)
		return
	}
	slog.Debug("contract", "cerere", request)
	r.pending = append(r.pending, pendingContract{request, r.World.Tick})
}

// cancelStuck anulează contractele rămase în coadă: la expirare banii se pierd,
// la anulare primim înapoi cea mai mare parte.
func (r *Runner) cancelStuck(ctx context.Context) {
	for _, k := range r.World.Contracts {
		if k.Status != "QUEUED" || r.World.Tick-(k.EndTick-int64(k.DurationTicks)) < stuckQueueTicks {
			continue
		}
		c, cancel := context.WithTimeout(ctx, requestTimeout)
		err := r.Client.CancelContract(c, k.ContractId)
		r.observeCancel(k.ContractId, err)
		if err != nil {
			slog.Warn("anulare respinsă", "contract", k.ContractId, "err", err)
		}
		cancel()
	}
}

// neighbours întoarce reputația noastră, media avanposturilor deținute din
// zonele noastre și dacă are alt jucător vreunul acolo.
func neighbours(storeID int64, me string, zones []client.ZoneStat) (rating, average float64, rivals bool) {
	var sum, n float64
	for _, z := range zones {
		inZone := false
		for _, s := range z.Stores {
			if s.StoreId == storeID {
				inZone, rating = true, s.Rating
			}
		}
		if !inZone {
			continue
		}
		for _, s := range z.Stores {
			if s.OwnerTeam == "" {
				continue
			}
			sum, n = sum+s.Rating, n+1
			rivals = rivals || s.OwnerTeam != me
		}
	}
	if n > 0 {
		average = sum / n
	}
	return rating, average, rivals
}
