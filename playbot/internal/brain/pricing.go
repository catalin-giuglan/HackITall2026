package brain

import "math"

// Prețul de vânzare. Doi pași, pentru fiecare avanpost, la fiecare tick:
//
//   - Price: prețul care aduce cel mai mult profit, (R + cost) / 2, coborât cu
//     reducerea pentru concurență; ridicat dacă am rămâne fără marfă; niciodată
//     sub cost.
//   - Adapt: învățăm din vânzări. Corectăm prognoza cererii (α) și reducerea
//     pentru concurență (a), după reputație.
//
// R este prețul la care nu mai cumpără nimeni (demand.go). Reglajele sunt în
// settings.go.

const (
	minFactor = 0.5 // limitele corecției de cerere
	maxFactor = 1.5
)

// profitPrice este prețul cu profit maxim, redus pentru concurență.
func profitPrice(r, unitCost, discount float64) float64 {
	return (r + unitCost) / 2 * (1 - discount)
}

// adjustedDemand aplică corecția învățată peste cererea calculată.
func adjustedDemand(maxDemand float64, s PriceState) float64 {
	if s.DemandFactor <= 0 {
		return maxDemand
	}
	return maxDemand * s.DemandFactor
}

// Price întoarce prețul de vânzare pentru un avanpost: cel de profit, ridicat cât
// să nu rămânem fără marfă și niciodată sub cost.
func Price(in PriceInput) int64 {
	maxDemand := adjustedDemand(in.MaxDemand, in.State)
	if maxDemand <= 0 {
		return max(1, int64(math.Ceil(in.R)))
	}
	stock := float64(in.Stock + in.Incoming)
	if in.Capacity > 0 {
		stock = math.Min(stock, float64(in.Capacity))
	}
	price := math.Max(profitPrice(in.R, in.UnitCost, in.State.Discount), in.R*(1-stock/maxDemand))
	return max(1, int64(math.Ceil(math.Max(price, in.UnitCost)*priceFactor)))
}

// Adapt întoarce corecțiile noi după ce am văzut un tick.
func Adapt(s PriceState, seen Observation) PriceState {
	if s.DemandFactor <= 0 {
		s.DemandFactor = 1
	}
	sold := seen.PrevStock + seen.Delivered - seen.Stock
	// Dacă am rămas fără stoc, vânzările nu spun cât era cererea.
	if seen.Stock > 0 && seen.ForecastSales >= 1 && sold >= 0 {
		// Raportul se aplică peste factorul curent, care e deja în prognoză.
		s.DemandFactor *= 1 - learnRate + learnRate*float64(sold)/seen.ForecastSales
		s.DemandFactor = math.Min(maxFactor, math.Max(minFactor, s.DemandFactor))
	}
	switch {
	case !seen.HasRivals:
		s.Discount = 0
	case seen.Stock > 0 && seen.Rating < seen.ZoneAvgRating-0.01:
		s.Discount = math.Min(maxDiscount, s.Discount+discountStep)
	case seen.Rating > seen.ZoneAvgRating+0.01:
		s.Discount = math.Max(0, s.Discount-discountStep)
	}
	return s
}
