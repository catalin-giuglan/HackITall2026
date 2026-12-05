package main

import (
	"math"
	"time"
)

// Deciziile adversarilor. Sunt separate de botul nostru (internal/brain) intenționat:
// când reglăm botul, adversarii trebuie să rămână la fel.

// situation este ce vede un adversar în runda deschisă.
type situation struct {
	roundNo   int // a câta rundă din licitație
	owned     int
	maxStores int // limita serverului
	cash      int64
	high      int64
	leading   bool
	timeLeft  time.Duration
	minBid    int64
	quality   float64 // nota avanpostului scos la licitație; 1 = mediu
	late      bool    // ultima treime de runde

	// Doar pentru profilurile cu strategie.
	total      int   // câte runde sunt în licitație; 0 = necunoscut
	start      int64 // banii de pornire
	rivalCap   int64
	preference float64       // cât preferă zona; 0 = 1
	monopoly   float64       // cât de liberă de rivali e zona; 0 = 1
	snipe      time.Duration // cu cât înainte de final trage lunetistul
	fired      bool          // a mai oferit în runda asta

	// Doar pentru premium și profet (strategii_pro.go).
	richest       int64 // soldul celui mai bogat rival care mai poate licita
	better        int   // avanposturi cel puțin la fel de bune încă nescoase
	predictedHigh int64 // cu cât se vinde când e disputat
}

// nextBid întoarce oferta de făcut acum; 0 = nu oferă.
func nextBid(p AuctionProfile, s situation) int64 {
	limitStores := p.MaxStores
	if s.maxStores > 0 {
		limitStores = min(limitStores, s.maxStores)
	}
	if s.owned >= limitStores || s.leading || s.roundNo <= p.WaitRounds || s.timeLeft <= 0 {
		return 0
	}
	if p.Strategy != "" {
		return strategyBid(p, s)
	}
	if p.SecondsBefore > 0 && s.timeLeft > time.Duration(p.SecondsBefore*float64(time.Second)) {
		return 0
	}
	share := p.Fraction
	if p.Quality {
		if s.quality < p.MinQuality && !s.late {
			return 0
		}
		share = min(maxCashShare, p.Fraction*min(s.quality, maxScore))
	}
	limit := int64(float64(s.cash) * share)
	amount := limit
	if !p.AllAtOnce {
		if s.high == 0 {
			amount = max(s.minBid, limit/2)
		} else {
			amount = min(limit, s.high+max(1, limit/10))
		}
	}
	if amount < s.minBid || amount <= s.high || amount > s.cash {
		return 0
	}
	return amount
}

// market sunt cifrele de piață ale mărfii vândute.
type market struct {
	cheapest int64
	dearest  int64
	ceiling  int64 // R: la prețul ăsta nu mai cumpără nimeni
}

// nextPrice întoarce prețul pentru tick-ul următor. settled spune dacă avanpostul
// a avut timp să primească marfă.
func nextPrice(p PriceProfile, current int64, stock, units int, settled bool, m market) int64 {
	if !p.Adaptive {
		return max(1, int64(math.Round(float64(m.dearest)*p.Markup)))
	}
	price := current
	switch {
	case price == 0:
		price = int64(math.Round(float64(m.cheapest) * p.Markup))
	case settled && stock == 0:
		price += 2
	case stock > units:
		price--
	}
	return max(m.cheapest+1, min(price, m.ceiling-1))
}

// nextUnits întoarce câte unități pe tick vrea să primească un avanpost.
func nextUnits(p SupplyProfile, current float64, stock, capacity int, settled bool) float64 {
	if !p.Adaptive || current == 0 {
		return float64(p.UnitsPerTick)
	}
	switch {
	case settled && stock == 0:
		current *= 1.1
	case float64(stock) > 2*current:
		current *= 0.9
	}
	if capacity > 0 {
		current = math.Min(current, float64(capacity))
	}
	return math.Max(1, current)
}
