// Arhetipuri de hartă: economii de test diferite între ele prin populație, rafturi,
// foraje și apartenența la zone, nu prin coordonate. Se cer cu --arhetip; fără el
// harta rămâne cea din buildWorld. Serverul nu are hazarduri sau perturbări în
// formatul de hartă, deci nu există nici aici.
package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"strings"
)

// archetype descrie o economie. oameni și capacitate sunt implicitele ei (locuitori
// de echipă; capacitatea forajelor față de populație).
type archetype struct {
	name, label, text string
	people            int
	capacity          float64
	build             func(d *draft)
}

// „realist” = credem că o hartă de concurs poate arăta așa; „extrem” = test de
// rezistență. Sunt aprecierile noastre, față de generatorul implicit al serverului
// (config/generation.json: 335 de locuitori de echipă, 7 foraje, 21% din avanposturi
// în două zone).
var archetypes = []archetype{
	{"echilibrat", "realist", "zone egale de câte 4, fără suprapunere", 335, 1.875, balanced},
	{"metropola", "realist", "3 zone centrale uriașe, restul periferie săracă", 335, 1.875, metropolis},
	{"saracie-de-premium", "realist", "doar un avanpost din zece e superior", 335, 1.875, scarcePremium},
	{"coridor", "realist", "zone în lanț; avanpostul de capăt e comun cu zona următoare", 335, 1.875, corridor},
	{"insule", "extrem", "zone izolate cu 1–2 avanposturi: monopoluri locale", 335, 1.875, islands},
	{"gatuire", "extrem", "cerere mare, foraje puține (0,9 din populație)", 450, 0.9, bottleneck},
	{"inegal", "extrem", "profitabilitate foarte diferită între zone (1 la 10)", 335, 1.875, unequal},
	{"rafturi-mici", "extrem", "cerere mare, rafturi de 120–200", 500, 1.875, smallShelves},
	{"pustiu", "extrem", "rafturi mari (800–1200), cerere mică", 150, 1.875, desert},
	{"foraje-fragmentate", "extrem", "20 de foraje mici", 335, 1.875, fragmented},
	{"foraj-scump", "extrem", "forajul ieftin e minuscul, cele scumpe au loc destul", 335, 1.875, costlySupply},
	{"retea", "extrem", "multe zone mici; fiecare avanpost în 2–3 zone", 335, 1.875, network},
}

func archetypeNames() []string {
	names := make([]string, len(archetypes))
	for i, a := range archetypes {
		names[i] = a.name
	}
	return names
}

func findArchetype(name string) (archetype, error) {
	for _, a := range archetypes {
		if a.name == name {
			return a, nil
		}
	}
	return archetype{}, fmt.Errorf("arhetip necunoscut %q (%s)", name, strings.Join(archetypeNames(), ", "))
}

// draftZone este o zonă înainte de împărțirea populației: greutatea ei și
// avanposturile, după număr.
type draftZone struct {
	weight  float64
	members []int
}

type draftSupplier struct {
	price int
	share float64 // parte din capacitatea totală
}

// draft este harta unui arhetip în valori relative.
type draft struct {
	n         int
	random    *rand.Rand
	zones     []draftZone
	shelves   []int
	suppliers []draftSupplier
}

// jitter întoarce value ± spread (parte din valoare).
func (d *draft) jitter(value, spread float64) float64 {
	return value * (1 - spread + 2*spread*d.random.Float64())
}

func (d *draft) shelf(i int, size float64) {
	d.shelves[i] = max(50, int(math.Round(d.jitter(size, 0.1)/10))*10)
}

func (d *draft) allShelves(low, high int) {
	for i := range d.n {
		d.shelves[i] = low + d.random.IntN(high-low+1)
	}
}

// zone adaugă o zonă cu avanposturile [from, to), tăiate la câte există.
func (d *draft) zone(weight float64, from, to int) {
	var members []int
	for i := from; i < min(to, d.n); i++ {
		members = append(members, i)
	}
	if len(members) > 0 {
		d.zones = append(d.zones, draftZone{weight, members})
	}
}

// join pune avanpostul și în zona z, dacă nu e deja.
func (d *draft) join(z, i int) {
	for _, m := range d.zones[z].members {
		if m == i {
			return
		}
	}
	d.zones[z].members = append(d.zones[z].members, i)
}

// usualZones este topologia obișnuită: zone de câte 4, unul din cinci în două.
func (d *draft) usualZones() {
	for from := 0; from < d.n; from += 4 {
		size := min(4, d.n-from)
		d.zone(float64(size)*d.jitter(1, 0.3), from, from+4)
	}
	if len(d.zones) > 1 {
		for i := 0; i < d.n; i += 5 {
			d.join((i/4+1)%len(d.zones), i)
		}
	}
}

func (d *draft) usualSuppliers() {
	for _, p := range []int{18, 19, 22, 23, 23, 23, 24} {
		price := p + d.random.IntN(3) - 1
		d.suppliers = append(d.suppliers, draftSupplier{price, float64(price)})
	}
}

func balanced(d *draft) {
	for from := 0; from < d.n; from += 4 {
		d.zone(float64(min(4, d.n-from))*d.jitter(1, 0.08), from, from+4)
	}
	d.allShelves(330, 370)
	d.usualSuppliers()
}

func metropolis(d *draft) {
	size := max(1, d.n/10) // avanposturi într-o zonă centrală
	central := min(3, d.n/size)
	for z := range central {
		d.zone(d.jitter(20, 0.1), z*size, (z+1)*size)
	}
	rest := d.n - central*size
	for from := central * size; from < d.n; from += 4 {
		d.zone(40*float64(min(4, d.n-from))/float64(rest)*d.jitter(1, 0.2), from, from+4)
	}
	// Câte un avanpost central e și în zona centrală vecină.
	for z := range central {
		if central > 1 {
			d.join((z+1)%central, z*size)
		}
	}
	for i := range d.n {
		if i < central*size {
			d.shelf(i, 600)
		} else {
			d.shelf(i, 280)
		}
	}
	d.usualSuppliers()
}

func scarcePremium(d *draft) {
	premium := max(1, d.n/10)
	for i := range premium {
		d.zone(d.jitter(3, 0.1), i, i+1)
		d.shelf(i, 600)
	}
	for from := premium; from < d.n; from += 4 {
		d.zone(float64(min(4, d.n-from))*d.jitter(0.8, 0.1), from, from+4)
	}
	for i := premium; i < d.n; i++ {
		d.shelf(i, 310)
	}
	d.usualSuppliers()
}

func corridor(d *draft) {
	for from := 0; from < d.n; from += 3 {
		d.zone(d.jitter(1, 0.35), from, from+4)
	}
	d.allShelves(300, 440)
	d.usualSuppliers()
}

func islands(d *draft) {
	for from, k := 0, 0; from < d.n; k++ {
		size := 1
		if k%3 == 2 {
			size = 2
		}
		d.zone(float64(min(size, d.n-from))*d.jitter(1, 0.4), from, from+size)
		from += size
	}
	d.allShelves(390, 490)
	d.usualSuppliers()
}

func bottleneck(d *draft) {
	d.usualZones()
	d.allShelves(400, 500)
	d.usualSuppliers()
}

func unequal(d *draft) {
	zones := (d.n + 3) / 4
	weights := make([]float64, zones)
	for z := range zones {
		weights[z] = math.Pow(10, float64(z)/float64(max(1, zones-1)))
	}
	for z := range zones {
		from := z * 4
		d.zone(weights[z]*float64(min(4, d.n-from))*d.jitter(1, 0.1), from, from+4)
		for i := from; i < min(from+4, d.n); i++ {
			d.shelf(i, 200+400*(weights[z]-1)/9)
		}
	}
	d.usualSuppliers()
}

func smallShelves(d *draft) {
	d.usualZones()
	d.allShelves(120, 200)
	d.usualSuppliers()
}

func desert(d *draft) {
	d.usualZones()
	d.allShelves(800, 1200)
	d.usualSuppliers()
}

func fragmented(d *draft) {
	d.usualZones()
	d.allShelves(300, 440)
	for range 20 {
		d.suppliers = append(d.suppliers, draftSupplier{18 + d.random.IntN(9), d.jitter(1, 0.3)})
	}
}

func costlySupply(d *draft) {
	d.usualZones()
	d.allShelves(300, 440)
	d.suppliers = append(d.suppliers, draftSupplier{13 + d.random.IntN(3), 0.06})
	for range 4 {
		d.suppliers = append(d.suppliers, draftSupplier{30 + d.random.IntN(7), 0.235})
	}
}

func network(d *draft) {
	zones := max(1, d.n*3/4)
	for range zones {
		d.zones = append(d.zones, draftZone{weight: d.jitter(1, 0.4)})
	}
	for i := range d.n {
		d.join(i%zones, i)
		d.join((i+1+d.random.IntN(max(1, zones-1)))%zones, i)
		if i%2 == 0 {
			d.join(d.random.IntN(zones), i)
		}
	}
	d.allShelves(300, 440)
	d.usualSuppliers()
}

// buildArchetype construiește harta unui arhetip. Aceeași sămânță dă mereu aceeași
// hartă; --populatie și --capacitate înlocuiesc implicitele arhetipului.
func buildArchetype(a archetype, outposts, teams int, o mapOptions) world {
	people, capacity := a.people, a.capacity
	if o.population > 0 {
		people = o.population
	}
	if o.capacity > 0 {
		capacity = o.capacity
	}
	d := &draft{n: outposts, random: rand.New(rand.NewPCG(o.mapSeed, 0xa7c8)), shelves: make([]int, outposts)}
	a.build(d)

	// Numele nu trebuie să trădeze rolul: care avanpost e care se trage din sămânță.
	place := d.random.Perm(outposts)
	var w world
	w.stores = make([]mapStore, outposts)
	for i := range outposts {
		w.stores[place[i]] = mapStore{fmt.Sprintf("Avanpost %02d", place[i]+1), d.shelves[i]}
	}
	weights := 0.0
	for _, z := range d.zones {
		if len(z.members) > 0 {
			weights += z.weight
		}
	}
	total := 0
	for _, z := range d.zones {
		if len(z.members) == 0 {
			continue
		}
		zone := mapZone{Name: fmt.Sprintf("Zona %02d", len(w.zones)+1),
			Population: max(1, int(math.Round(float64(people*teams)*z.weight/weights)))}
		for _, i := range z.members {
			zone.Stores = append(zone.Stores, w.stores[place[i]].Name)
		}
		total += zone.Population
		w.zones = append(w.zones, zone)
	}
	shares := 0.0
	for _, s := range d.suppliers {
		shares += s.share
	}
	for i, s := range d.suppliers {
		w.suppliers = append(w.suppliers, mapSupplier{
			Name: fmt.Sprintf("Foraj %d", i+1), ProductCategory: "PRODUCE", QualityTier: "STANDARD",
			PricePerUnit: s.price, CapacityPerTick: max(1, int(float64(total)*capacity*s.share/shares)),
		})
	}
	return w
}
