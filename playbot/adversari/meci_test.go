package main

import "testing"

func TestBuildWorld(t *testing.T) {
	w := buildWorld(40, 20)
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
	if _, err := buildMap("x", 40, 20); err != nil {
		t.Fatal(err)
	}
}
