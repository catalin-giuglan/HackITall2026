package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/hackathon/playbot/internal/brain"
)

func TestFieldFillsTheMatch(t *testing.T) {
	c, specs, o, err := parseRun([]string{"--profil", "standard", "--mediu", "toate", "--variante", "v1,curent"})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(o.fields, tuningFields) || o.mapsGiven || len(specs) != 2 {
		t.Fatalf("%v %v %v", o.fields, o.mapsGiven, specs)
	}
	// Rivali pe mediu: restul până la 19 sunt adversari de test.
	for name, rivals := range map[string]int{"slab": 0, "v1": 19, "amestec": 12, "puternic": 7, "necunoscut": 12} {
		f, err := findField(name)
		if err != nil {
			t.Fatal(err)
		}
		got := f.apply(c, false)
		if len(got.Rivals) != rivals || got.Mode != "separat" || got.Copies != 1 || got.Field != name {
			t.Errorf("%s: %d rivali, mod %s", name, len(got.Rivals), got.Mode)
		}
		// Fiecare variantă joacă singură, în aceleași condiții.
		all := plans(got, 2)
		if len(all) != 2*got.Matches || len(all[0].Slots) != 1 || all[0].Pair != all[1].Pair || all[0].MapSeed != all[1].MapSeed {
			t.Errorf("%s: meciuri %+v", name, all[:2])
		}
	}
}

func TestFieldKeepsHeldOutMapsApart(t *testing.T) {
	c, _ := profileConfig("standard")
	unknown, _ := findField("necunoscut")
	if got := unknown.apply(c, false).MapSeeds; !slices.Equal(got, []uint64{101, 102, 103}) {
		t.Errorf("hărți: %v", got)
	}
	if got := unknown.apply(c, true).MapSeeds; !slices.Equal(got, c.MapSeeds) {
		t.Errorf("--harti trebuie respectat: %v", got)
	}
	if slices.Contains(tuningFields, "necunoscut") {
		t.Error("mediul ținut deoparte nu intră în \"toate\"")
	}
	// Mediile au rivali diferiți, deci amprente diferite în istoric.
	mixed, _ := findField("amestec")
	if scenario(mixed.apply(c, true), "x") == scenario(unknown.apply(c, true), "x") {
		t.Error("amprente egale")
	}
	// Într-un meci mic intră doar primii rivali.
	c.Teams = 6
	if got := mixed.apply(c, false); len(got.Rivals) != 5 {
		t.Errorf("rivali: %d", len(got.Rivals))
	}
}

// Un parametru scris greșit într-un stil s-ar vedea abia în meci.
func TestRivalParametersAreValid(t *testing.T) {
	known := brain.AuctionParamNames()
	for _, f := range fields {
		for _, g := range f.rivals {
			_, extra, _ := strings.Cut(g.spec, ":")
			args := strings.Fields(extra)
			for i := 0; i < len(args); i += 2 {
				name, _, ok := strings.Cut(args[i+1], "=")
				if args[i] != "--param" || !ok || !slices.Contains(known, name) {
					t.Errorf("%s: %q", f.name, g.spec)
				}
			}
		}
	}
}

// Un profil de adversar scris greșit s-ar vedea abia în meci.
func TestFieldOpponentsExist(t *testing.T) {
	for _, f := range fields {
		for _, name := range f.opponents {
			if _, err := os.Stat(filepath.Join("..", "adversari", "profiles", "puternici", name+".json")); err != nil {
				t.Errorf("%s: %v", f.name, err)
			}
		}
	}
}

func TestParseFields(t *testing.T) {
	for _, bad := range []string{"altceva", "v1,v1", "toate,slab"} {
		if _, err := parseFields(bad); err == nil {
			t.Errorf("%q trebuia respins", bad)
		}
	}
	if got, err := parseFields(""); err != nil || got != nil {
		t.Errorf("%v %v", got, err)
	}
}

func TestOverallVerdict(t *testing.T) {
	for _, c := range []struct {
		verdicts []string
		want     string
	}{
		{[]string{verdictBetter, verdictBetter, verdictUnclear}, "DE PĂSTRAT"},
		{[]string{verdictBetter, verdictBetter, verdictWorse}, "DE RESPINS"},
		{[]string{verdictBetter, verdictUnclear, verdictUnclear}, "NECLAR"},
		{[]string{verdictRejects}, "DE RESPINS"},
	} {
		if got := overall(c.verdicts); !strings.HasPrefix(got, c.want) {
			t.Errorf("%v: %s", c.verdicts, got)
		}
	}
	table := fieldTable([]string{"v1"}, []Summary{analyze(fakeRun([]float64{100}, []float64{110}, "OK"), defaultThresholds())})
	for _, want := range []string{"| v1 | `v1` |", "reper", "`curent`: **NECLAR"} {
		if !strings.Contains(table, want) {
			t.Errorf("lipsește %q din\n%s", want, table)
		}
	}
}
