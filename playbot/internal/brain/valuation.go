package brain

import (
	"math"
	"slices"
	"strings"
)

// Estimarea profitului unui avanpost, înainte să îl cumpărăm. Parte comună;
// DecideBid va folosi rezultatul. Aici nu se ia nicio decizie de licitație.
//
// În mod normal zonele tuturor avanposturilor vin din GET /game/state. Dacă
// lipsesc (server mai vechi, fără geometrie), zonele unui avanpost se află abia
// când acesta e scos la licitație.
//
// Ipoteze: reputații egale, o singură marfă, cumpărată toată de la cel mai
// ieftin foraj, fără pauze de aprovizionare.

// Level spune pe ce informații se bazează o estimare.
type Level int

const (
	LevelZones    Level = iota + 1 // știm zonele avanpostului
	LevelCapacity                  // știm doar capacitatea raftului
	LevelNone                      // nu avem pe ce ne baza: îl considerăm mediu
)

func (l Level) String() string {
	switch l {
	case LevelZones:
		return "zone"
	case LevelCapacity:
		return "raft"
	default:
		return "nimic"
	}
}

// Valori de pornire pentru ce nu putem ști pe o hartă nouă.
const (
	priorZonesPerStore = 1.2 // câte zone deservește un avanpost
	priorWeight        = 4.0 // cântărește cât atâtea avanposturi observate
	capacityFactorMin  = 0.8 // cât poate muta raftul estimarea fără zone
	capacityFactorMax  = 1.2
)

// ValuationParams sunt valorile pe care nu le putem citi de la server.
type ValuationParams struct {
	ContractDuration int // d, pentru costul pe unitate livrată (minim 2)
	PlayingTicks     int // lungimea meciului
}

// Estimate este evaluarea unui avanpost.
type Estimate struct {
	Name          string
	Level         Level
	Zones         []string
	Capacity      int
	MaxDemand     float64 // M
	Price         float64 // prețul care maximizează profitul pe tick
	Sales         float64 // unități pe tick
	ProfitPerTick float64
	Value         float64 // profit pe tot meciul
	Quality       float64 // profit pe tick / al unui avanpost mediu; 1 = mediu
	ContractCost  float64 // cât costă un contract care acoperă vânzările
}

// costs sunt cifrele de piață comune tuturor avanposturilor.
type costs struct {
	r        float64 // prețul la care cererea e zero
	cheapest float64 // cel mai mic preț de foraj
	unit     float64 // cost pe unitate livrată
	duration float64
}

func marketCosts(m *MapModel, p ValuationParams) (costs, bool) {
	c := costs{r: ReservationPrice(m.Suppliers), duration: float64(max(p.ContractDuration, 2))}
	if c.r <= 0 {
		return c, false
	}
	c.cheapest = float64(m.Suppliers[0].PricePerUnit)
	for _, s := range m.Suppliers {
		c.cheapest = math.Min(c.cheapest, float64(s.PricePerUnit))
	}
	c.unit = c.cheapest * c.duration / (c.duration - 1) // primul tick nu livrează
	return c, true
}

// bestSale întoarce prețul cu profit maxim pe tick, vânzările și profitul.
// Nu coborâm sub prețul la care cererea umple raftul. capacity 0 = necunoscută.
func bestSale(c costs, maxDemand, capacity float64) (price, sales, profit float64) {
	if maxDemand <= 0 {
		return 0, 0, 0
	}
	if capacity <= 0 {
		capacity = math.Inf(1)
	}
	price = math.Max((c.r+c.unit)/2, c.r*(1-capacity/maxDemand))
	sales = math.Min(DemandAt(price, c.r, maxDemand), capacity)
	return price, sales, sales * (price - c.unit)
}

// expectedBuyers estimează câte avanposturi vor avea proprietar.
func expectedBuyers(m *MapModel) float64 {
	total := len(m.Outposts)
	if slots := m.Teams * m.Settings.MaxStoresPerTeam; slots > 0 && slots < total {
		return float64(slots)
	}
	return float64(total)
}

// averageCapacity este media rafturilor cunoscute; 0 dacă nu știm niciunul.
func averageCapacity(m *MapModel) float64 {
	var sum, n float64
	for _, o := range m.Outposts {
		if o.Capacity > 0 {
			sum += float64(o.Capacity)
			n++
		}
	}
	if n == 0 {
		return 0
	}
	return sum / n
}

// zonesPerStore estimează câte zone deservește un avanpost: o valoare de
// pornire, corectată cu ce vedem pe parcursul licitației.
func zonesPerStore(m *MapModel) float64 {
	sum, n := priorZonesPerStore*priorWeight, priorWeight
	for _, o := range m.Outposts {
		if len(o.Zones) > 0 || o.membershipKnown {
			sum += float64(len(o.Zones))
			n++
		}
	}
	return sum / n
}

// zoneChance este șansa ca un avanpost cu zone necunoscute să fie într-o zonă în
// care se află deja cel evaluat. Presupunem avanposturile repartizate uniform:
// o zonă are în medie total × zone-pe-avanpost / număr-de-zone, din care unul
// este cel evaluat.
func zoneChance(m *MapModel) float64 {
	total := float64(len(m.Outposts))
	if total <= 1 || len(m.Population) == 0 {
		return 0
	}
	inZone := total * math.Min(1, zonesPerStore(m)/float64(len(m.Population)))
	return math.Max(0, inZone-1) / (total - 1)
}

// averageDemand este M pentru un avanpost obișnuit, calculat la fel ca pentru
// unul real: zone de mărime medie, împărțite cu ceilalți cumpărători. Nu are
// nevoie de apartenență.
func averageDemand(m *MapModel) float64 {
	buyers := expectedBuyers(m)
	if buyers <= 0 || len(m.Population) == 0 {
		return 0
	}
	var population float64
	for _, p := range m.Population {
		population += float64(p)
	}
	zones := zonesPerStore(m)
	others := (buyers - 1) * zoneChance(m)
	return zones * (population / float64(len(m.Population))) / (1 + others) * demandPerCustomer
}

// ownedShare estimează ce parte din celelalte avanposturi nevândute își vor
// găsi cumpărător, dacă unul dintre locurile libere îl ocupă cel evaluat.
func ownedShare(m *MapModel) float64 {
	slots := m.Teams * m.Settings.MaxStoresPerTeam
	unsold := 0
	for _, o := range m.Outposts {
		if o.Owner != "" {
			slots--
		} else if !o.Auctioned {
			unsold++
		}
	}
	if unsold <= 1 {
		return 0
	}
	return math.Min(1, math.Max(0, float64(slots-1)/float64(unsold-1)))
}

// expectedOthers estimează cu câte avanposturi cumpărate împărțim o zonă. Unul
// vândut contează întreg, unul nevândut cu șansa să fie cumpărat; dacă nu-i
// știm zonele, și cu șansa să fie în zona respectivă.
func expectedOthers(m *MapModel, zone, self string, share float64, exclude ...string) float64 {
	chance := zoneChance(m)
	var others float64
	for name, o := range m.Outposts {
		if name == self || slices.Contains(exclude, name) {
			continue
		}
		weight := share
		if o.Owner != "" {
			weight = 1
		} else if o.Auctioned {
			weight = 0
		}
		switch {
		case len(o.Zones) == 0 && !o.membershipKnown:
			others += weight * chance
		case slices.Contains(o.Zones, zone):
			others += weight
		}
	}
	return others
}

// demandByZones calculează M din zonele avanpostului, dacă le știm.
func demandByZones(m *MapModel, o *Outpost) (demand float64, ok bool) {
	if o.membershipKnown && len(o.Zones) == 0 {
		return 0, true
	}
	share := ownedShare(m)
	for _, z := range o.Zones {
		population, found := m.Population[z]
		if !found {
			continue
		}
		ok = true
		demand += float64(population) / (1 + expectedOthers(m, z, o.Name, share)) * demandPerCustomer
	}
	return demand, ok
}

// estimateSecondMarginalValue keeps expected rivals fixed. In shared zones,
// the candidate adds a competitor for the first store, even if a rival might
// have bought it otherwise.
func estimateSecondMarginalValue(m *MapModel, first, candidate *Outpost, p ValuationParams) (float64, bool) {
	if p.PlayingTicks <= 0 || first == nil || candidate == nil || first == candidate ||
		first.Capacity <= 0 || candidate.Capacity <= 0 || len(first.Zones) == 0 || len(candidate.Zones) == 0 {
		return 0, false
	}
	c, ok := marketCosts(m, p)
	if !ok {
		return 0, false
	}
	share := ownedShare(m)
	var firstBefore, firstAfter, secondDemand float64
	for _, z := range first.Zones {
		population, found := m.Population[z]
		if !found {
			return 0, false
		}
		buyers := float64(population) * demandPerCustomer
		stores := 1 + expectedOthers(m, z, first.Name, share, candidate.Name)
		firstBefore += buyers / stores
		if slices.Contains(candidate.Zones, z) {
			stores++
		}
		firstAfter += buyers / stores
	}
	for _, z := range candidate.Zones {
		population, found := m.Population[z]
		if !found {
			return 0, false
		}
		stores := 1 + expectedOthers(m, z, candidate.Name, share, first.Name)
		if slices.Contains(first.Zones, z) {
			stores++
		}
		secondDemand += float64(population) * demandPerCustomer / stores
	}
	_, _, before := bestSale(c, firstBefore, float64(first.Capacity))
	_, _, after := bestSale(c, firstAfter, float64(first.Capacity))
	_, _, second := bestSale(c, secondDemand, float64(candidate.Capacity))
	return max(0, second-(before-after)) * float64(p.PlayingTicks-1), true
}

// EstimateOutpost evaluează un avanpost. Întoarce mereu un rezultat: când lipsesc
// date, coboară un nivel (Level) și, în ultimă instanță, îl consideră mediu.
func EstimateOutpost(m *MapModel, name string, p ValuationParams) Estimate {
	e := Estimate{Name: name, Level: LevelNone, Quality: 1}
	o := m.Outposts[name]
	if o == nil {
		return e
	}
	e.Zones, e.Capacity = o.Zones, o.Capacity
	c, ok := marketCosts(m, p)
	if !ok {
		return e
	}

	average, averageShelf := averageDemand(m), averageCapacity(m)
	if demand, ok := demandByZones(m, o); ok {
		e.Level, e.MaxDemand = LevelZones, demand
	} else if o.Capacity > 0 && average > 0 {
		factor := float64(o.Capacity) / averageShelf
		e.Level = LevelCapacity
		e.MaxDemand = average * math.Min(capacityFactorMax, math.Max(capacityFactorMin, factor))
	} else {
		return e
	}

	e.Price, e.Sales, e.ProfitPerTick = bestSale(c, e.MaxDemand, float64(o.Capacity))
	e.Value = e.ProfitPerTick * float64(max(p.PlayingTicks-1, 0))
	e.ContractCost = math.Ceil(e.Sales) * c.cheapest * c.duration
	if _, _, reference := bestSale(c, average, averageShelf); reference > 0 {
		e.Quality = e.ProfitPerTick / reference
	}
	return e
}

// EstimateAll evaluează toate avanposturile, cele mai profitabile primele.
func EstimateAll(m *MapModel, p ValuationParams) []Estimate {
	all := make([]Estimate, 0, len(m.Outposts))
	for name := range m.Outposts {
		all = append(all, EstimateOutpost(m, name, p))
	}
	slices.SortFunc(all, func(a, b Estimate) int {
		if a.ProfitPerTick != b.ProfitPerTick {
			if a.ProfitPerTick > b.ProfitPerTick {
				return -1
			}
			return 1
		}
		return strings.Compare(a.Name, b.Name)
	})
	return all
}
