package main

import (
	"cmp"
	"context"
	"log/slog"
	"math"
	"regexp"
	"slices"
	"strconv"
	"time"

	"github.com/hackathon/playbot/internal/client"
)

const (
	requestTimeout = 3 * time.Second
	bidPause       = 600 * time.Millisecond // peste pauza serverului dintre oferte
	settleTicks    = 3                      // după atâtea tick-uri un raft gol chiar înseamnă ceva
)

// bot este un adversar conectat cu cheia unei echipe.
type bot struct {
	profile Profile
	c       *client.Client
	log     *slog.Logger

	// Variația aleatoare (variatie.go).
	variation    float64
	seed         uint64
	number       int            // al câtelea adversar din proces
	roundAuction AuctionProfile // profilul de licitație pentru runda deschisă

	team   string
	cash   int64
	phase  string
	tick   int64
	played bool

	// Licitație.
	settings    client.AuctionSettings
	round       *client.AuctionEvent
	lastRound   int64
	roundNo     int
	owned       int
	clockOffset time.Duration
	haveOffset  bool
	lastBid     time.Time

	// Tranzacționare.
	stores      []client.StoreState
	contracts   []client.ContractState
	shops       map[int64]*shop
	decidedTick int64
	maxDuration int

	// Meciul, când îl știm (0 = necunoscut). Folosit de profilurile cu strategie.
	matchTicks int
	start      int64 // banii de pornire

	// Doar pentru profilurile cu strategie (strategii.go).
	state      *client.GameStateInfo
	board      []client.LeaderboardEntry
	fired      int64 // runda în care am mai oferit
	timedRound int   // din câte runde am estimat ceasul serverului

	// Doar pentru premium, profet și expert (strategii_pro.go).
	ratios []float64         // preț / notă, din vânzările văzute
	shown  map[string]bool   // avanposturile deja scoase la licitație
	prob   map[int64]float64 // foraj -> șansa de a fi servit
	judged map[int64]bool    // contracte deja luate în calcul
	raised map[int64]int64   // foraj -> tick-ul ultimei schimbări de adaos

	// Doar pentru profilurile puternice.
	scores map[string]float64 // nota fiecărui avanpost
	total  int                // avanposturi pe hartă
	zones  []client.ZoneStat
	extra  map[int64]int64 // foraj -> peste prețul de listă
}

// shop este ce ține minte un adversar despre un avanpost al lui.
type shop struct {
	price int64
	units float64
	age   int // tick-uri de când îl aprovizionează

	// Profilurile cu marfa.strategie.
	factor   float64 // corecția cererii după vânzări
	seen     int64   // tick-ul ultimei observații
	stock    int
	incoming int // pe tick, din contractele active
}

func newBot(profile Profile, c *client.Client, log *slog.Logger) *bot {
	return &bot{
		profile: profile, c: c, log: log, decidedTick: -1,
		maxDuration: profile.Supply.Duration, shops: make(map[int64]*shop), extra: make(map[int64]int64),
	}
}

func (b *bot) run(ctx context.Context) error {
	reqCtx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	me, err := b.c.GetMe(reqCtx)
	if err != nil {
		return err
	}
	b.team, b.cash, b.start = me.TeamName, me.Balance, me.Balance
	b.log.Info("adversar pornit", "echipa", b.team, "descriere", b.profile.Description)

	events := b.c.StreamEvents(ctx)
	period := 100 * time.Millisecond
	if b.profile.Auction.SnipeMs > 0 {
		period = 10 * time.Millisecond
	}
	timer := time.NewTicker(period)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-timer.C:
			b.maybeBid(ctx)
		case ev, ok := <-events:
			if !ok || b.handle(ctx, ev) {
				return nil
			}
		}
	}
}

// handle procesează un eveniment; întoarce true la finalul meciului.
func (b *bot) handle(ctx context.Context, ev client.Event) bool {
	switch {
	case ev.Auction != nil:
		b.phase, b.played = "AUCTION", true
		b.onAuction(ctx, *ev.Auction, ev.Received)
	case ev.Tick != nil:
		b.phase, b.tick = ev.Tick.Phase, ev.Tick.Tick
		for _, e := range ev.Tick.Leaderboard {
			if e.TeamName == b.team {
				b.cash = e.Balance
			}
		}
		b.played = b.played || b.phase == "PLAYING"
		if b.phase == "FINISHED" && b.played {
			b.log.Info("meci încheiat", "cash", b.cash)
			return true
		}
	case ev.ZoneStats != nil:
		b.zones = ev.ZoneStats.Zones
	case ev.Market != nil:
		b.stores = ev.Market.Stores
	case ev.Contracts != nil:
		b.contracts = ev.Contracts.Contracts
		if b.phase == "PLAYING" && b.tick != b.decidedTick {
			b.decidedTick = b.tick
			b.trade(ctx)
		}
	}
	return false
}

func (b *bot) onAuction(ctx context.Context, a client.AuctionEvent, received time.Time) {
	if a.Status == "CLOSED" {
		b.round = nil
		b.observeClose(a) // înainte de refresh: notele sunt deja cunoscute
		if b.shown == nil {
			b.shown = make(map[string]bool)
		}
		b.shown[a.StoreName] = true
		b.refresh(ctx)
		if b.profile.Supply.Strategy != "" {
			b.priceWon(ctx)
		}
		return
	}
	b.round = &a
	if a.RoundId == b.lastRound {
		return
	}
	b.lastRound = a.RoundId
	b.roundNo++
	b.roundAuction = varyRound(b.profile.Auction, b.variation, b.seed, b.number, b.roundNo)
	b.refresh(ctx)
	// Termenul e în ceasul serverului: runda s-a deschis la termen − durată.
	duration := time.Duration(b.settings.RoundDurationSeconds) * time.Second
	if duration > 0 && a.CurrentHighBid == 0 {
		now := time.Now()
		if b.profile.Auction.Strategy != "" {
			now = received // sosirea evenimentului, fără citiri, ca luneta să nu întârzie
		}
		offset := now.Sub(time.UnixMilli(a.EndsAtEpochMs).Add(-duration))
		if !b.haveOffset || offset < b.clockOffset {
			b.clockOffset, b.haveOffset = offset, true
		}
		b.timedRound++
	}
}

// refresh citește de la server soldul, regulile și câte avanposturi avem.
func (b *bot) refresh(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	if me, err := b.c.GetMe(ctx); err == nil {
		b.cash = me.Balance
	}
	state, err := b.c.GetGameState(ctx)
	if err != nil {
		b.log.Warn("nu am putut citi jocul", "err", err)
		return
	}
	b.settings, b.owned, b.state = state.AuctionSettings, 0, state
	if slices.Contains([]string{"plafon", "premium", "profet"}, b.profile.Auction.Strategy) {
		if board, err := b.c.GetLeaderboard(ctx); err == nil {
			b.board = board
		} else {
			b.log.Warn("nu am putut citi clasamentul", "err", err)
		}
	}
	b.scores, b.total = storeScores(state), len(state.Stores)
	for _, s := range state.Stores {
		if s.Owner == b.team {
			b.owned++
		}
	}
}

func (b *bot) maybeBid(ctx context.Context) {
	r := b.round
	if r == nil || b.phase != "AUCTION" || time.Since(b.lastBid) < bidPause {
		return
	}
	s := situation{
		roundNo: b.roundNo, owned: b.owned, maxStores: b.settings.MaxStoresPerTeam,
		cash: b.cash, high: r.CurrentHighBid, leading: r.CurrentLeader == b.team,
		timeLeft: time.Until(time.UnixMilli(r.EndsAtEpochMs).Add(b.clockOffset)),
		minBid:   max(b.settings.MinBid, 1),
		quality:  b.scores[r.StoreName],
		late:     b.total > 0 && b.roundNo*3 > b.total*2,
	}
	strategic := b.roundAuction.Strategy != ""
	if strategic {
		b.describe(&s, r)
	}
	amount := nextBid(b.roundAuction, s)
	if amount == 0 {
		return
	}
	b.lastBid, b.fired = time.Now(), r.RoundId
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	// O ofertă respinsă (depășită între timp) e normală între adversari.
	if err := b.c.PlaceBid(ctx, r.RoundId, amount); err != nil {
		if strategic {
			b.log.Info("ofertă respinsă", "avanpost", r.StoreName, "ramase_ms", s.timeLeft.Milliseconds(), "err", err)
		} else {
			b.log.Debug("ofertă respinsă", "avanpost", r.StoreName, "err", err)
		}
		return
	}
	if strategic {
		b.log.Info("ofertă", "avanpost", r.StoreName, "suma", amount, "ramase_ms", s.timeLeft.Milliseconds())
	} else {
		b.log.Info("ofertă", "avanpost", r.StoreName, "suma", amount)
	}
	r.CurrentHighBid, r.CurrentLeader = amount, b.team
}

// describe adaugă ce mai văd profilurile cu strategie.
func (b *bot) describe(s *situation, r *client.AuctionEvent) {
	s.total, s.start, s.fired = b.total, b.start, b.fired == r.RoundId
	if b.roundAuction.SnipeMs > 0 {
		s.snipe = time.Duration(b.roundAuction.SnipeMs) * time.Millisecond
		if b.timedRound < 2 {
			s.snipe += unsureMargin
		}
	}
	if b.state == nil {
		return
	}
	preference, monopoly := zoneFactors(b.state, b.team, r.StoreName)
	if b.roundAuction.PreferZones {
		s.preference = preference
	}
	s.monopoly = monopoly
	if b.roundAuction.Strategy == "premium" || b.roundAuction.Strategy == "profet" {
		b.describePro(s, r)
	}
	if b.roundAuction.Strategy == "plafon" {
		owned := make(map[string]int)
		for _, store := range b.state.Stores {
			owned[store.Owner]++
		}
		s.rivalCap = rivalCap(b.board, owned, b.team, s.quality, b.start)
	}
}

var durationLimit = regexp.MustCompile(`must not exceed the limit of (\d+)`)

// goods sunt forajele mărfii vândute și cifrele ei.
type goods struct {
	category, tier string
	suppliers      []client.Supplier // de la cel mai ieftin
	m              market
	free           map[int64]int // loc liber pe tick la fiecare foraj
}

// readGoods citește forajele. Vinde o singură marfă: a celui mai ieftin foraj.
func (b *bot) readGoods(ctx context.Context) (goods, bool) {
	all, err := b.c.GetSuppliers(ctx)
	if err != nil || len(all) == 0 {
		return goods{}, false
	}
	slices.SortStableFunc(all, func(x, y client.Supplier) int { return cmp.Compare(x.PricePerUnit, y.PricePerUnit) })

	g := goods{category: all[0].ProductCategory, tier: all[0].QualityTier, free: make(map[int64]int)}
	var sum int64
	for _, s := range all {
		if s.ProductCategory == g.category && s.QualityTier == g.tier {
			g.suppliers = append(g.suppliers, s)
			g.free[s.Id] = max(0, s.CapacityPerTick-s.UsedCapacity)
			sum += s.PricePerUnit
		}
	}
	g.m = market{
		cheapest: g.suppliers[0].PricePerUnit,
		dearest:  g.suppliers[len(g.suppliers)-1].PricePerUnit,
		ceiling:  int64(math.Ceil(3 * float64(sum) / float64(len(g.suppliers)))),
	}
	return g, true
}

// trade pune prețurile și comandă marfa, o dată pe tick.
func (b *bot) trade(ctx context.Context) {
	if b.profile.Supply.Strategy != "" {
		b.operate(ctx)
		return
	}
	if len(b.stores) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	goods, ok := b.readGoods(ctx)
	if !ok {
		return
	}
	category, tier, suppliers, m, free := goods.category, goods.tier, goods.suppliers, goods.m, goods.free

	smart := b.profile.Supply.FromDemand
	if smart {
		if len(b.zones) == 0 {
			return
		}
		b.cancelStuck(ctx, stuckTicks)
	}
	// cost pe unitate livrată: primul tick al contractului nu livrează
	d := float64(max(b.maxDuration, 2))
	cost := float64(m.cheapest) * d / (d - 1)

	budget := b.cash
	for i, store := range b.stores {
		sh := b.shops[store.StoreId]
		if sh == nil {
			sh = &shop{}
			b.shops[store.StoreId] = sh
		}
		stock := 0
		for _, item := range store.Inventory {
			if item.ProductCategory == category && item.QualityTier == tier {
				stock = item.Quantity
			}
		}
		settled := sh.age > settleTicks
		sh.age++
		var units int
		var price int64
		if smart {
			demand, ceiling := storeDemand(store.StoreId, b.zones), float64(m.ceiling)
			units = smartUnits(b.profile.Price, ceiling, cost, demand, stock, store.ShelfCapacity, b.maxDuration)
			price = smartPrice(b.profile.Price, ceiling, cost, demand, float64(stock+b.covered(store.StoreId)))
		} else {
			sh.units = nextUnits(b.profile.Supply, sh.units, stock, store.ShelfCapacity, settled)
			units = int(math.Round(sh.units))
			price = nextPrice(b.profile.Price, sh.price, stock, units, settled, m)
		}

		if price != sh.price {
			err := b.c.SetPricing(ctx, store.StoreId, client.PricingRequest{ProductCategory: category, QualityTier: tier, Price: price})
			if err != nil {
				b.log.Warn("preț respins", "err", err)
			} else {
				sh.price = price
			}
		}

		// Împarte banii între avanposturile care mai sunt de servit.
		share := budget / int64(len(b.stores)-i)
		budget -= b.order(ctx, store.StoreId, units, share, suppliers, free)
	}
}

// covered este cât pe tick vine deja din contractele unui avanpost.
func (b *bot) covered(storeID int64) int {
	n := 0
	for _, c := range b.contracts {
		if c.StoreId == storeID && (c.Status == "ACTIVE" || c.Status == "QUEUED") && c.EndTick >= b.tick+2 {
			n += c.QuantityPerTick
		}
	}
	return n
}

// patience este după câte tick-uri în coadă anulăm contractul. La profilurile cu
// strategie, înainte să expire: un contract expirat în coadă nu se mai rambursează.
func (b *bot) patience(after int, c client.ContractState) int {
	if b.profile.Supply.Strategy == "" {
		return after
	}
	return min(after, max(1, c.DurationTicks-1))
}

// cancelStuck anulează contractele rămase în coadă și oferă data viitoare mai
// mult la forajul acela.
func (b *bot) cancelStuck(ctx context.Context, after int) {
	for _, c := range b.contracts {
		if c.Status != "QUEUED" || b.tick-(c.EndTick-int64(c.DurationTicks)) < int64(b.patience(after, c)) {
			continue
		}
		if err := b.c.CancelContract(ctx, c.ContractId); err != nil {
			b.log.Debug("anulare respinsă", "err", err)
			continue
		}
		b.extra[c.SupplierId] = min(maxExtra, b.extra[c.SupplierId]+1)
	}
}

// order completează contractele unui avanpost și întoarce cât a cheltuit.
func (b *bot) order(ctx context.Context, storeID int64, units int, budget int64, suppliers []client.Supplier, free map[int64]int) int64 {
	need := units - b.covered(storeID)
	if need < max(1, units/10) {
		return 0
	}
	var spent int64
	for _, s := range suppliers {
		d := int64(b.maxDuration)
		offer := s.PricePerUnit + b.extra[s.Id] // 0 la profilurile simple
		quantity := int(min(int64(min(need, free[s.Id])), (budget-spent)/(offer*d)))
		if quantity <= 0 {
			continue
		}
		err := b.c.SubmitContract(ctx, client.ContractRequest{
			SupplierId: s.Id, StoreId: storeID, QuantityPerTick: quantity,
			OfferedPrice: offer, DurationTicks: int(d),
		})
		if err != nil {
			if b.learnDuration(err) {
				return spent
			}
			b.log.Debug("contract respins", "err", err)
			continue
		}
		spent += offer * int64(quantity) * d
		free[s.Id] -= quantity
		need -= quantity
		if need <= 0 {
			break
		}
	}
	return spent
}

// learnDuration reține limita de durată dintr-un refuz al serverului.
func (b *bot) learnDuration(err error) bool {
	found := durationLimit.FindStringSubmatch(err.Error())
	if found == nil {
		return false
	}
	limit, e := strconv.Atoi(found[1])
	if e == nil {
		b.maxDuration = max(2, limit)
	}
	return e == nil
}
