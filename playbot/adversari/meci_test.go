package main

import (
	"crypto/sha256"
	"fmt"
	"reflect"
	"testing"
)

func TestBuildWorld(t *testing.T) {
	w := buildWorld(40, 20, mapOptions{})
	if len(w.stores) != 40 || len(w.zones) != 12 || len(w.suppliers) != 7 {
		t.Fatalf("avanposturi %d, zone %d, foraje %d", len(w.stores), len(w.zones), len(w.suppliers))
	}
	member := map[string]int{}
	people := 0
	for _, z := range w.zones {
		people += z.Population
		for _, s := range z.Stores {
			member[s]++
		}
	}
	for _, s := range w.stores {
		if n := member[s.Name]; n < 1 || n > 2 {
			t.Errorf("%s e în %d zone", s.Name, n)
		}
	}
	if people < 5500 || people > 8000 {
		t.Errorf("populație %d", people)
	}
	if _, err := buildMap("x", buildWorld(40, 20, mapOptions{})); err != nil {
		t.Fatal(err)
	}
}

// O sămânță dă mereu aceeași hartă, diferită de cea obișnuită și completă.
func TestSeededMaps(t *testing.T) {
	usual := buildWorld(40, 20, mapOptions{})
	for seed := uint64(1); seed <= 30; seed++ {
		w := buildWorld(40, 20, mapOptions{mapSeed: seed})
		if !reflect.DeepEqual(w, buildWorld(40, 20, mapOptions{mapSeed: seed})) {
			t.Fatalf("sămânța %d nu e reproductibilă", seed)
		}
		if reflect.DeepEqual(w, usual) {
			t.Fatalf("sămânța %d dă harta obișnuită", seed)
		}
		member := map[string]int{}
		for _, z := range w.zones {
			if z.Population <= 0 {
				t.Fatalf("sămânța %d: zonă fără locuitori", seed)
			}
			for _, s := range z.Stores {
				member[s]++
			}
		}
		for _, s := range w.stores {
			if member[s.Name] < 1 || s.ShelfCapacity < 250 {
				t.Fatalf("sămânța %d: %s în %d zone, raft %d", seed, s.Name, member[s.Name], s.ShelfCapacity)
			}
		}
		for _, s := range w.suppliers {
			if s.CapacityPerTick <= 0 {
				t.Fatalf("sămânța %d: foraj fără capacitate", seed)
			}
		}
	}
}

// Suprapunerea cerută pune mai multe avanposturi în două zone, restul hărții rămâne.
func TestZoneOverlap(t *testing.T) {
	members := func(w world) (n int) {
		for _, z := range w.zones {
			n += len(z.Stores)
		}
		return n
	}
	for _, seed := range []uint64{0, 7} {
		plain, all := buildWorld(40, 20, mapOptions{mapSeed: seed}), buildWorld(40, 20, mapOptions{mapSeed: seed, overlap: 1})
		if members(all) != 80 || members(plain) >= 80 || !reflect.DeepEqual(plain.suppliers, all.suppliers) {
			t.Errorf("sămânța %d: %d și %d apartenențe", seed, members(plain), members(all))
		}
	}
}

// Harta obișnuită nu se schimbă când adăugăm arhetipuri: amprentele sunt de dinainte.
func TestUsualMapUnchanged(t *testing.T) {
	for want, o := range map[string]mapOptions{
		"c92e0c6125f1062400932ce02579f5c6a86a10382c4b7813571378d55b739720": {},
		"a30cedd7f092ab817a3c573af1203ca98047674a3dcf1cf6ca8622cca6b6ab44": {mapSeed: 7},
		"90bbb34b19089f38e6c56e4468c1eff00d83c453f73e45e84b48c18a1c8871dc": {overlap: 1},
	} {
		if got := fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf("%v", buildWorld(40, 20, o))))); got != want {
			t.Errorf("%+v: harta s-a schimbat (%s)", o, got)
		}
	}
}

// Fiecare arhetip dă o hartă acceptabilă: fiecare avanpost într-o zonă, fără
// dubluri, populație, rafturi și foraje pozitive, reproductibilă din sămânță.
func TestArchetypes(t *testing.T) {
	seen := map[string]string{}
	for _, a := range archetypes {
		if a.label != "realist" && a.label != "extrem" {
			t.Errorf("%s: etichetă %q", a.name, a.label)
		}
		for _, outposts := range []int{6, 12, 40} {
			for seed := uint64(0); seed <= 20; seed++ {
				o := mapOptions{mapSeed: seed, archetype: a.name}
				w := buildWorld(outposts, 20, o)
				id := fmt.Sprintf("%s, %d avanposturi, sămânța %d", a.name, outposts, seed)
				if !reflect.DeepEqual(w, buildWorld(outposts, 20, o)) {
					t.Fatalf("%s: nu e reproductibilă", id)
				}
				member := map[string]int{}
				for _, z := range w.zones {
					if z.Population <= 0 {
						t.Fatalf("%s: zonă fără locuitori", id)
					}
					in := map[string]bool{}
					for _, s := range z.Stores {
						if in[s] {
							t.Fatalf("%s: %s de două ori în %s", id, s, z.Name)
						}
						in[s] = true
						member[s]++
					}
				}
				names := map[string]bool{}
				for _, s := range w.stores {
					names[s.Name] = true
					if member[s.Name] < 1 || s.ShelfCapacity <= 0 {
						t.Fatalf("%s: %q în %d zone, raft %d", id, s.Name, member[s.Name], s.ShelfCapacity)
					}
				}
				if len(names) != outposts {
					t.Fatalf("%s: %d nume diferite", id, len(names))
				}
				if len(w.suppliers) == 0 {
					t.Fatalf("%s: fără foraje", id)
				}
				for _, s := range w.suppliers {
					if s.CapacityPerTick <= 0 || s.PricePerUnit <= 0 {
						t.Fatalf("%s: foraj %+v", id, s)
					}
				}
				if _, err := buildMap("x", w); err != nil {
					t.Fatal(err)
				}
			}
		}
		key := fmt.Sprint(buildWorld(40, 20, mapOptions{mapSeed: 1, archetype: a.name}))
		if other, ok := seen[key]; ok {
			t.Errorf("%s și %s dau aceeași hartă", a.name, other)
		}
		seen[key] = a.name
	}
}

// Arhetipurile diferă economic în felul pe care îl spun numele lor.
func TestArchetypeEconomics(t *testing.T) {
	type economy struct {
		people, shelves, supply, memberships, monopolies, suppliers int
		spread                                                      float64 // cel mai bun avanpost față de medie
	}
	measure := func(name string) (e economy) {
		w := buildWorld(40, 20, mapOptions{mapSeed: 3, archetype: name})
		quality := map[string]float64{}
		for _, z := range w.zones {
			e.people += z.Population
			e.memberships += len(z.Stores)
			if len(z.Stores) == 1 {
				e.monopolies++
			}
			for _, s := range z.Stores {
				quality[s] += float64(z.Population) / float64(len(z.Stores))
			}
		}
		sum, best := 0.0, 0.0
		for _, s := range w.stores {
			e.shelves += s.ShelfCapacity / len(w.stores)
			sum, best = sum+quality[s.Name], max(best, quality[s.Name])
		}
		e.spread = best * float64(len(w.stores)) / sum
		for _, s := range w.suppliers {
			e.supply += s.CapacityPerTick
		}
		e.suppliers = len(w.suppliers)
		return e
	}
	base := measure("echilibrat")
	check := func(name string, ok func(economy) bool) {
		if e := measure(name); !ok(e) {
			t.Errorf("%s: %+v (echilibrat %+v)", name, e, base)
		}
	}
	check("metropola", func(e economy) bool { return e.spread > 1.6 })
	check("saracie-de-premium", func(e economy) bool { return e.spread > 2.2 })
	check("inegal", func(e economy) bool { return e.spread > 2 })
	check("insule", func(e economy) bool { return e.monopolies >= 15 })
	check("gatuire", func(e economy) bool { return e.people > base.people && e.supply < base.supply*3/4 })
	check("rafturi-mici", func(e economy) bool { return e.people > base.people && e.shelves < base.shelves*2/3 })
	check("pustiu", func(e economy) bool { return e.people < base.people/2 && e.shelves > 2*base.shelves })
	check("coridor", func(e economy) bool { return e.memberships > 48 && e.memberships < 60 })
	check("retea", func(e economy) bool { return e.memberships >= 90 })
	check("foraje-fragmentate", func(e economy) bool { return e.suppliers == 20 })
	cheap := buildWorld(40, 20, mapOptions{mapSeed: 3, archetype: "foraj-scump"}).suppliers
	if cheap[0].PricePerUnit*2 > cheap[1].PricePerUnit || cheap[0].CapacityPerTick*3 > cheap[1].CapacityPerTick {
		t.Errorf("foraj-scump: %+v", cheap)
	}
}
