package brain

import (
	"math"
	"time"
)

// Omul 3. Vezi PLAN_MODULE.md, secțiunea 5.

// Valori de reglat prin meciuri de probă. Sunt variabile doar ca să le putem
// încerca cu --param (params.go); în timpul meciului nu se schimbă.
var (
	bidWindow          = 2 * time.Second // oferim doar aproape de final
	firstFraction      = 0.30            // din cash, pentru primul avanpost mediu
	secondFraction     = 0.25            // din cash rămas, pentru al doilea
	desperateFraction  = 0.60            // fără avanpost și fără marjă
	maxQuality         = 2.0             // peste atât nu mai creștem limita
	qualityExponent    = 1.0             // peste 1: limita crește mai repede cu calitatea
	firstMinQuality    = 0.7             // sub atât nu merită primul loc
	secondMinQuality   = 0.9             // sub atât nu merită al doilea
	openingShare       = 0.5             // ținta minimă a ofertei, ca fracție din limită
	secondOpeningShare = 0.0             // ținta experimentală pentru un al doilea avanpost bun
	secondProfitShare  = 0.0             // partea din profitul marginal care poate fi plătită la licitație
	raiseShare         = 1.0 / 6         // pasul peste oferta rivalului, din limită
	poolSwing          = 0.25            // cât mută limita locul avanpostului între cele rămase
	secondMaxBetter    = 0.4             // al doilea: nu dacă o parte mai mare din rest e mai bună
	mustMinQuality     = 0.0             // cât timp avem răbdare, nu luăm sub atât doar de siguranță; 0 = fără răbdare
	mustLastShare      = 0.5             // răbdarea se termină când rămâne această parte din runde
	desperateLastShare = 0.2             // cu răbdare, oferta disperată abia când rămâne această parte
)

// patient spune dacă, fără niciun avanpost, ne permitem să așteptăm unul mai
// bun. Cât e true nu luptăm disperat și nu oferim minimul pe avanposturi slabe.
// Renunțăm la garanția din safety.go în schimbul calității, deci e oprită
// implicit. Un bot care a pierdut runde nu știe câte au rămas și nu așteaptă.
func patient(in AuctionInput) bool {
	return mustMinQuality > 0 && in.MyStores == 0 && !in.Blind && in.TotalStores > 0 &&
		float64(in.RoundsLeft) > mustLastShare*float64(in.TotalStores)
}

// holdDesperation amână oferta disperată când răbdarea e pornită. La sfârșitul
// răbdării marja e deja negativă, iar fără amânare am deschide cu jumătate din
// desperateFraction pe primul avanpost apărut, oricât de slab. Până atunci
// rămâne oferta minimă din MustBid. Se folosește doar fără niciun avanpost.
func holdDesperation(in AuctionInput) bool {
	if patient(in) {
		return true
	}
	return mustMinQuality > 0 && !in.Blind && in.TotalStores > 0 &&
		float64(in.RoundsLeft) > desperateLastShare*float64(in.TotalStores)
}

// waiting spune că lăsăm runda asta să treacă, deși siguranța ar cere o ofertă.
func waiting(in AuctionInput) bool {
	return patient(in) && in.Estimate.Quality < mustMinQuality
}

// BidLimit este cel mai mult cât vrem să dăm pentru avanpostul curent.
func BidLimit(in AuctionInput) int64 {
	quality := min(in.Estimate.Quality, maxQuality)

	fraction, minQuality := firstFraction, firstMinQuality
	if in.MyStores > 0 {
		fraction, minQuality = secondFraction, secondMinQuality
	}
	// Spre finalul licitației nu mai avem de unde alege.
	late := in.TotalStores > 0 && in.RoundsLeft*3 <= in.TotalStores
	if late {
		minQuality = 0
	}
	if in.MyStores == 0 && in.Margin <= 0 && !holdDesperation(in) {
		return max(0, min(int64(float64(in.Cash)*desperateFraction), auctionBudget(in)))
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
	return max(0, min(limit, auctionBudget(in)))
}

// auctionBudget păstrează bani de un contract pentru fiecare avanpost, în limita a jumătate din sold.
func auctionBudget(in AuctionInput) int64 {
	cash := max(0, in.Cash)
	reserve := int64(in.Estimate.ContractCost) * int64(in.MyStores+1)
	if reserve <= 0 {
		reserve = cash / 4
	}
	return cash - min(reserve, cash/2)
}

func secondProfitCap(in AuctionInput) (int64, bool) {
	if secondProfitShare == 0 || in.MyStores != 1 || !in.SecondMarginalValueKnown {
		return 0, false
	}
	cap := max(0, in.SecondMarginalValue*secondProfitShare)
	if cap >= float64(math.MaxInt64) {
		return math.MaxInt64, true
	}
	return int64(cap), true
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
	window = time.Duration(float64(window) * (1 - in.Luck.Window))
	if in.TimeLeft <= 0 || in.TimeLeft > window {
		return 0, false
	}

	minBid := max(in.Settings.MinBid, 1)
	budget := auctionBudget(in)
	if in.Settings.MaxBid > 0 {
		budget = min(budget, in.Settings.MaxBid)
	}
	if cap, ok := secondProfitCap(in); ok {
		budget = min(budget, cap)
	}
	if minBid > budget || high >= budget {
		return 0, false
	}

	contested, richest := competition(in)
	if !contested && high == 0 {
		return minBid, true // nu mai are cine concura
	}

	limit := BidLimit(in)
	ceiling := min(limit, budget)
	if minBid > ceiling || high >= ceiling {
		// Păstrăm oferta minimă de calificare dacă runda e încă liberă.
		if in.MustBid && high == 0 && !waiting(in) {
			return minBid, true
		}
		return 0, false
	}

	spread := 1 + in.Luck.Amount
	share := openingShare
	if in.MyStores == 1 && in.Estimate.Quality >= secondMinQuality {
		share = max(share, secondOpeningShare)
	}
	amount = max(minBid, int64(float64(limit)*share*spread))
	if high > 0 {
		step := max(1, int64(float64(limit)*raiseShare*spread))
		amount = max(amount, high+min(step, ceiling-high))
	}
	if richest > 0 && richest < ceiling {
		amount = min(amount, max(richest+1, high+1, minBid))
	}
	return min(amount, ceiling), true
}
