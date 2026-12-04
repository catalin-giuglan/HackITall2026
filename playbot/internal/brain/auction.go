package brain

import "time"

// Omul 3. Vezi PLAN_MODULE.md, secțiunea 5.

// Valori de reglat prin meciuri de probă.
const (
	bidWindow         = 2 * time.Second // oferim doar aproape de final
	firstFraction     = 0.30            // din cash, pentru primul avanpost mediu
	secondFraction    = 0.25            // din cash rămas, pentru al doilea
	desperateFraction = 0.60            // fără avanpost și fără marjă
	maxQuality        = 2.0             // peste atât nu mai creștem limita
	firstMinQuality   = 0.7             // sub atât nu merită primul loc
	secondMinQuality  = 0.9             // sub atât nu merită al doilea
	openingShare      = 0.5             // prima noastră ofertă, din limită
	raiseShare        = 1.0 / 6         // pasul de supralicitare, din limită
)

// BidLimit este cel mai mult cât vrem să dăm pentru avanpostul curent.
func BidLimit(in AuctionInput) int64 {
	quality := min(in.Estimate.Quality, maxQuality)

	fraction, minQuality := firstFraction, firstMinQuality
	if in.MyStores > 0 {
		fraction, minQuality = secondFraction, secondMinQuality
	}
	// Spre finalul licitației nu mai avem de unde alege.
	if in.TotalStores > 0 && in.RoundsLeft*3 <= in.TotalStores {
		minQuality = 0
	}
	if in.MyStores == 0 && in.Margin <= 0 {
		return int64(float64(in.Cash) * desperateFraction)
	}
	if quality < minQuality {
		return 0
	}

	// Păstrăm bani de un contract pentru fiecare avanpost, dar cel mult jumătate.
	reserve := int64(in.Estimate.ContractCost) * int64(in.MyStores+1)
	if reserve <= 0 {
		reserve = in.Cash / 4
	}
	reserve = min(reserve, in.Cash/2)
	limit := int64(float64(in.Cash) * fraction * quality)
	return max(0, min(limit, in.Cash-reserve))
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

// DecideBid întoarce suma de oferit acum; ok = false înseamnă că nu oferim.
func DecideBid(in AuctionInput) (amount int64, ok bool) {
	high := in.Round.CurrentHighBid
	if in.Settings.MaxStoresPerTeam > 0 && in.MyStores >= in.Settings.MaxStoresPerTeam {
		return 0, false
	}
	if in.MyName != "" && in.Round.CurrentLeader == in.MyName {
		return 0, false
	}
	window := bidWindow
	if d := time.Duration(in.Settings.RoundDurationSeconds) * time.Second / 2; d > 0 {
		window = min(window, d)
	}
	if in.TimeLeft <= 0 || in.TimeLeft > window {
		return 0, false
	}

	minBid := max(in.Settings.MinBid, 1)
	contested, richest := competition(in)
	if !contested && high == 0 {
		return minBid, minBid <= in.Cash // nu mai are cine concura
	}

	limit := BidLimit(in)
	if high == 0 {
		amount = max(minBid, int64(float64(limit)*openingShare))
	} else {
		amount = high + max(1, int64(float64(limit)*raiseShare))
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

	if amount > limit || amount <= high || amount > in.Cash {
		// Regula anti-descalificare: runda nu rămâne fără ofertă.
		if in.MustBid && high == 0 {
			return minBid, minBid <= in.Cash
		}
		return 0, false
	}
	return amount, true
}
