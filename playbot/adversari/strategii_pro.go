package main

import (
	"cmp"
	"context"
	"math"
	"slices"
	"time"

	"github.com/hackathon/playbot/internal/client"
)

// Adversarii „pro” (licitatie.strategie premium sau profet, marfa.strategie
// expert). Folosesc doar API-ul de jucător. Profilurile de dinainte nu trec pe
// aici, deci joacă exact ca înainte.

const (
	// Sume pentru 100.000 la start; se scalează cu banii de pornire.
	proSecondReserve = 36000 // păstrat la primul avanpost, ca al doilea să fie sigur
	proOpsReserve    = 6000  // păstrat la al doilea: ajunge pentru contracte scurte
	priorPrice       = 40000 // prețul presupus al unui avanpost mediu până vedem vânzări

	proSamples = 4   // sub atâtea vânzări văzute folosim și presupunerea
	proJump    = 0.8 // prima ofertă, din limită

	expertMinTerm   = 5    // durata când banii abia ajung
	expertMaxTerm   = 30   // peste atât nu mai urmărește cererea
	expertBuffer    = 1.1  // comandă peste vânzările așteptate, să nu rămână raftul gol
	expertMargin    = 1.15 // nu vinde sub atât ori costul real
	expertMaxExtra  = 5    // cât oferă cel mult peste prețul de listă
	expertCalmTicks = 30   // după atâtea tick-uri fără coadă, adaosul scade cu 1
	expertMinProb   = 0.1
)

// --- Licitație ---

// proNeed este nota minimă cerută; scade pe măsură ce se termină licitația.
func proNeed(owned, roundNo, total int) float64 {
	progress := 0.0
	if total > 0 {
		progress = float64(roundNo) / float64(total)
	}
	switch {
	case progress > 0.8:
		return 0.5
	case owned == 0 && progress <= 0.3:
		return 1.4
	case owned == 0 && progress <= 0.6:
		return 1.15
	case owned == 0:
		return 0.9
	case progress <= 0.35:
		return 1.05
	case progress <= 0.6:
		return 0.85
	default:
		return 0.7
	}
}

// proCap este cel mult cât permit rezerva și, la primul, „fractiune”.
func proCap(p AuctionProfile, s situation) int64 {
	if s.owned == 0 {
		return min(int64(float64(s.cash)*p.Fraction), s.cash-scaled(proSecondReserve, s.start))
	}
	return s.cash - scaled(proOpsReserve, s.start)
}

// secondChance: cu un singur avanpost și aproape de final, orice al doilea e bun.
func secondChance(s situation) bool {
	return s.owned == 1 && s.total > 0 && s.roundNo > s.total-lastRounds
}

// premiumLimit: dă tot ce permite rezerva pe avanposturile peste prag.
func premiumLimit(p AuctionProfile, s situation) int64 {
	if secondChance(s) {
		return s.cash - scaled(lastReserve, s.start)
	}
	quality := s.quality
	if p.Monopoly && s.monopoly > 0 {
		quality *= s.monopoly
	}
	if quality < proNeed(s.owned, s.roundNo, s.total) {
		return 0
	}
	return proCap(p, s)
}

// profetLimit dă cât crede că e nevoie ca să câștige: mai mult când au rămas
// puține avanposturi la fel de bune sau licitația avansează și n-are niciunul.
func profetLimit(p AuctionProfile, s situation) int64 {
	if secondChance(s) {
		return s.cash - scaled(lastReserve, s.start)
	}
	if s.quality < junkQuality && !s.late {
		return 0
	}
	// Sub prag trece doar dacă aproape nu mai are ce aștepta.
	if s.quality < proNeed(s.owned, s.roundNo, s.total) && s.better > 3 {
		return 0
	}
	// Peste prețul disputat: cine dă exact cât de obicei pierde la egalitate.
	need := s.predictedHigh * 11 / 10
	waited := s.owned == 0 && s.total > 0 && s.roundNo*3 > s.total
	if s.better <= 8 || waited {
		need = need * 6 / 5
	}
	return max(0, min(need, proCap(p, s)))
}

// proBid: o ofertă mare în ultimele SecondsBefore secunde, apoi, dacă e depășit,
// toată limita.
func proBid(p AuctionProfile, s situation, limit int64) int64 {
	if p.SecondsBefore > 0 && s.timeLeft > time.Duration(p.SecondsBefore*float64(time.Second)) {
		return 0
	}
	amount := limit
	if !s.fired {
		jump := int64(float64(limit) * proJump)
		if p.Strategy == "profet" && s.predictedHigh > 0 {
			// Începe de la prețul disputat, nu de la o parte din limită.
			jump = min(limit, s.predictedHigh)
		}
		amount = min(limit, max(jump, s.high+max(1, limit/5)))
	}
	// Peste cel mai bogat rival care mai poate licita n-are rost.
	if s.richest > 0 {
		amount = min(amount, max(s.richest+1, s.high+1, s.minBid))
	}
	return amount
}

// predictPrice estimează cu cât se vinde un avanpost de nota quality, din
// rapoartele preț/notă văzute (ca fracțiune din banii de pornire).
func predictPrice(ratios []float64, quantile, quality float64, start int64) int64 {
	prior := float64(scaled(priorPrice, start)) / float64(max(start, 1))
	all := slices.Clone(ratios)
	for len(all) < proSamples {
		all = append(all, prior)
	}
	slices.Sort(all)
	i := min(len(all)-1, int(quantile*float64(len(all))))
	return int64(all[i] * math.Min(quality, maxScore) * float64(start))
}

// betterLeft numără avanposturile încă nescoase la licitație cel puțin la fel de bune.
func betterLeft(state *client.GameStateInfo, scores map[string]float64, shown map[string]bool, current string) int {
	n := 0
	for _, s := range state.Stores {
		if s.Name != current && s.Owner == "" && !shown[s.Name] && scores[s.Name] >= scores[current] {
			n++
		}
	}
	return n
}

// richestRival este cel mai mare sold al unei echipe care mai poate licita.
func richestRival(board []client.LeaderboardEntry, owned map[string]int, me string, maxStores int) int64 {
	var richest int64
	for _, e := range board {
		if e.TeamName != me && (maxStores <= 0 || owned[e.TeamName] < maxStores) {
			richest = max(richest, e.Balance)
		}
	}
	return richest
}

// observeClose reține cu cât s-a vândut un avanpost bun.
func (b *bot) observeClose(a client.AuctionEvent) {
	quality := b.scores[a.StoreName]
	// Sub 0,9 și vânzările aproape pe nimic nu spun cât costă un avanpost bun.
	if quality < 0.9 || a.CurrentLeader == "" || b.start <= 0 || a.CurrentHighBid < b.start/10 {
		return
	}
	b.ratios = append(b.ratios, float64(a.CurrentHighBid)/float64(b.start)/math.Min(quality, maxScore))
	if len(b.ratios) > 20 {
		b.ratios = b.ratios[1:]
	}
}

// describePro adaugă ce mai văd profilurile premium și profet.
func (b *bot) describePro(s *situation, r *client.AuctionEvent) {
	if b.shown == nil {
		b.shown = make(map[string]bool)
	}
	b.shown[r.StoreName] = true
	owned := make(map[string]int)
	for _, store := range b.state.Stores {
		owned[store.Owner]++
	}
	s.richest = richestRival(b.board, owned, b.team, s.maxStores)
	s.better = betterLeft(b.state, b.scores, b.shown, r.StoreName)
	s.predictedHigh = predictPrice(b.ratios, 0.9, s.quality, b.start)
}

// --- Aprovizionare ---

// expertTerm alege durata: cât permit banii ca să acopere toată comanda.
func expertTerm(need int, offer, budget int64, maxDuration, left int) int {
	longest := min(maxDuration, left, expertMaxTerm)
	if need <= 0 || offer <= 0 {
		return longest
	}
	affordable := int(budget / (int64(need) * offer))
	return min(longest, max(expertMinTerm, affordable))
}

// maxOffer este cel mult cât merită plătit pe unitate ca marfa să mai aducă profit.
func maxOffer(price float64, duration int) int64 {
	d := float64(max(duration, 2))
	return int64(price * (d - 1) / d / expertMargin)
}

// planExpert împarte comanda pe foraje după costul așteptat (preț / șansa de a
// fi servit), doar în locul liber, în bucăți care expiră decalat. Dacă totul e
// plin, pune o singură bucată la coadă, cu adaos mare.
func planExpert(need, duration int, budget, limit int64, suppliers []client.Supplier,
	free map[int64]int, extra map[int64]int64, prob map[int64]float64) []client.ContractRequest {
	if duration < 2 || need <= 0 {
		return nil
	}
	offer := func(s client.Supplier) int64 {
		return max(s.PricePerUnit, min(limit, s.PricePerUnit+extra[s.Id]))
	}
	chance := func(s client.Supplier) float64 {
		if p, ok := prob[s.Id]; ok {
			return math.Max(expertMinProb, p)
		}
		return 1
	}
	ranked := slices.Clone(suppliers)
	slices.SortStableFunc(ranked, func(x, y client.Supplier) int {
		return cmp.Compare(float64(offer(x))/chance(x), float64(offer(y))/chance(y))
	})
	var orders []client.ContractRequest
	add := func(s client.Supplier, units int) {
		term := duration - len(orders)%3*(duration/6)
		price := offer(s)
		units = int(min(int64(min(units, maxChunk)), budget/(price*int64(term))))
		if units <= 0 || price > limit {
			return
		}
		orders = append(orders, client.ContractRequest{SupplierId: s.Id, QuantityPerTick: units, OfferedPrice: price, DurationTicks: term})
		budget -= price * int64(units) * int64(term)
		need -= units
		free[s.Id] -= units
	}
	for _, s := range ranked {
		for need > 0 && free[s.Id] > 0 {
			before := need
			add(s, min(need, free[s.Id]))
			if need == before {
				break
			}
		}
	}
	if len(orders) == 0 && len(ranked) > 0 {
		s := ranked[0]
		price := min(limit, s.PricePerUnit+expertMaxExtra)
		if units := int(min(int64(min(need, maxChunk, s.CapacityPerTick)), budget/(max(price, 1)*int64(duration)))); units > 0 && price >= s.PricePerUnit {
			orders = append(orders, client.ContractRequest{SupplierId: s.Id, QuantityPerTick: units, OfferedPrice: price, DurationTicks: duration})
		}
	}
	return orders
}

// queuePatience este după câte tick-uri în coadă se anulează: anularea costă 20%,
// așteptarea costă câte o livrare din durata plătită.
func queuePatience(duration int) int { return max(2, min(5, duration/6)) }

// watchQueue anulează ce stă la coadă și învață unde e loc.
func (b *bot) watchQueue(ctx context.Context) {
	if b.prob == nil {
		b.prob, b.judged, b.raised = make(map[int64]float64), make(map[int64]bool), make(map[int64]int64)
	}
	chance := func(id int64) float64 {
		if p, ok := b.prob[id]; ok {
			return p
		}
		return 1
	}
	for id, p := range b.prob {
		b.prob[id] = math.Min(1, p+0.01)
	}
	for id, extra := range b.extra {
		if extra > 0 && b.tick-b.raised[id] >= expertCalmTicks {
			b.extra[id], b.raised[id] = extra-1, b.tick
		}
	}
	for _, c := range b.contracts {
		age := b.tick - (c.EndTick - int64(c.DurationTicks))
		if c.Status == "ACTIVE" && !b.judged[c.ContractId] {
			b.judged[c.ContractId] = true
			b.prob[c.SupplierId] = 0.8*chance(c.SupplierId) + 0.2
		}
		if c.Status != "QUEUED" || age < 1 {
			continue
		}
		if !b.judged[c.ContractId] {
			b.judged[c.ContractId] = true
			b.prob[c.SupplierId] = 0.8 * chance(c.SupplierId)
			if b.raised[c.SupplierId] != b.tick || b.extra[c.SupplierId] == 0 {
				b.extra[c.SupplierId] = min(expertMaxExtra, b.extra[c.SupplierId]+1)
				b.raised[c.SupplierId] = b.tick
			}
		}
		if age >= int64(queuePatience(c.DurationTicks)) || c.EndTick-b.tick <= 2 {
			if err := b.c.CancelContract(ctx, c.ContractId); err != nil {
				b.log.Debug("anulare respinsă", "err", err)
			}
		}
	}
}

// unitCost este costul real al unei unități livrate din contractele vii: primul
// tick al fiecărui contract nu livrează. fallback când nu avem niciunul.
func unitCost(contracts []client.ContractState, storeID int64, fallback float64) float64 {
	var paid, units float64
	for _, c := range contracts {
		if c.StoreId == storeID && c.Status == "ACTIVE" && c.DurationTicks > 1 {
			paid += float64(c.OfferedPrice) * float64(c.QuantityPerTick) * float64(c.DurationTicks)
			units += float64(c.QuantityPerTick) * float64(c.DurationTicks-1)
		}
	}
	if units == 0 {
		return fallback
	}
	return paid / units
}

// operateExpert este tick-ul de joc al profilurilor cu marfa.strategie expert.
func (b *bot) operateExpert(ctx context.Context) {
	if len(b.stores) == 0 || len(b.zones) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	goods, ok := b.readGoods(ctx)
	if !ok {
		return
	}
	b.watchQueue(ctx)
	left := b.ticksLeft()
	ceiling := float64(goods.m.ceiling)
	fallback := float64(goods.m.cheapest+1) * 1.05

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
		if sh.seen == b.tick-1 && sh.price > 0 {
			delivered := min(sh.incoming, max(0, store.ShelfCapacity-sh.stock))
			predicted := expectedSales(float64(sh.price), ceiling, pool*sh.factor, 0)
			sh.factor = calibrate(sh.factor, float64(sh.stock+delivered-stock), predicted, stock == 0)
		}
		sh.seen, sh.stock, sh.incoming = b.tick, stock, b.incoming(store.StoreId)
		demand := pool * sh.factor

		cost := unitCost(b.contracts, store.StoreId, fallback)
		target := bestPrice(ceiling, cost, 0)
		price := sellPrice(math.Max(target, cost*expertMargin), ceiling, float64(stock+sh.incoming), demand)
		if price != sh.price {
			err := b.c.SetPricing(ctx, store.StoreId, client.PricingRequest{ProductCategory: goods.category, QualityTier: goods.tier, Price: price})
			if err != nil {
				b.log.Warn("preț respins", "err", err)
			} else {
				sh.price = price
			}
		}

		share := budget / int64(len(b.stores)-i)
		if min(b.maxDuration, left) < 3 {
			continue
		}
		sales := expectedSales(target, ceiling, demand, store.ShelfCapacity)
		covered := b.covered(store.StoreId)
		term := min(b.maxDuration, left, expertMaxTerm)
		need := neededUnits(sales*expertBuffer, stock, store.ShelfCapacity, term, covered)
		term = expertTerm(need, goods.m.cheapest+1, share, b.maxDuration, left)
		need = endgameCap(need, sales, stock, b.pipeline(store.StoreId), left, term)
		if need < max(1, int(sales/10)) {
			continue
		}
		for _, order := range planExpert(need, term, share, maxOffer(target, term), goods.suppliers, goods.free, b.extra, b.prob) {
			order.StoreId = store.StoreId
			if err := b.c.SubmitContract(ctx, order); err != nil {
				if b.learnDuration(err) {
					return
				}
				b.log.Warn("contract respins", "tick", b.tick, "err", err)
				continue
			}
			budget -= order.OfferedPrice * int64(order.QuantityPerTick) * int64(order.DurationTicks)
		}
	}
}
