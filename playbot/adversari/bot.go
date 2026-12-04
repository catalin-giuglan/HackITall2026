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
}

// shop este ce ține minte un adversar despre un avanpost al lui.
type shop struct {
	price int64
	units float64
	age   int // tick-uri de când îl aprovizionează
}

func newBot(profile Profile, c *client.Client, log *slog.Logger) *bot {
	return &bot{
		profile: profile, c: c, log: log, decidedTick: -1,
		maxDuration: profile.Supply.Duration, shops: make(map[int64]*shop),
	}
}

func (b *bot) run(ctx context.Context) error {
	reqCtx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	me, err := b.c.GetMe(reqCtx)
	if err != nil {
		return err
	}
	b.team, b.cash = me.TeamName, me.Balance
	b.log.Info("adversar pornit", "echipa", b.team, "descriere", b.profile.Description)

	events := b.c.StreamEvents(ctx)
	timer := time.NewTicker(100 * time.Millisecond)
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
		b.onAuction(ctx, *ev.Auction)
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

func (b *bot) onAuction(ctx context.Context, a client.AuctionEvent) {
	if a.Status == "CLOSED" {
		b.round = nil
		b.refresh(ctx)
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
		offset := time.Since(time.UnixMilli(a.EndsAtEpochMs).Add(-duration))
		if !b.haveOffset || offset < b.clockOffset {
			b.clockOffset, b.haveOffset = offset, true
		}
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
	b.settings, b.owned = state.AuctionSettings, 0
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
	amount := nextBid(b.roundAuction, situation{
		roundNo: b.roundNo, owned: b.owned, maxStores: b.settings.MaxStoresPerTeam,
		cash: b.cash, high: r.CurrentHighBid, leading: r.CurrentLeader == b.team,
		timeLeft: time.Until(time.UnixMilli(r.EndsAtEpochMs).Add(b.clockOffset)),
		minBid:   max(b.settings.MinBid, 1),
	})
	if amount == 0 {
		return
	}
	b.lastBid = time.Now()
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	// O ofertă respinsă (depășită între timp) e normală între adversari.
	if err := b.c.PlaceBid(ctx, r.RoundId, amount); err != nil {
		b.log.Debug("ofertă respinsă", "avanpost", r.StoreName, "err", err)
		return
	}
	b.log.Info("ofertă", "avanpost", r.StoreName, "suma", amount)
	r.CurrentHighBid, r.CurrentLeader = amount, b.team
}

var durationLimit = regexp.MustCompile(`must not exceed the limit of (\d+)`)

// trade pune prețurile și comandă marfa, o dată pe tick.
func (b *bot) trade(ctx context.Context) {
	if len(b.stores) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	all, err := b.c.GetSuppliers(ctx)
	if err != nil || len(all) == 0 {
		return
	}
	slices.SortStableFunc(all, func(x, y client.Supplier) int { return cmp.Compare(x.PricePerUnit, y.PricePerUnit) })

	// Vinde o singură marfă: a celui mai ieftin foraj.
	category, tier := all[0].ProductCategory, all[0].QualityTier
	var suppliers []client.Supplier
	var sum int64
	for _, s := range all {
		if s.ProductCategory == category && s.QualityTier == tier {
			suppliers = append(suppliers, s)
			sum += s.PricePerUnit
		}
	}
	m := market{
		cheapest: suppliers[0].PricePerUnit,
		dearest:  suppliers[len(suppliers)-1].PricePerUnit,
		ceiling:  int64(math.Ceil(3 * float64(sum) / float64(len(suppliers)))),
	}
	free := make(map[int64]int)
	for _, s := range suppliers {
		free[s.Id] = max(0, s.CapacityPerTick-s.UsedCapacity)
	}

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
		sh.units = nextUnits(b.profile.Supply, sh.units, stock, store.ShelfCapacity, settled)
		units := int(math.Round(sh.units))

		if price := nextPrice(b.profile.Price, sh.price, stock, units, settled, m); price != sh.price {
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

// order completează contractele unui avanpost și întoarce cât a cheltuit.
func (b *bot) order(ctx context.Context, storeID int64, units int, budget int64, suppliers []client.Supplier, free map[int64]int) int64 {
	covered := 0
	for _, c := range b.contracts {
		if c.StoreId == storeID && (c.Status == "ACTIVE" || c.Status == "QUEUED") && c.EndTick >= b.tick+2 {
			covered += c.QuantityPerTick
		}
	}
	need := units - covered
	if need < max(1, units/10) {
		return 0
	}
	var spent int64
	for _, s := range suppliers {
		d := int64(b.maxDuration)
		quantity := int(min(int64(min(need, free[s.Id])), (budget-spent)/(s.PricePerUnit*d)))
		if quantity <= 0 {
			continue
		}
		err := b.c.SubmitContract(ctx, client.ContractRequest{
			SupplierId: s.Id, StoreId: storeID, QuantityPerTick: quantity,
			OfferedPrice: s.PricePerUnit, DurationTicks: int(d),
		})
		if err != nil {
			if found := durationLimit.FindStringSubmatch(err.Error()); found != nil {
				if limit, e := strconv.Atoi(found[1]); e == nil {
					b.maxDuration = max(2, limit)
					return spent
				}
			}
			b.log.Debug("contract respins", "err", err)
			continue
		}
		spent += s.PricePerUnit * int64(quantity) * d
		free[s.Id] -= quantity
		need -= quantity
		if need <= 0 {
			break
		}
	}
	return spent
}
