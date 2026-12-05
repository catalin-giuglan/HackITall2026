package main

import (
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
