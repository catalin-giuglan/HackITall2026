package brain

import (
	"math"
	"time"
)

// Licitația. DecideBid hotărăște dacă oferim acum și cât, în trei pași:
//
//  1. avem voie și e momentul? (mai avem loc, nu conducem deja, suntem aproape
//     de finalul rundei)
//  2. cât valorează pentru noi avanpostul? BidLimit:
//     cash × fracție × calitate^exponent, mutat după ce mai urmează la
//     licitație, fără să atingem rezerva pentru contracte
//  3. cât oferim acum? o parte din limită la început, apoi în pași
//
// Peste toate stă regula anti-descalificare (safety.go): dacă runda nu are voie
// să rămână fără ofertă, oferim măcar minimul.
//
// Reglajele sunt în settings.go.

// DecideBid întoarce suma de oferit acum; ok = false înseamnă că nu oferim.
func DecideBid(in AuctionInput) (amount int64, ok bool) {
	// 1. Avem voie și e momentul?
	if in.Settings.MaxStoresPerTeam > 0 && in.MyStores >= in.Settings.MaxStoresPerTeam {
		return 0, false
	}
	if in.MyName != "" && in.Round.CurrentLeader == in.MyName {
		return 0, false
	}
	if !insideBidWindow(in) {
		return 0, false
	}

	high := in.Round.CurrentHighBid
	minBid := max(in.Settings.MinBid, 1)
	contested, richest := competition(in)
	if !contested && high == 0 {
		return minBid, minBid <= in.Cash // nu mai are cine concura
	}

	// 2. și 3. Limita, apoi suma de acum.
	limit := BidLimit(in)
	amount = proposedBid(in, limit, richest)

	if amount > limit || amount <= high || amount > in.Cash {
		// Regula anti-descalificare: runda nu rămâne fără ofertă.
		if in.MustBid && high == 0 && !waiting(in) {
			return minBid, minBid <= in.Cash
		}
		return 0, false
	}
	return amount, true
}

// insideBidWindow spune dacă am ajuns aproape de finalul rundei. Fereastra e cel
// mult jumătate din rundă, scurtată puțin la întâmplare (luck.go).
func insideBidWindow(in AuctionInput) bool {
	window := bidWindow
	if d := time.Duration(in.Settings.RoundDurationSeconds) * time.Second / 2; d > 0 {
		window = min(window, d)
	}
	window = time.Duration(float64(window) * (1 - in.Luck.Window))
	return in.TimeLeft > 0 && in.TimeLeft <= window
}

// BidLimit este cel mai mult cât vrem să dăm pentru avanpostul curent.
func BidLimit(in AuctionInput) int64 {
	quality := min(in.Estimate.Quality, maxQuality)

	// Primul și al doilea avanpost au fracții și praguri diferite.
	fraction, minQuality := firstFraction, firstMinQuality
	if in.MyStores > 0 {
		fraction, minQuality = secondFraction, secondMinQuality
	}
	// În ultima treime a licitației nu mai avem de unde alege.
	late := in.TotalStores > 0 && in.RoundsLeft*3 <= in.TotalStores
	if late {
		minQuality = 0
	}
	// Fără niciun avanpost și fără marjă de siguranță: luptăm pentru oricare.
	if in.MyStores == 0 && in.Margin <= 0 && !holdDesperation(in) {
		return int64(float64(in.Cash) * desperateFraction)
	}
	if quality < minQuality {
		return 0
	}
	// Comparația cu ce urmează: dăm mai mult pe cel mai bun rămas, mai puțin
	// când vin multe mai bune. Al doilea loc îl păstrăm pentru unul bun.
	if in.Pool.Remaining > 0 {
		better := in.Pool.BetterShare()
		if in.MyStores > 0 && !late && better > secondMaxBetter {
			return 0
		}
		fraction *= 1 + poolSwing*(1-2*better)
	}

	limit := int64(float64(in.Cash) * fraction * math.Pow(quality, qualityExponent))
	limit = marketLimit(in, quality, limit) // schimbă ceva doar în varianta B
	return max(0, min(limit, in.Cash-supplyReserve(in)))
}

// supplyReserve sunt banii pe care nu îi dăm la licitație: câte un contract
// pentru fiecare avanpost, dar cel mult maxReserveShare din cash.
func supplyReserve(in AuctionInput) int64 {
	reserve := int64(in.Estimate.ContractCost) * int64(in.MyStores+1)
	if reserve <= 0 {
		reserve = in.Cash / 4
	}
	return min(reserve, int64(float64(in.Cash)*maxReserveShare))
}

// proposedBid este suma pe care am oferi-o acum, înainte de verificarea finală:
// o deschidere dacă nu a oferit nimeni, altfel un pas peste oferta de acum.
func proposedBid(in AuctionInput, limit, richest int64) int64 {
	high := in.Round.CurrentHighBid
	minBid := max(in.Settings.MinBid, 1)
	spread := 1 + in.Luck.Amount // variația nu poate trece peste limită

	var amount int64
	if high == 0 {
		amount = max(minBid, min(limit, int64(float64(limit)*openingShare*spread)))
	} else {
		amount = high + max(1, int64(float64(limit)*raiseShare*spread))
		if amount > limit && limit > high {
			amount = limit
		}
	}
	if richest > 0 { // peste ce are cel mai bogat rival n-are rost
		amount = min(amount, max(richest+1, high+1, minBid))
	}
	if in.Settings.MaxBid > 0 {
		amount = min(amount, in.Settings.MaxBid)
	}
	return amount
}

// competition spune dacă mai poate licita vreun rival și cât are cel mai bogat.
// Fără informații despre rivali presupunem că există concurență (richest = 0).
func competition(in AuctionInput) (contested bool, richest int64) {
	if len(in.Rivals) == 0 {
		return true, 0
	}
	for _, r := range in.Rivals {
		if in.Settings.MaxStoresPerTeam > 0 && r.Stores >= in.Settings.MaxStoresPerTeam {
			continue
		}
		contested = true
		richest = max(richest, r.Cash)
	}
	return contested, richest
}
