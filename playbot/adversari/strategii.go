package main

import (
	"context"
	"math"
	"slices"
	"time"

	"github.com/hackathon/playbot/internal/client"
)

// Adversarii cu câmpul „strategie” (profiles/puternici/): amenințări făcute
// după regulile serverului, scrise separat de internal/brain intenționat.
// Totul e opțional; profilurile fără aceste câmpuri joacă exact ca înainte.
// Folosesc doar ce arată API-ul de jucător.

const (
	// Rezervele de mai jos sunt pentru 100.000 bani de pornire și se scalează.
	refCash       = 100000
	firstReserve  = 30000 // păstrat la primul avanpost
	secondReserve = 8000  // păstrat la al doilea
	lastReserve   = 3000  // păstrat când mai avem ultima șansă
	capReserve    = 5000  // păstrat de vânătorul de plafon
	typicalCap    = 50000 // cât ar da cel mult un rival fără avanpost

	junkQuality   = 0.8                    // sub atât nu cumpără decât în ultimele runde
	lastRounds    = 8                      // fără avanpost aici: orice e bun, ca să se califice
	secondShot    = 550 * time.Millisecond // atât trebuie să rămână pentru a doua ofertă a lunetistului
	unsureMargin  = 250 * time.Millisecond // marjă cât ceasul serverului e estimat dintr-o singură rundă
	shortDuration = 5                      // durata contractului când banii nu ajung

	undercutTicks  = 150 // cât ține prețul subcotatorului un prag de cost
	undercutFloor  = 1.4 // pragul, ca înmulțitor al costului
	undercutRating = 4.5 // de la reputația asta urcă prețul
	undercutAfter  = 0.9

	fullPremium     = 7  // peste lista de preț când forajul e plin
	replaceLead     = 3  // cu atâtea tick-uri înainte de expirare semnează înlocuitorul
	continuousStuck = 6  // înlocuitorul poate sta în coadă până se eliberează locul
	maxChunk        = 40 // unități pe contract: forajul activează doar contracte întregi
)

// scaled aduce o sumă gândită pentru 100.000 la banii de pornire ai meciului.
func scaled(amount, start int64) int64 {
	if start <= 0 {
		return amount
	}
	return amount * start / refCash
}

// allinLimit: mult pe primul avanpost, aproape tot ce rămâne pe al doilea.
func allinLimit(p AuctionProfile, s situation) int64 {
	if s.owned == 0 {
		return min(int64(float64(s.cash)*p.Fraction), s.cash-scaled(firstReserve, s.start))
	}
	return s.cash - scaled(secondReserve, s.start)
}

// strategyLimit este cel mult cât dă pe avanpostul scos acum; 0 = nu îl vrea.
func strategyLimit(p AuctionProfile, s situation) int64 {
	if s.owned == 0 && s.total > 0 && s.roundNo > s.total-lastRounds {
		return s.cash - scaled(lastReserve, s.start)
	}
	if p.SecureSecond && secondChance(s) {
		return s.cash - scaled(lastReserve, s.start)
	}
	preference, monopoly := s.preference, s.monopoly
	if preference <= 0 {
		preference = 1
	}
	if monopoly <= 0 {
		monopoly = 1
	}
	// allin întoarce limita dacă avanpostul trece pragurile.
	allin := func() int64 {
		first := 1.4
		if s.late {
			first = 0.9
		}
		need := first
		if s.owned > 0 {
			need = 1.1
		}
		if s.quality < junkQuality || s.quality*preference < need {
			return 0
		}
		limit := allinLimit(p, s)
		if p.Monopoly {
			// Dă mai mult sau mai puțin după rivali, dar fără să atingă rezerva.
			reserve := int64(firstReserve)
			if s.owned > 0 {
				reserve = secondReserve
			}
			limit = min(int64(float64(limit)*monopoly), s.cash-scaled(reserve, s.start))
		}
		return limit
	}
	switch p.Strategy {
	case "premium":
		return premiumLimit(p, s)
	case "profet":
		return profetLimit(p, s)
	case "allin":
		return allin()
	case "pereche": // două avanposturi bune: primul nu ia mai mult de „fractiune”
		need := 1.1
		if s.owned > 0 {
			need = 1.0
		}
		if s.late {
			need = junkQuality
		}
		if s.quality < need {
			return 0
		}
		if s.owned == 0 {
			return int64(float64(s.cash) * p.Fraction)
		}
		return s.cash - scaled(capReserve, s.start)
	case "plafon":
		if s.quality >= 1.2 {
			return min(max(allinLimit(p, s), s.rivalCap+1), s.cash-scaled(capReserve, s.start))
		}
		if s.owned == 0 && s.late {
			return allin()
		}
	case "valoare":
		need := 1.0
		if s.total > 0 && s.roundNo*4 > s.total*3 {
			need = 0.6
		}
		if s.quality >= need {
			return int64(float64(s.cash) * math.Min(0.6, p.Fraction*s.quality))
		}
	}
	return 0
}

// strategyBid este oferta de acum a unui profil cu strategie.
func strategyBid(p AuctionProfile, s situation) int64 {
	limit := strategyLimit(p, s)
	if limit < s.minBid || limit <= s.high {
		return 0
	}
	var amount int64
	switch {
	case p.Strategy == "premium" || p.Strategy == "profet":
		amount = proBid(p, s, limit)
	case p.SnipeMs > 0: // o singură ofertă, pe final
		lead := s.snipe
		if lead <= 0 {
			lead = time.Duration(p.SnipeMs) * time.Millisecond
		}
		switch {
		case s.timeLeft > lead:
			return 0
		case !s.fired:
			amount = min(limit, s.high+max(1, limit/5))
		case s.timeLeft >= secondShot:
			amount = limit
		default:
			return 0
		}
	case p.SecondsBefore > 0 && s.timeLeft > time.Duration(p.SecondsBefore*float64(time.Second)):
		return 0
	case p.Strategy == "plafon":
		amount = min(limit, max(s.rivalCap+1, s.high+1))
	default:
		amount = min(limit, s.high+max(1, limit/6))
	}
	if amount < s.minBid || amount <= s.high || amount > s.cash {
		return 0
	}
	return amount
}

// rivalCap estimează cât ar da cel mult un rival obișnuit, din soldurile publice
// și câte avanposturi are fiecare. Cine are două nu mai oferă.
func rivalCap(board []client.LeaderboardEntry, owned map[string]int, me string, quality float64, start int64) int64 {
	var caps []int64
	for _, e := range board {
		var limit int64
		switch {
		case e.TeamName == me:
		case owned[e.TeamName] == 0:
			limit = min(scaled(typicalCap, start), e.Balance*6/10)
		case owned[e.TeamName] == 1 && quality >= 0.9:
			limit = e.Balance / 2
		}
		if limit > 0 {
			caps = append(caps, limit)
		}
	}
	if len(caps) == 0 {
		return 0
	}
	slices.Sort(caps)
	return caps[len(caps)/2]
}

// zoneFactors spune, pentru un avanpost, cât îl preferă cel care vrea zone mari
// (mai ales una în care e deja) și cât de liberă de rivali e zona lui.
func zoneFactors(state *client.GameStateInfo, me, store string) (preference, monopoly float64) {
	var id int64
	for _, s := range state.Stores {
		if s.Name == store {
			id = s.Id
		}
	}
	owner := make(map[int64]string, len(state.Stores))
	for _, s := range state.Stores {
		owner[s.Id] = s.Owner
	}
	var mean, biggest, people, rivals float64
	inside := false
	for _, z := range state.Zones {
		mean += float64(z.Population) / float64(len(state.Zones))
		if !slices.Contains(z.StoreIds, id) {
			continue
		}
		biggest = math.Max(biggest, float64(z.Population))
		others, taken := 0, 0
		for _, other := range z.StoreIds {
			if other == id {
				continue
			}
			others++
			switch owner[other] {
			case "":
			case me:
				inside = true
			default:
				taken++
			}
		}
		people += float64(z.Population)
		rivals += float64(z.Population) * float64(taken) / float64(max(others, 1))
	}
	if people == 0 || mean == 0 {
		return 1, 1
	}
	preference = math.Max(0.85, math.Min(1.2, biggest/mean))
	if inside {
		preference *= 1.25
	}
	return preference, 1.15 - 0.3*rivals/people
}

// targetPrice este prețul de profit; subcotatorul coboară sub el până își face
// reputația.
func targetPrice(p PriceProfile, ceiling, cost float64, tick int64, rating float64) float64 {
	price := bestPrice(ceiling, cost, 0)
	if p.Undercut <= 0 {
		return price
	}
	early := tick < undercutTicks
	if !early && rating >= undercutRating {
		return math.Max(cost, price*undercutAfter)
	}
	price *= p.Undercut
	if early {
		price = math.Max(price, undercutFloor*cost)
	}
	return math.Max(cost, price)
}

// sellPrice ridică prețul țintă cât marfa disponibilă să nu se termine.
func sellPrice(target, ceiling, stock, demand float64) int64 {
	if demand > 0 {
		target = math.Max(target, ceiling*(1-stock/demand))
	}
	return max(1, int64(math.Ceil(target)))
}

// expectedSales sunt unitățile pe tick pe care le cumpără clienții la prețul ăsta.
func expectedSales(price, ceiling, demand float64, capacity int) float64 {
	if ceiling <= 0 {
		return 0
	}
	sales := demand * math.Max(0, 1-price/ceiling)
	if capacity > 0 {
		sales = math.Min(sales, float64(capacity))
	}
	return sales
}

// neededUnits este cât pe tick mai trebuie comandat: vânzările, minus surplusul
// din stoc și ce vine deja; niciodată mai mult decât locul liber de pe raft.
func neededUnits(sales float64, stock, capacity, duration, covered int) int {
	excess := math.Max(0, float64(stock)-sales)
	need := int(math.Round(sales-excess/float64(max(duration, 1)))) - covered
	if capacity > 0 {
		need = min(need, capacity-stock)
	}
	return max(0, need)
}

// endgameCap taie comanda care n-ar mai apuca să se vândă: pipeline sunt
// unitățile care mai vin din contractele vii până la final.
func endgameCap(need int, sales float64, stock, pipeline, left, duration int) int {
	if duration < 2 || left < 2 {
		return 0
	}
	missing := sales*float64(left-1) - float64(stock+pipeline)
	if missing <= 0 {
		return 0
	}
	return int(math.Min(float64(need), math.Ceil(missing/float64(duration-1))))
}

// calibrate corectează cererea după cât s-a vândut. Cu raftul gol vânzarea e
// doar o limită de jos, deci poate numai să urce corecția.
func calibrate(factor, sold, predicted float64, soldOut bool) float64 {
	if predicted < 5 || sold < 0 {
		return factor
	}
	sample := factor * sold / predicted
	if soldOut && sample < factor {
		return factor
	}
	return math.Max(0.6, math.Min(1.4, 0.8*factor+0.2*sample))
}

// planOrders împarte comanda în bucăți, pe foraje, de la cel mai ieftin cu loc.
// Cu queueFull restul mare stă la coadă la un foraj plin, plătit peste listă ca să
// intre primul.
func planOrders(need, duration int, budget int64, suppliers []client.Supplier, free map[int64]int,
	extra map[int64]int64, queueFull bool) []client.ContractRequest {
	var orders []client.ContractRequest
	wanted := need
	if duration < 2 {
		return nil
	}
	add := func(id, offer int64, units int) {
		units = int(min(int64(units), budget/(offer*int64(duration))))
		for units > 0 {
			quantity := min(units, maxChunk)
			orders = append(orders, client.ContractRequest{SupplierId: id, QuantityPerTick: quantity, OfferedPrice: offer, DurationTicks: duration})
			budget -= offer * int64(quantity) * int64(duration)
			need -= quantity
			units -= quantity
		}
	}
	for _, s := range suppliers {
		if need > 0 && free[s.Id] > 0 {
			add(s.Id, s.PricePerUnit+extra[s.Id], min(need, free[s.Id]))
		}
	}
	if !queueFull || need <= 0 || need*4 < wanted {
		return orders
	}
	for _, s := range suppliers {
		if free[s.Id] < need {
			add(s.Id, s.PricePerUnit+fullPremium+extra[s.Id], min(need, s.CapacityPerTick))
			break
		}
	}
	return orders
}

// ticksLeft este câte tick-uri mai sunt; foarte multe dacă nu știm lungimea.
func (b *bot) ticksLeft() int {
	if b.matchTicks <= 0 {
		return math.MaxInt32
	}
	return max(0, b.matchTicks-int(b.tick))
}

// incoming este cât livrează la tick-ul următor contractele active.
func (b *bot) incoming(storeID int64) int {
	n := 0
	for _, c := range b.contracts {
		if c.StoreId == storeID && c.Status == "ACTIVE" && c.EndTick > b.tick {
			n += c.QuantityPerTick
		}
	}
	return n
}

// replacing este cât pe tick vine din contracte care nu trebuie încă înlocuite.
func (b *bot) replacing(storeID int64) int {
	n := 0
	for _, c := range b.contracts {
		lead := int64(max(1, min(replaceLead, c.DurationTicks/4)))
		if c.StoreId == storeID && (c.Status == "ACTIVE" || c.Status == "QUEUED") && c.EndTick > b.tick+lead {
			n += c.QuantityPerTick
		}
	}
	return n
}

// pipeline sunt unitățile care mai vin până la final din contractele vii.
func (b *bot) pipeline(storeID int64) int {
	n := 0
	for _, c := range b.contracts {
		if c.StoreId != storeID || (c.Status != "ACTIVE" && c.Status != "QUEUED") {
			continue
		}
		ticks := min(int(c.EndTick-b.tick), b.ticksLeft())
		if c.Status == "QUEUED" {
			ticks--
		}
		n += c.QuantityPerTick * max(0, ticks)
	}
	return n
}

// priceWon pune prețul pe avanposturile abia câștigate, încă din licitație.
func (b *bot) priceWon(ctx context.Context) {
	if b.state == nil {
		return
	}
	for _, s := range b.state.Stores {
		if s.Owner != b.team || b.shops[s.Id] != nil {
			continue
		}
		ctx, cancel := context.WithTimeout(ctx, requestTimeout)
		defer cancel()
		goods, ok := b.readGoods(ctx)
		if !ok {
			return
		}
		d := float64(max(b.maxDuration, 2))
		cost := float64(goods.m.cheapest) * d / (d - 1)
		price := sellPrice(targetPrice(b.profile.Price, float64(goods.m.ceiling), cost, 0, s.Rating), 0, 0, 0)
		if err := b.c.SetPricing(ctx, s.Id, client.PricingRequest{ProductCategory: goods.category, QualityTier: goods.tier, Price: price}); err != nil {
			b.log.Warn("preț respins", "err", err)
			continue
		}
		b.shops[s.Id] = &shop{price: price}
	}
}

// operate este tick-ul de joc al unui profil cu marfa.strategie.
func (b *bot) operate(ctx context.Context) {
	if b.profile.Supply.Strategy == "expert" {
		b.operateExpert(ctx)
		return
	}
	if len(b.stores) == 0 || len(b.zones) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	goods, ok := b.readGoods(ctx)
	if !ok {
		return
	}
	continuous := b.profile.Supply.Strategy == "continua"
	left := b.ticksLeft()
	duration := min(b.maxDuration, left)
	stuck := stuckTicks
	if continuous {
		stuck = max(stuckTicks, min(continuousStuck, duration-1))
	}
	if duration >= 2 {
		b.cancelStuck(ctx, stuck)
	}
	d := float64(max(duration, 2))
	cost := float64(goods.m.cheapest) * d / (d - 1)
	ceiling := float64(goods.m.ceiling)

	// Soldul din clasament poate fi dinaintea comenzilor de la tick-ul trecut.
	if me, err := b.c.GetMe(ctx); err == nil {
		b.cash = me.Balance
	}
	budget := b.cash
	for i, store := range b.stores {
		sh := b.shops[store.StoreId]
		if sh == nil {
			sh = &shop{}
			b.shops[store.StoreId] = sh
		}
		if sh.factor == 0 {
			sh.factor = 1
		}
		stock := 0
		for _, item := range store.Inventory {
			if item.ProductCategory == goods.category && item.QualityTier == goods.tier {
				stock = item.Quantity
			}
		}
		pool := storeDemand(store.StoreId, b.zones)
		if b.profile.Supply.Observed && sh.seen == b.tick-1 && sh.price > 0 {
			delivered := min(sh.incoming, max(0, store.ShelfCapacity-sh.stock))
			predicted := expectedSales(float64(sh.price), ceiling, pool*sh.factor, 0)
			sh.factor = calibrate(sh.factor, float64(sh.stock+delivered-stock), predicted, stock == 0)
		}
		sh.seen, sh.stock, sh.incoming = b.tick, stock, b.incoming(store.StoreId)
		demand := pool * sh.factor
		target := targetPrice(b.profile.Price, ceiling, cost, b.tick, store.Rating)
		// De vânzare la tick-ul următor: stocul și ce livrează contractele active.
		price := sellPrice(target, ceiling, float64(stock+sh.incoming), demand)
		if price != sh.price {
			err := b.c.SetPricing(ctx, store.StoreId, client.PricingRequest{ProductCategory: goods.category, QualityTier: goods.tier, Price: price})
			if err != nil {
				b.log.Warn("preț respins", "err", err)
			} else {
				sh.price = price
			}
		}

		share := budget / int64(len(b.stores)-i)
		if duration < 2 {
			continue
		}
		covered := b.covered(store.StoreId)
		if continuous {
			covered = b.replacing(store.StoreId)
		}
		sales := expectedSales(target, ceiling, demand, store.ShelfCapacity)
		need := neededUnits(sales, stock, store.ShelfCapacity, duration, covered)
		if b.profile.Supply.NoWaste {
			need = endgameCap(need, sales, stock, b.pipeline(store.StoreId), left, duration)
		}
		if need < max(1, int(sales/10)) {
			continue
		}
		term := duration
		if goods.m.cheapest*int64(need)*int64(term) > share {
			term = min(term, shortDuration)
		}
		for _, order := range planOrders(need, term, share, goods.suppliers, goods.free, b.extra, continuous) {
			order.StoreId = store.StoreId
			if err := b.c.SubmitContract(ctx, order); err != nil {
				if b.learnDuration(err) {
					return
				}
				b.log.Warn("contract respins", "tick", b.tick, "err", err)
				continue
			}
			budget -= order.OfferedPrice * int64(order.QuantityPerTick) * int64(order.DurationTicks)
			goods.free[order.SupplierId] -= order.QuantityPerTick
		}
	}
}
