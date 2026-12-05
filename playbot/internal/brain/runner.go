package brain

import (
	"context"
	"encoding/csv"
	"io"
	"log/slog"
	"math"
	"regexp"
	"strconv"
	"time"

	"github.com/hackathon/playbot/internal/client"
	"github.com/hackathon/playbot/internal/telemetry"
)

// Runner leagă lumea de funcțiile de decizie și trimite cererile. Parte comună.

const (
	requestTimeout    = 3 * time.Second
	startupRetryDelay = time.Second
	decisionPeriod    = 200 * time.Millisecond // cât de des revedem licitația
	defaultCooldown   = 500 * time.Millisecond // dacă serverul nu o spune
	cooldownMargin    = 100 * time.Millisecond // peste pauza serverului dintre oferte
)

// Se poate schimba la pornire cu --param (params.go).
var stuckQueueTicks int64 = 3 // după atât anulăm un contract rămas în coadă

// Config sunt valorile pe care nu le putem citi de la server.
type Config struct {
	PlayingTicks     int       // 0 = necunoscută
	ContractDuration int       // durata cerută; scade singură dacă serverul o refuză
	Log              io.Writer // CSV pe tick și avanpost; poate fi nil

	Variation  float64 // variația aleatoare din licitație (luck.go); 0 = fără
	Seed       uint64  // sămânța ei
	IgnorePool bool    // nu compara avanpostul cu cele rămase (pool.go)

	Metrics *telemetry.Recorder // măsurători pentru benchmark; nil = fără
}

// Runner joacă un meci.
type Runner struct {
	Client *client.Client
	Config Config
	World  World

	loaded      bool // harta e citită pentru jocul curent
	played      bool // am văzut licitația sau tranzacționarea
	decidedTick int64
	maxDuration int

	// Licitație.
	seenRound   int64
	clockOffset time.Duration // ceasul nostru minus al serverului, plus întârzierea
	haveOffset  bool
	lastBid     time.Time
	bidAttempts map[int64]struct{} // runde pentru care am încercat deja să trimitem o ofertă
	rounds      int                // câte runde am văzut deschise
	luck        Luck               // abaterea rundei curente
	// blind: am pierdut runde (pornire sau reconectare în plină licitație), deci
	// nu știm câte au rămas nevândute și marja de siguranță e prea optimistă.
	blind bool

	// Tranzacționare.
	marketTick         int64 // tick-ul pentru care am primit stocul
	stores             map[int64]*storeMemory
	pending            []pendingContract // trimise, încă nevăzute în instantaneu
	confirmedCancelled map[int64]struct{}
	procurement        ProcurementState
	queue              QueuePremiums // unde trebuie să oferim peste prețul de listă
	csv                *csv.Writer

	track tracker // doar pentru măsurători (metrics.go)
}

// storeMemory este ce ținem minte despre un avanpost între tick-uri.
type storeMemory struct {
	state    PriceState
	prices   map[string]int64 // sku -> ultimul preț trimis
	tick     int64            // tick-ul la care am notat valorile de mai jos
	stock    int
	incoming int
	forecast float64
}

type pendingContract struct {
	request client.ContractRequest
	tick    int64
}

// Run consumă evenimentele până la finalul meciului sau până la anularea ctx.
func (r *Runner) Run(ctx context.Context) error {
	me, err := r.connect(ctx)
	if err != nil {
		return err
	}
	r.loaded = false // o recitim la primul eveniment al jocului
	r.blind = r.World.Map.Phase == "AUCTION"
	r.decidedTick, r.marketTick = -1, -1
	r.maxDuration = max(r.Config.ContractDuration, 2)
	r.stores = make(map[int64]*storeMemory)
	r.track = newTracker()
	defer r.finishMetrics()
	if r.Config.Log != nil {
		r.csv = csv.NewWriter(r.Config.Log)
		r.csv.Write([]string{"tick", "cash", "avanpost", "stoc", "vine", "pret", "reputatie", "M", "reducere", "factor"})
	}
	slog.Info("bot pornit", "echipa", me.TeamName)

	events := r.Client.StreamEvents(ctx)
	timer := time.NewTicker(decisionPeriod)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
			r.onAuction(ctx)
		case ev, ok := <-events:
			if !ok {
				return ctx.Err()
			}
			if r.measuredHandle(ctx, ev, len(events)) {
				return nil
			}
		}
	}
}

var startupKeyRefused = regexp.MustCompile(`^GET /[^ ]+: HTTP (401|403) `)

func (r *Runner) connect(ctx context.Context) (*client.TeamInfo, error) {
	for attempt := 1; ; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		requestCtx, cancel := context.WithTimeout(ctx, requestTimeout)
		me, err := r.Client.GetMe(requestCtx)
		cancel()
		if err == nil {
			r.World.MyName, r.World.Cash = me.TeamName, me.Balance
			err = r.loadMap(ctx)
		}
		if err == nil {
			return me, nil
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if startupKeyRefused.MatchString(err.Error()) {
			return nil, err
		}
		slog.Warn("pornire eșuată, reîncercăm", "incercare", attempt, "err", err)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(startupRetryDelay):
		}
	}
}

// handle procesează un eveniment; întoarce true când meciul s-a terminat.
func (r *Runner) handle(ctx context.Context, ev client.Event) bool {
	if !r.loaded && (ev.Auction != nil || (ev.Tick != nil && ev.Tick.Phase == "PLAYING")) {
		if err := r.loadMap(ctx); err != nil {
			slog.Warn("harta: recitire eșuată", "err", err)
		}
	}
	r.World.Apply(ev)

	switch {
	case ev.Auction != nil:
		r.played = true
		r.onAuctionEvent(ctx, *ev.Auction)
	case ev.Tick != nil:
		if ev.Tick.Phase == "PLAYING" {
			r.played = true
		}
		if ev.Tick.Phase == "FINISHED" && r.played {
			slog.Info("meci încheiat", "cash", r.World.Cash)
			return true
		}
	case ev.Market != nil:
		r.marketTick = r.World.Tick
	case ev.Contracts != nil:
		// "contracts" e ultimul eveniment din tick. Serverul trimite însă unul și
		// după o anulare, oricând; de aceea așteptăm întâi stocul tick-ului.
		if r.World.Phase == "PLAYING" && r.World.Tick != r.decidedTick && r.marketTick == r.World.Tick {
			r.decidedTick = r.World.Tick
			r.timedPlayingTick(ctx)
		}
	}
	return false
}

func (r *Runner) loadMap(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	m, err := LoadMap(ctx, r.Client)
	if err != nil {
		return err
	}
	r.World.Map, r.World.Suppliers, r.loaded = m, m.Suppliers, true
	return nil
}

// --- licitație ---

func (r *Runner) onAuctionEvent(ctx context.Context, a client.AuctionEvent) {
	if a.Status == "CLOSED" {
		slog.Info("runda închisă", "avanpost", a.StoreName, "castigator", a.CurrentLeader,
			"suma", a.CurrentHighBid, "rezultat", a.WinOutcome)
		r.observeRoundClosed(a)
		r.syncOwners(ctx)
		r.refreshMoney(ctx)
		return
	}
	if a.RoundId == r.seenRound {
		return
	}
	// Rundele se deschid în ordinea numerelor: un salt înseamnă runde pierdute.
	if r.seenRound != 0 && a.RoundId > r.seenRound+1 {
		r.blind = true
	}
	r.seenRound = a.RoundId
	r.rounds++
	r.luck = DrawLuck(r.Config.Seed, r.rounds, r.Config.Variation)
	r.calibrate(a)
	// Un eveniment de închidere pierdut ne-ar lăsa cu proprietari vechi.
	r.syncOwners(ctx)
	r.refreshMoney(ctx)

	in := r.auctionInput(a)
	r.observeRoundOpen(a, in)
	slog.Info("runda deschisă", "avanpost", a.StoreName, "calitate", math.Round(in.Estimate.Quality*100)/100,
		"limita", BidLimit(in), "marja", in.Margin, "obligatoriu", in.MustBid, "asteptam", in.MustBid && waiting(in), "avem", in.MyStores,
		"mai_bune", in.Pool.Better, "ramase", in.Pool.Remaining, "runde_pierdute", r.blind)
}

// calibrate estimează diferența dintre ceasul nostru și al serverului. Termenul
// e dat în ceasul serverului: runda s-a deschis la termen − durată. Orice
// observație dă o margine de sus, deci păstrăm minimul. Doar prima rundă văzută
// cu oferte e sărită: probabil am intrat la mijlocul ei.
func (r *Runner) calibrate(a client.AuctionEvent) {
	duration := time.Duration(r.World.Map.Settings.RoundDurationSeconds) * time.Second
	if duration <= 0 || (r.rounds <= 1 && a.CurrentHighBid != 0) {
		return
	}
	offset := time.Since(time.UnixMilli(a.EndsAtEpochMs).Add(-duration))
	if !r.haveOffset || offset < r.clockOffset {
		r.clockOffset, r.haveOffset = offset, true
	}
}

// bidPause este cât așteptăm între două încercări de ofertă.
func bidPause(settings AuctionSettings) time.Duration {
	cooldown := time.Duration(settings.BidCooldownMs) * time.Millisecond
	if cooldown <= 0 {
		cooldown = defaultCooldown
	}
	return cooldown + cooldownMargin
}

func (r *Runner) auctionInput(a client.AuctionEvent) AuctionInput {
	m := r.World.Map
	mine := r.World.myStores()
	params := ValuationParams{ContractDuration: r.maxDuration, PlayingTicks: r.Config.PlayingTicks}
	estimate := EstimateOutpost(m, a.StoreName, params)
	var pool Pool
	if !r.Config.IgnorePool {
		pool = RemainingPool(m, estimate, params)
	}
	in := AuctionInput{
		Round:       a,
		Estimate:    estimate,
		Pool:        pool,
		Luck:        r.luck,
		TimeLeft:    time.Until(time.UnixMilli(a.EndsAtEpochMs).Add(r.clockOffset)),
		MyName:      r.World.MyName,
		Cash:        r.World.Cash,
		MyStores:    mine,
		RoundsLeft:  r.World.roundsLeft(a.StoreName),
		TotalStores: len(m.Outposts),
		Margin:      SafetyMargin(m, a.StoreName, mine),
		MustBid:     MustBid(m, a.StoreName, mine) || (r.blind && mine == 0),
		Blind:       r.blind,
		Rivals:      r.World.rivals(),
		Settings:    m.Settings,
	}
	if secondProfitShare > 0 && mine == 1 && params.PlayingTicks > 0 && r.World.MyName != "" {
		for _, o := range m.Outposts {
			// While auctioning, only syncOwners initializes memory for a REST-confirmed store.
			if o.Owner == r.World.MyName && r.stores[o.ID] != nil {
				in.SecondMarginalValue, in.SecondMarginalValueKnown = estimateSecondMarginalValue(m, o, m.Outposts[a.StoreName], params)
				break
			}
		}
	}
	return in
}

// onAuction rulează cât timp o rundă este deschisă.
func (r *Runner) onAuction(ctx context.Context) {
	round := r.World.Round
	if round == nil || r.World.Phase != "AUCTION" || time.Since(r.lastBid) < bidPause(r.World.Map.Settings) {
		return
	}
	if _, attempted := r.bidAttempts[round.RoundId]; attempted {
		return
	}
	started := time.Now()
	in := r.auctionInput(*round)
	amount, ok := DecideBid(in)
	r.Config.Metrics.Duration("decision.auction", time.Since(started))
	if !ok {
		return
	}
	// Marcăm înainte de POST: serverul poate înregistra oferta chiar dacă
	// răspunsul se pierde. Evenimentele SSE nu resetează această evidență.
	if r.bidAttempts == nil {
		r.bidAttempts = make(map[int64]struct{})
	}
	r.bidAttempts[round.RoundId] = struct{}{}
	r.lastBid = time.Now()
	deadline := time.UnixMilli(round.EndsAtEpochMs).Add(r.clockOffset)
	c, cancel := context.WithTimeout(ctx, min(requestTimeout, deadline.Sub(r.lastBid)))
	defer cancel()
	err := r.Client.PlaceBid(c, round.RoundId, amount)
	// Cât durează dus-întors și cât mai era la trimitere: pe rețeaua de la
	// concurs arată cât de târziu putem licita.
	took, left := time.Since(r.lastBid).Milliseconds(), in.TimeLeft.Milliseconds()
	r.observeBid(err)
	r.Config.Metrics.Sample("auction.time_left_ms", float64(left))
	if err != nil {
		slog.Warn("ofertă respinsă", "avanpost", round.StoreName, "suma", amount,
			"dus_intors_ms", took, "ramas_ms", left, "err", err)
		return
	}
	slog.Info("ofertă", "avanpost", round.StoreName, "suma", amount, "dus_intors_ms", took, "ramas_ms", left)
	// Până vine evenimentul, ținem minte că noi conducem.
	round.CurrentHighBid, round.CurrentLeader = amount, r.World.MyName
}

// syncOwners ia câștigătorii de la server (nu din cine conducea) și pune imediat
// un preț pe avanposturile noastre: fără preț marfa se dă gratis.
func (r *Runner) syncOwners(ctx context.Context) {
	c, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	state, err := r.Client.GetGameState(c)
	if err != nil {
		slog.Warn("nu am putut citi proprietarii", "err", err)
		return
	}
	for _, s := range state.Stores {
		o := r.World.Map.Outposts[s.Name]
		if o == nil || s.Owner == "" {
			continue
		}
		o.Owner, o.Auctioned = s.Owner, true
		if s.Owner == r.World.MyName && r.stores[s.Id] == nil {
			memory := r.memory(s.Id)
			for _, sku := range skus(r.World.Suppliers) {
				r.setPrice(ctx, s.Id, memory, sku, emptyShelfPrice(r.World.Suppliers, sku))
			}
		}
	}
}

func (r *Runner) refreshMoney(ctx context.Context) {
	c, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	board, err := r.Client.GetLeaderboard(c)
	if err != nil {
		slog.Warn("nu am putut citi clasamentul", "err", err)
		return
	}
	r.World.setLeaderboard(board)
	if me, err := r.Client.GetMe(c); err == nil {
		r.World.Cash = me.Balance
	}
}

// --- tranzacționare ---

// sku este o marfă: categorie și calitate.
type sku struct{ category, tier string }

func skuOf(s client.Supplier) sku { return sku{s.ProductCategory, s.QualityTier} }

func skus(suppliers []client.Supplier) []sku {
	var all []sku
	seen := make(map[sku]bool)
	for _, s := range suppliers {
		if !seen[skuOf(s)] {
			seen[skuOf(s)] = true
			all = append(all, skuOf(s))
		}
	}
	return all
}

func suppliersOf(suppliers []client.Supplier, k sku) []client.Supplier {
	var same []client.Supplier
	for _, s := range suppliers {
		if skuOf(s) == k {
			same = append(same, s)
		}
	}
	return same
}

func cheapest(suppliers []client.Supplier) client.Supplier {
	best := suppliers[0]
	for _, s := range suppliers {
		if s.PricePerUnit < best.PricePerUnit {
			best = s
		}
	}
	return best
}

// emptyShelfPrice e prețul la care nu cumpără nimeni.
func emptyShelfPrice(suppliers []client.Supplier, k sku) int64 {
	return int64(math.Ceil(ReservationPrice(suppliersOf(suppliers, k))))
}

func (r *Runner) memory(storeID int64) *storeMemory {
	m := r.stores[storeID]
	if m == nil {
		m = &storeMemory{state: PriceState{DemandFactor: 1}, prices: make(map[string]int64)}
		r.stores[storeID] = m
	}
	return m
}

// setPrice returns the last positive price acknowledged for this product.
func (r *Runner) setPrice(ctx context.Context, storeID int64, m *storeMemory, k sku, price int64) int64 {
	key := k.category + ":" + k.tier
	if price <= 0 || m.prices[key] == price || r.procurementTickIsOld() {
		return m.prices[key]
	}
	c, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	err := r.Client.SetPricing(c, storeID, client.PricingRequest{ProductCategory: k.category, QualityTier: k.tier, Price: price})
	if err != nil {
		slog.Warn("preț respins", "avanpost", storeID, "pret", price, "err", err)
		return m.prices[key]
	}
	m.prices[key] = price
	return price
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

// timedPlayingTick este onPlayingTick plus cât a durat: în total, doar calculul
// și de la sosirea tick-ului până la ultima cerere.
func (r *Runner) timedPlayingTick(ctx context.Context) {
	m := r.Config.Metrics
	if r.procurementTickIsOld() {
		m.Add("procurement.stale_ticks", 1)
		return
	}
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

// SSE can be ahead of the decision loop when a REST request blocks it.
func (r *Runner) procurementTickIsOld() bool {
	return procurementMode != 0 && r.World.Phase == "PLAYING" && r.Client.LatestGameplayTick() > r.World.Tick
}

// onPlayingTick rulează o dată pe tick în PLAYING.
func (r *Runner) onPlayingTick(ctx context.Context) {
	w := &r.World
	// Recover queued capital before slower price and supply operations.
	r.cancelStuck(ctx)
	if r.procurementTickIsOld() {
		return
	}
	// După o (re)conectare, zonele vin abia la tick-ul următor; fără ele cererea
	// ar ieși zero și am pune un preț la care nu cumpără nimeni.
	if len(w.Stores) == 0 || len(w.Zones) == 0 {
		r.Config.Metrics.Add("ticks.incomplete_state", 1)
		return
	}
	c, cancel := context.WithTimeout(ctx, requestTimeout)
	fresh, supplierErr := r.Client.GetSuppliers(c)
	if supplierErr == nil {
		w.Suppliers = fresh // pentru capacitatea ocupată
	}
	cancel()
	if len(w.Suppliers) == 0 || r.procurementTickIsOld() {
		return
	}

	// Vindem o singură marfă: a celui mai ieftin foraj.
	ours := skuOf(cheapest(w.Suppliers))
	suppliers := suppliersOf(w.Suppliers, ours)
	reservation := ReservationPrice(suppliers)
	low := float64(cheapest(suppliers).PricePerUnit)

	ticksLeft := int64(math.MaxInt32)
	if total := int64(r.Config.PlayingTicks); total > 0 {
		ticksLeft = max(0, total-w.Tick)
	}

	contracts := r.contracts()
	var supplyPrices map[int64]int64
	var supplierIDs map[int64]bool
	if procurementMode != 0 {
		supplyPrices = make(map[int64]int64, len(w.Stores))
		supplierIDs = make(map[int64]bool, len(suppliers))
		for _, s := range suppliers {
			supplierIDs[s.Id] = true
		}
	}
	supply := SupplyInput{
		Tick: w.Tick, TicksLeft: ticksLeft, MaxDuration: r.maxDuration,
		Cash: w.Cash, Suppliers: suppliers,
	}
	if procurementMode == 0 {
		supply.Premiums = r.queue.Observe(w.Tick, w.Contracts)
	}
	for _, store := range w.Stores {
		memory := r.memory(store.StoreId)
		stock, otherStock := 0, 0
		for _, item := range store.Inventory {
			if (sku{item.ProductCategory, item.QualityTier}) == ours {
				stock = item.Quantity
			} else {
				otherStock += item.Quantity
			}
		}

		var mine []client.ContractState
		incoming, quantity, cost := 0, 0, 0.0
		for _, k := range contracts {
			if k.StoreId != store.StoreId {
				continue
			}
			if procurementMode != 0 {
				_, cancelled := r.confirmedCancelled[k.ContractId]
				if cancelled || !supplierIDs[k.SupplierId] {
					continue
				}
			}
			mine = append(mine, k)
			if k.Status == "ACTIVE" && k.EndTick >= w.Tick+1 {
				incoming += k.QuantityPerTick
			}
			if d := float64(k.DurationTicks); d > 1 {
				quantity += k.QuantityPerTick
				cost += float64(k.QuantityPerTick) * float64(k.OfferedPrice) * d / (d - 1)
			}
		}
		duration := float64(max(r.maxDuration, 2))
		unitCost := low * duration / (duration - 1)
		if quantity > 0 {
			unitCost = cost / float64(quantity)
		}
		if ticksLeft <= 2 {
			unitCost = low
		}

		maxDemand := MaxDemand(store.StoreId, w.Zones)
		rating, average, hasRivals := neighbours(store.StoreId, w.MyName, w.Zones)
		if memory.tick > 0 && w.Tick == memory.tick+1 {
			delivered := min(memory.incoming, max(0, store.ShelfCapacity-memory.stock))
			memory.state = Adapt(memory.state, Observation{
				PrevStock: memory.stock, Delivered: delivered, Stock: stock, ForecastSales: memory.forecast,
				Rating: rating, ZoneAvgRating: average, HasRivals: hasRivals,
			})
		}

		price := Price(PriceInput{
			R: reservation, UnitCost: unitCost, Stock: stock, Incoming: incoming,
			Capacity: store.ShelfCapacity, MaxDemand: maxDemand, State: memory.state,
		})
		price = r.setPrice(ctx, store.StoreId, memory, ours, price)
		for _, k := range skus(w.Suppliers) {
			if k != ours { // ce nu vindem primește preț fără cerere
				r.setPrice(ctx, store.StoreId, memory, k, emptyShelfPrice(w.Suppliers, k))
			}
		}

		if price <= 0 {
			continue
		}
		r.observeStore(store, stock, *memory, price, w.Zones)
		demand := adjustedDemand(maxDemand, memory.state)
		memory.tick, memory.stock, memory.incoming = w.Tick, stock, incoming
		memory.forecast = math.Min(DemandAt(float64(price), reservation, demand),
			float64(min(stock+incoming, store.ShelfCapacity)))

		// Comandăm pentru prețul de profit, nu pentru cel de moment.
		base := profitPrice(reservation, unitCost, memory.state.Discount)
		capacity := store.ShelfCapacity
		if procurementMode != 0 {
			capacity = max(0, capacity-max(otherStock, store.UsedShelfSpace-stock))
			if capacity == 0 {
				continue
			}
			supplyPrices[store.StoreId] = min(price, int64(math.Ceil(base)))
		}
		supply.Stores = append(supply.Stores, StoreSupply{
			ID: store.StoreId, Capacity: capacity, Stock: stock, Contracts: mine,
			ExpectedSales: math.Min(DemandAt(base, reservation, demand), float64(capacity)),
		})
		r.logTick(store, stock, incoming, price, rating, maxDemand, memory.state)
	}

	var requests []client.ContractRequest
	if procurementMode == 0 {
		requests = PlanContracts(supply)
	} else {
		requests = r.procurement.Plan(supply, supplyPrices, supplierErr == nil, procurementMode == 2)
	}
	for _, request := range requests {
		if r.procurementTickIsOld() {
			return
		}
		if procurementMode != 0 && request.DurationTicks > r.maxDuration {
			continue // a previous request revealed a lower server limit
		}
		r.submit(ctx, request)
	}
}

var durationLimit = regexp.MustCompile(`must not exceed the limit of (\d+)`)

func (r *Runner) submit(ctx context.Context, request client.ContractRequest) {
	c, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	err := r.Client.SubmitContract(c, request)
	r.observeSubmit(request, err)
	if err != nil {
		if found := durationLimit.FindStringSubmatch(err.Error()); found != nil {
			if limit, e := strconv.Atoi(found[1]); e == nil && limit < r.maxDuration {
				r.maxDuration = max(limit, 1)
				slog.Info("durata maximă a contractului", "tickuri", limit)
				return
			}
		}
		slog.Warn("contract respins", "cerere", request, "err", err)
		return
	}
	slog.Debug("contract", "cerere", request)
	r.pending = append(r.pending, pendingContract{request, r.World.Tick})
	if procurementMode != 0 {
		r.procurement.RecordSubmitted(r.World.Tick, request)
	}
}

// cancelStuck anulează contractele rămase în coadă: la expirare banii se pierd,
// la anulare primim înapoi cea mai mare parte.
func (r *Runner) cancelStuck(ctx context.Context) {
	for _, k := range r.World.Contracts {
		if r.procurementTickIsOld() {
			return
		}
		remaining := k.EndTick - r.World.Tick
		_, cancelled := r.confirmedCancelled[k.ContractId]
		if cancelled || k.Status != "QUEUED" || remaining <= 0 || (remaining > 1 && int64(k.DurationTicks)-remaining < stuckQueueTicks) {
			continue
		}
		c, cancel := context.WithTimeout(ctx, requestTimeout)
		err := r.Client.CancelContract(c, k.ContractId)
		cancel()
		r.observeCancel(k.ContractId, err)
		if err != nil {
			slog.Warn("anulare respinsă", "contract", k.ContractId, "err", err)
			continue
		}
		// A queued snapshot can replay after the API has confirmed cancellation.
		if r.confirmedCancelled == nil {
			r.confirmedCancelled = make(map[int64]struct{})
		}
		r.confirmedCancelled[k.ContractId] = struct{}{}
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

// logTick scrie o linie CSV pe tick și avanpost, pentru analiză și pitch.
func (r *Runner) logTick(store client.StoreState, stock, incoming int, price int64, rating, maxDemand float64, state PriceState) {
	if r.csv == nil {
		return
	}
	number := func(v float64) string { return strconv.FormatFloat(v, 'f', 2, 64) }
	r.csv.Write([]string{
		strconv.FormatInt(r.World.Tick, 10), strconv.FormatInt(r.World.Cash, 10), store.StoreName,
		strconv.Itoa(stock), strconv.Itoa(incoming), strconv.FormatInt(price, 10), number(rating),
		number(maxDemand), number(state.Discount), number(state.DemandFactor),
	})
	r.csv.Flush()
}
