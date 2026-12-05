package brain

import (
	"cmp"
	"math"
	"slices"

	"github.com/hackathon/playbot/internal/client"
)

// Omul 2. Vezi PLAN_MODULE.md, secțiunea 4.

// Se pot schimba la pornire cu --param (params.go).
var (
	minContractTicks int64 = 3   // sub atât contractul abia dacă livrează
	topUpShare             = 0.1 // nu semnăm completări mai mici de 10% din vânzări
	shortContract    int64 = 5   // cât scurtăm contractele când banii nu ajung

	maxPremium        int64 = 6  // cât oferim cel mult peste prețul de listă
	premiumDecayTicks int64 = 40 // după atâtea tick-uri fără blocaj, coborâm cu 1
)

// QueuePremiums ține minte la ce foraje au rămas contracte în coadă. Serverul
// servește coada după prețul oferit, descrescător, iar la preț egal pe cel venit
// mai devreme: dacă retrimitem la același preț, rămânem mereu ultimii.
type QueuePremiums struct {
	extra   map[int64]int64 // foraj -> peste prețul de listă
	changed map[int64]int64 // foraj -> tick-ul ultimei schimbări
	counted map[int64]bool  // contracte deja luate în calcul
}

// Observe primește contractele noastre și întoarce adaosul pentru fiecare foraj.
// Un contract trimis într-un tick anterior și încă în coadă a pierdut un rând.
func (q *QueuePremiums) Observe(tick int64, contracts []client.ContractState) map[int64]int64 {
	if q.extra == nil {
		q.extra, q.changed, q.counted = make(map[int64]int64), make(map[int64]int64), make(map[int64]bool)
	}
	raised := make(map[int64]bool) // cel mult o urcare pe foraj într-un tick
	for _, c := range contracts {
		if c.Status != "QUEUED" || tick <= c.EndTick-int64(c.DurationTicks) || q.counted[c.ContractId] {
			continue
		}
		q.counted[c.ContractId] = true
		if !raised[c.SupplierId] {
			raised[c.SupplierId] = true
			q.extra[c.SupplierId] = min(maxPremium, q.extra[c.SupplierId]+1)
			q.changed[c.SupplierId] = tick
		}
	}
	for id, extra := range q.extra {
		if extra > 0 && tick-q.changed[id] >= premiumDecayTicks {
			q.extra[id], q.changed[id] = extra-1, tick
		}
	}
	return q.extra
}

// PlanContracts întoarce contractele de semnat în acest tick.
//
// Un contract semnat după tick-ul t livrează în t+2 .. t+d.
func PlanContracts(in SupplyInput) []client.ContractRequest {
	d := int64(in.MaxDuration)
	d = min(d, in.TicksLeft)
	minimum := minContractTicks
	if in.MaxDuration == 2 {
		minimum = 2 // un contract activat imediat mai poate livra o dată
	}
	if d < minimum {
		return nil
	}

	// Alegem după prețul pe care chiar îl oferim; la egalitate, forajul unde
	// n-am avut blocaje.
	offer := func(s client.Supplier) int64 { return s.PricePerUnit + in.Premiums[s.Id] }
	suppliers := slices.Clone(in.Suppliers)
	slices.SortStableFunc(suppliers, func(a, b client.Supplier) int {
		return cmp.Or(cmp.Compare(offer(a), offer(b)), cmp.Compare(in.Premiums[a.Id], in.Premiums[b.Id]))
	})
	free := make(map[int64]int, len(suppliers))
	for _, s := range suppliers {
		free[s.Id] = max(0, s.CapacityPerTick-s.UsedCapacity)
	}

	cash := in.Cash
	// Dacă banii nu ajung pentru tot ce lipsește, semnăm contracte mai scurte:
	// costă puțin mai mult pe unitate, dar umplem toate rafturile și banii se
	// întorc mai repede din vânzări.
	var perTick int64
	for _, store := range in.Stores {
		if len(suppliers) > 0 {
			perTick += int64(missing(store, in.Tick, d)) * offer(suppliers[0])
		}
	}
	if perTick > 0 && cash < perTick*d {
		d = max(min(shortContract, d), cash/perTick)
	}
	var requests []client.ContractRequest
	order := func(s client.Supplier, store int64, price int64, quantity int) int {
		if price <= 0 {
			return 0
		}
		quantity = int(min(int64(quantity), cash/(price*d)))
		if quantity <= 0 {
			return 0
		}
		cash -= price * int64(quantity) * d
		requests = append(requests, client.ContractRequest{
			SupplierId: s.Id, StoreId: store, QuantityPerTick: quantity,
			OfferedPrice: price, DurationTicks: int(d),
		})
		return quantity
	}

	for _, store := range in.Stores {
		quantity := missing(store, in.Tick, d)
		if quantity <= 0 || len(suppliers) == 0 {
			continue
		}

		bought := false
		for _, s := range suppliers {
			if quantity <= 0 {
				break
			}
			got := order(s, store.ID, offer(s), min(quantity, free[s.Id]))
			if got > 0 {
				free[s.Id] -= got
				quantity -= got
				bought = true
			}
		}
		// Toate forajele pline: stăm la coadă la cel mai ieftin, cu +1 ca să
		// avem prioritate când se eliberează loc.
		if !bought && quantity > 0 && allFull(suppliers, free) {
			s := suppliers[0]
			order(s, store.ID, offer(s)+1, min(quantity, s.CapacityPerTick))
		}
	}
	return requests
}

// missing întoarce câte unități pe tick mai trebuie comandate pentru un avanpost.
func missing(store StoreSupply, tick, duration int64) int {
	if store.ExpectedSales <= 0 {
		return 0
	}
	// Un contract care mai livrează o singură dată nu contează: semnăm
	// înlocuitorul acum, ca să nu rămână o pauză.
	covered := 0
	for _, c := range store.Contracts {
		if (c.Status == "ACTIVE" || c.Status == "QUEUED") && c.EndTick >= tick+2 {
			covered += c.QuantityPerTick
		}
	}
	sales := store.ExpectedSales
	if store.Capacity > 0 {
		sales = math.Min(sales, float64(store.Capacity))
	}
	// Stocul peste un tick de vânzări îl consumăm pe durata contractului.
	excess := math.Max(0, float64(store.Stock)-sales)
	want := sales - float64(covered) - excess/float64(duration)
	if want < math.Max(1, topUpShare*sales) {
		return 0
	}
	return int(math.Round(want))
}

func allFull(suppliers []client.Supplier, free map[int64]int) bool {
	for _, s := range suppliers {
		if free[s.Id] > 0 {
			return false
		}
	}
	return true
}
