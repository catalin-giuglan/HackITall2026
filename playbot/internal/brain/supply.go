package brain

import "github.com/hackathon/playbot/internal/client"

// Omul 2. Vezi PLAN_MODULE.md, secțiunea 4.

// PlanContracts întoarce contractele de semnat în acest tick.
//
// Teste de trecut (rezervă și stoc tampon zero):
//   - fără stoc, vânzări 54, foraj de 18 liber, d = 20 -> un contract de 54 (cost 19.440)
//   - există deja 54/tick care mai ține 10 tick-uri    -> nimic
//   - același contract se termină la tick-ul următor   -> înlocuitor
//   - cash 5.000                                       -> cantitate 13
//   - mai sunt 2 tick-uri                              -> nimic
func PlanContracts(in SupplyInput) []client.ContractRequest {
	// TODO: d = min(MaxDuration, TicksLeft); dacă d < 3, nu mai cumpăra
	// TODO: acoperit = cantitatea contractelor cu endTick >= Tick + 2
	// TODO: lipsă = ExpectedSales + corecție de stoc tampon − acoperit, cel mult Capacity
	// TODO: foraje de la cel mai ieftin, cât au liber; +1 la ofertă doar dacă toate sunt pline
	// TODO: cost = ofertă × cantitate × d; micșorează cantitatea dacă depășește cash − rezervă
	return nil
}
