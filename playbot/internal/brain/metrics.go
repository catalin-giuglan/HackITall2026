// Măsurători pentru benchmark. Nimic de aici nu influențează deciziile; fără
// Config.Metrics toate funcțiile ies imediat. Valorile „_est” sunt estimate din
// stoc, restul sunt observate.
package brain

import (
	"context"
	"math"
	"regexp"
	"strconv"
	"time"

	"github.com/hackathon/playbot/internal/client"
)

// RoundRecord este o rundă de licitație, în ordinea în care a venit.
type RoundRecord struct {
	Round               int64    `json:"round"`
	Store               string   `json:"store"`
	Quality             float64  `json:"quality"`
	Limit               int64    `json:"limit"`
	Margin              int      `json:"margin"`
	MustBid             bool     `json:"mustBid"`
	MyStores            int      `json:"myStores"` // câte aveam la deschidere
	Bids                int      `json:"bids"`
	Winner              string   `json:"winner"`
	Price               int64    `json:"price"`
	Outcome             string   `json:"outcome"`
	Won                 bool     `json:"won"`
	SecondMarginalValue *float64 `json:"secondMarginalValue,omitempty"`
	SecondProfitCap     *int64   `json:"secondProfitCap,omitempty"`
}

// StoreRecord rezumă tranzacționarea unui avanpost de-al nostru.
type StoreRecord struct {
	Store       string  `json:"store"`
	Ticks       int     `json:"ticks"`
	Stockouts   int     `json:"stockouts"` // tick-uri încheiate cu raftul gol
	Utilization float64 `json:"utilization"`
	Delivered   float64 `json:"delivered_est"`
	Overflow    float64 `json:"overflow_est"` // marfă plătită care n-a încăput
	Units       float64 `json:"units_est"`
	Revenue     float64 `json:"revenue_est"`
	FirstRating float64 `json:"ratingFirst"`
	LastRating  float64 `json:"ratingLast"`
	MeanRating  float64 `json:"ratingMean"`
	Share       float64 `json:"ratingShareMean"` // din reputația avanposturilor deținute din zonele lui

	utilizationSum, ratingSum, shareSum float64
	price                               int64
	capacity                            int
}

type contractRecord struct {
	cost, premium int64
	submitted     int64
	activated     bool
	done          bool
}

type tracker struct {
	lastTick   int64
	tickAt     time.Time // când a sosit evenimentul tick-ului curent
	rounds     map[int64]*RoundRecord
	current    int64
	stores     map[int64]*StoreRecord
	contracts  map[int64]*contractRecord
	cancelled  map[int64]bool // anulate de noi
	playedOnce bool
}

func newTracker() tracker {
	return tracker{lastTick: -1, rounds: make(map[int64]*RoundRecord), stores: make(map[int64]*StoreRecord),
		contracts: make(map[int64]*contractRecord), cancelled: make(map[int64]bool)}
}

func (r *Runner) measuring() bool { return r.Config.Metrics != nil }

func eventKind(ev client.Event) string {
	switch {
	case ev.Tick != nil:
		return "tick"
	case ev.Auction != nil:
		return "auction"
	case ev.Market != nil:
		return "market"
	case ev.Contracts != nil:
		return "contracts"
	case ev.ZoneStats != nil:
		return "zone-stats"
	}
	return "other"
}

// measuredHandle este handle plus timpii de așteptare și procesare ai fluxului.
func (r *Runner) measuredHandle(ctx context.Context, ev client.Event, backlog int) bool {
	if !r.measuring() {
		return r.handle(ctx, ev)
	}
	m := r.Config.Metrics
	kind := eventKind(ev)
	m.Add("sse.events."+kind, 1)
	m.Max("sse.queue_max", float64(backlog))
	if !ev.Received.IsZero() {
		m.Duration("sse.wait", time.Since(ev.Received))
	}
	if ev.Tick != nil {
		r.observeTick(*ev.Tick, ev.Received)
	}
	start := time.Now()
	done := r.handle(ctx, ev)
	m.Duration("sse.handle."+kind, time.Since(start))
	if ev.Contracts != nil {
		r.observeContracts(*ev.Contracts)
	}
	return done
}

func (r *Runner) observeTick(t client.TickEvent, received time.Time) {
	if t.Phase != "PLAYING" {
		return
	}
	m := r.Config.Metrics
	switch last := r.track.lastTick; {
	case !r.track.playedOnce:
		r.track.playedOnce = true
	case t.Tick == last:
		m.Add("ticks.duplicate", 1)
		return
	case t.Tick < last:
		m.Add("ticks.outdated", 1)
		return
	case t.Tick > last+1:
		m.Add("ticks.skipped", t.Tick-last-1)
	}
	m.Add("ticks.seen", 1)
	r.track.lastTick, r.track.tickAt = t.Tick, received
}

func (r *Runner) observeRoundOpen(a client.AuctionEvent, in AuctionInput) {
	if !r.measuring() {
		return
	}
	r.track.current = a.RoundId
	record := &RoundRecord{Round: a.RoundId, Store: a.StoreName,
		Quality: math.Round(in.Estimate.Quality*100) / 100, Limit: BidLimit(in), Margin: in.Margin,
		MustBid: in.MustBid, MyStores: in.MyStores}
	if cap, active := secondProfitCap(in); active {
		record.SecondMarginalValue = &in.SecondMarginalValue
		record.SecondProfitCap = &cap
	}
	r.track.rounds[a.RoundId] = record
}

func (r *Runner) observeRoundClosed(a client.AuctionEvent) {
	if !r.measuring() {
		return
	}
	round := r.track.rounds[a.RoundId]
	if round == nil {
		round = &RoundRecord{Round: a.RoundId, Store: a.StoreName}
	} else if round.Outcome != "" {
		return
	}
	round.Winner, round.Price, round.Outcome = a.CurrentLeader, a.CurrentHighBid, a.WinOutcome
	round.Won = a.WinOutcome == "HIGH_BIDDER" && a.CurrentLeader == r.World.MyName
	m := r.Config.Metrics
	m.Record("rounds", *round)
	m.Add("auction.rounds", 1)
	switch {
	case round.Won:
		m.Add("auction.won", 1)
		m.Add("auction.spent", round.Price)
	case a.WinOutcome == "HIGH_BIDDER" && round.Price <= round.Limit && round.MyStores < r.World.Map.Settings.MaxStoresPerTeam:
		m.Add("auction.missed", 1) // s-a dat sub limita noastră
	}
	delete(r.track.rounds, a.RoundId)
}

var errorCode = regexp.MustCompile(`"code":"([A-Z_]+)"`)

func (r *Runner) observeBid(err error) {
	if !r.measuring() {
		return
	}
	m := r.Config.Metrics
	m.Add("auction.bids", 1)
	if round := r.track.rounds[r.track.current]; round != nil {
		round.Bids++
	}
	if err == nil {
		m.Add("auction.bids_accepted", 1)
		return
	}
	code := "OTHER"
	if found := errorCode.FindStringSubmatch(err.Error()); found != nil {
		code = found[1]
	}
	m.Add("auction.bids_rejected", 1)
	m.Add("auction.bids_rejected."+code, 1)
}

func (r *Runner) observeSubmit(request client.ContractRequest, err error) {
	if !r.measuring() {
		return
	}
	m := r.Config.Metrics
	if err != nil {
		m.Add("contracts.rejected", 1)
		return
	}
	cost, premium := r.contractCost(request.SupplierId, request.QuantityPerTick, request.OfferedPrice, request.DurationTicks)
	m.Add("contracts.submitted", 1)
	m.Add("contracts.duration_ticks."+strconv.Itoa(request.DurationTicks), 1)
	m.Add("contracts.cost_submitted", cost)
	m.Add("contracts.units_ordered", int64(request.QuantityPerTick*request.DurationTicks))
	m.Add("contracts.premium", premium)
}

// contractCost întoarce costul plătit la trimitere și cât din el e peste listă.
func (r *Runner) contractCost(supplier int64, quantity int, price int64, duration int) (cost, premium int64) {
	units := int64(quantity * duration)
	for _, s := range r.World.Suppliers {
		if s.Id == supplier {
			premium = max(0, price-s.PricePerUnit) * units
		}
	}
	return price * units, premium
}

func (r *Runner) observeCancel(id int64, err error) {
	if !r.measuring() {
		return
	}
	if err != nil {
		r.Config.Metrics.Add("contracts.cancel_rejected", 1)
		return
	}
	r.track.cancelled[id] = true
}

// observeContracts urmărește viața fiecărui contract din instantaneele serverului.
func (r *Runner) observeContracts(ev client.ContractsEvent) {
	m := r.Config.Metrics
	tick := r.World.Tick
	queued, committed := 0.0, 0.0
	for _, c := range ev.Contracts {
		k := r.track.contracts[c.ContractId]
		if k == nil {
			k = &contractRecord{submitted: c.EndTick - int64(c.DurationTicks)}
			k.cost, k.premium = r.contractCost(c.SupplierId, c.QuantityPerTick, c.OfferedPrice, c.DurationTicks)
			r.track.contracts[c.ContractId] = k
			m.Add("contracts.seen", 1)
		}
		switch c.Status {
		case "QUEUED":
			queued += float64(k.cost)
			committed += float64(k.cost)
		case "ACTIVE":
			committed += float64(c.OfferedPrice*int64(c.QuantityPerTick)) * float64(max(0, c.EndTick-tick))
			if !k.activated {
				k.activated = true
				start := tick
				if c.StartTick != nil {
					start = *c.StartTick
				}
				m.Add("contracts.activated", 1)
				m.Sample("contracts.queue_wait_ticks", float64(max(0, start-k.submitted)))
			}
		}
	}
	if r.World.Phase == "PLAYING" {
		m.Sample("capital.queued", queued)
		m.Sample("capital.committed", committed)
		m.Sample("capital.cash", float64(r.World.Cash))
	}
	for _, id := range ev.Cancelled {
		r.finishContract(id, "cancelled")
	}
	for _, id := range ev.Expired {
		r.finishContract(id, "expired")
	}
}

func (r *Runner) finishContract(id int64, how string) {
	k := r.track.contracts[id]
	if k == nil || k.done {
		return
	}
	k.done = true
	m := r.Config.Metrics
	switch {
	case how == "cancelled":
		m.Add("contracts.cancelled", 1)
		m.Add("contracts.cost_cancelled", k.cost)
	case !k.activated: // a expirat în coadă: banii se pierd
		m.Add("contracts.expired_queued", 1)
		m.Add("contracts.cost_expired_queued", k.cost)
	default:
		m.Add("contracts.completed", 1)
	}
}

// observeStore notează un tick al unui avanpost. Livrarea și vânzările din
// tick-ul trecut se deduc din cum s-a schimbat stocul.
func (r *Runner) observeStore(store client.StoreState, stock int, previous storeMemory, price int64, zones []client.ZoneStat) {
	if !r.measuring() {
		return
	}
	s := r.track.stores[store.StoreId]
	rating, _, _ := neighbours(store.StoreId, r.World.MyName, zones)
	if s == nil {
		s = &StoreRecord{Store: store.StoreName, FirstRating: rating}
		r.track.stores[store.StoreId] = s
	}
	if previous.tick > 0 && r.World.Tick == previous.tick+1 {
		delivered := min(previous.incoming, max(0, store.ShelfCapacity-previous.stock))
		sold := max(0, previous.stock+delivered-stock)
		s.Delivered += float64(delivered)
		s.Overflow += float64(max(0, previous.incoming-delivered))
		s.Units += float64(sold)
		s.Revenue += float64(sold) * float64(s.price)
	}
	s.price = price
	s.Ticks++
	if stock == 0 {
		s.Stockouts++
	}
	if store.ShelfCapacity > 0 {
		s.utilizationSum += float64(stock) / float64(store.ShelfCapacity)
	}
	s.LastRating = rating
	s.ratingSum += rating
	s.shareSum += ratingShare(store.StoreId, zones)
}

// ratingShare este reputația avanpostului din totalul celor deținute din zonele lui.
func ratingShare(storeID int64, zones []client.ZoneStat) float64 {
	own, sum := 0.0, 0.0
	seen := make(map[int64]bool)
	for _, z := range zones {
		inZone := false
		for _, s := range z.Stores {
			inZone = inZone || s.StoreId == storeID
		}
		if !inZone {
			continue
		}
		for _, s := range z.Stores {
			if s.OwnerTeam == "" || seen[s.StoreId] {
				continue
			}
			seen[s.StoreId] = true
			sum += s.Rating
			if s.StoreId == storeID {
				own = s.Rating
			}
		}
	}
	if sum <= 0 {
		return 0
	}
	return own / sum
}

// finishMetrics scrie ce se știe abia la sfârșit.
func (r *Runner) finishMetrics() {
	if !r.measuring() {
		return
	}
	m := r.Config.Metrics
	for _, s := range r.track.stores {
		if n := float64(s.Ticks); n > 0 {
			s.Utilization, s.MeanRating, s.Share = s.utilizationSum/n, s.ratingSum/n, s.shareSum/n
		}
		m.Record("stores", *s)
	}
	live := 0
	for _, k := range r.track.contracts {
		if !k.done && !k.activated {
			live++
		}
	}
	m.Set("contracts.still_queued", float64(live))
	m.Add("sse.dropped", r.Client.Dropped())
	m.Set("game.final_cash_seen", float64(r.World.Cash))
}
