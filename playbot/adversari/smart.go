package main

import (
	"math"

	"github.com/hackathon/playbot/internal/client"
)

// Calculele adversarilor puternici (profiles/puternici/). Sunt ce ar deduce o
// echipă din manual, scrise separat de internal/brain intenționat.

// Valorile implicite ale serverului, din manual.
const (
	unitsPerCustomer = 1.5
	maxScore         = 2.0 // peste atât un avanpost nu mai ridică limita
	maxCashShare     = 0.7 // oricât de bun ar fi, nu dau mai mult din cash
	stuckTicks       = 3   // după atât anulează un contract rămas în coadă
	maxExtra         = 4   // cât oferă cel mult peste prețul de listă
)

// storeScores dă fiecărui avanpost o notă după locuitorii pe care îi poate
// primi: populația zonelor lui împărțită la câte avanposturi are zona. 1 = mediu.
// Fără apartenența zonelor toate ies 1.
func storeScores(state *client.GameStateInfo) map[string]float64 {
	raw := make(map[int64]float64)
	for _, z := range state.Zones {
		for _, id := range z.StoreIds {
			raw[id] += float64(z.Population) / float64(len(z.StoreIds))
		}
	}
	var sum float64
	for _, s := range state.Stores {
		sum += raw[s.Id]
	}
	scores := make(map[string]float64, len(state.Stores))
	for _, s := range state.Stores {
		scores[s.Name] = 1
		if sum > 0 {
			scores[s.Name] = raw[s.Id] * float64(len(state.Stores)) / sum
		}
	}
	return scores
}

// storeDemand este cererea unui avanpost la preț zero: din fiecare zonă primește
// locuitori după cât e reputația lui din cele ale avanposturilor cu proprietar.
func storeDemand(storeID int64, zones []client.ZoneStat) float64 {
	var total float64
	for _, z := range zones {
		var mine, owned float64
		for _, s := range z.Stores {
			if s.StoreId == storeID {
				mine = s.Rating
				owned += s.Rating
			} else if s.OwnerTeam != "" {
				owned += s.Rating
			}
		}
		if mine > 0 {
			total += float64(z.Population) * mine / owned * unitsPerCustomer
		}
	}
	return total
}

// bestPrice este prețul cu profit maxim când cererea scade liniar până la zero
// la ceiling, micșorat cu discount.
func bestPrice(ceiling, cost, discount float64) float64 {
	return math.Max(cost, (ceiling+cost)/2*(1-discount))
}

// smartPrice este bestPrice, ridicat cât marfa pe care o avem să nu se termine.
func smartPrice(p PriceProfile, ceiling, cost, demand, stock float64) int64 {
	price := bestPrice(ceiling, cost, p.Discount)
	if demand > 0 {
		price = math.Max(price, ceiling*(1-stock/demand))
	}
	return max(1, int64(math.Ceil(price)))
}

// smartUnits întoarce câte unități pe tick să mai comande: vânzările așteptate la
// prețul bun, minus surplusul din stoc, consumat pe durata unui contract.
// Contractele deja semnate le scade order.
func smartUnits(p PriceProfile, ceiling, cost, demand float64, stock, capacity, duration int) int {
	if ceiling <= 0 {
		return 0
	}
	sales := demand * math.Max(0, 1-bestPrice(ceiling, cost, p.Discount)/ceiling)
	if capacity > 0 {
		sales = math.Min(sales, float64(capacity))
	}
	excess := math.Max(0, float64(stock)-sales)
	return max(0, int(math.Round(sales-excess/float64(max(duration, 1)))))
}
