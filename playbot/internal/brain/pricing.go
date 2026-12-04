package brain

// Omul 1. Vezi PLAN_MODULE.md, secțiunea 3.

// Price întoarce prețul de vânzare pentru un avanpost.
//
// Teste de trecut (R = 65,57, c = 18,95, M = 150, a = 0):
// stoc 80 -> 43; stoc 30 -> 53; stoc 0 -> 66.
func Price(in PriceInput) int64 {
	// TODO: S = min(Stock + Incoming, Capacity)
	// TODO: M = MaxDemand × DemandFactor; dacă M <= 0, întoarce R rotunjit în sus
	// TODO: Pprofit = (R + UnitCost) / 2 × (1 − Discount)
	// TODO: Pstoc = R × (1 − S / M)
	// TODO: întoarce max(Pprofit, Pstoc, UnitCost), rotunjit în sus
	return 0
}

// Adapt întoarce corecțiile noi după ce am văzut un tick.
func Adapt(s PriceState, seen Observation) PriceState {
	// TODO: vândut = PrevStock + Delivered − Stock
	// TODO: dacă nu am rămas fără stoc: α = 0,8·α + 0,2·vândut/prognozat, între 0,5 și 1,5
	// TODO: fără rivali: a = 0; altfel a ± 0,01 după reputație, între 0 și 0,15
	return s
}
