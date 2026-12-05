package main

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/hackathon/playbot/internal/brain"
)

// Lista de aici trebuie să fie cea din adversari/harti.go, în aceeași ordine.
func TestArchetypeNames(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "adversari", "harti.go"))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "\t{\"") && (strings.Contains(line, `"realist"`) || strings.Contains(line, `"extrem"`)) {
			name, _, _ := strings.Cut(line[3:], `"`)
			names = append(names, name)
		}
	}
	if !slices.Equal(names, archetypeNames) {
		t.Errorf("harti.go: %v\nbench: %v", names, archetypeNames)
	}
}

// Fără --arhetip amprenta scenariului rămâne cea de dinainte.
func TestArchetypeKeepsScenarioHash(t *testing.T) {
	c, _ := profileConfig("standard")
	if got := scenario(c, "x"); got != "7605deeb" {
		t.Errorf("amprenta s-a schimbat: %s", got)
	}
	with, _, _, err := parseRun([]string{"--profil", "standard", "--arhetip", "retea"})
	if err != nil || with.Archetype != "retea" || scenario(with, "x") == "7605deeb" {
		t.Errorf("%+v %v", with, err)
	}
	for _, bad := range [][]string{{"--arhetip", "nimic"}, {"--arhetip", "retea", "--suprapunere", "1"}} {
		if _, _, _, err := parseRun(bad); err == nil {
			t.Errorf("%v trebuia respins", bad)
		}
	}
}

// Căutarea e reproductibilă, acoperă toate nivelurile, nu atinge semințele ținute
// deoparte, iar comanda scrisă dă exact configurația jucată.
func TestSearchPlan(t *testing.T) {
	o, err := parseSearch([]string{"--scenarii", "52", "--seed", "9"})
	if err != nil {
		t.Fatal(err)
	}
	again, _ := parseSearch([]string{"--scenarii", "52", "--seed", "9"})
	if !reflect.DeepEqual(o.scenarios, again.scenarios) {
		t.Fatal("aceeași sămânță dă alte scenarii")
	}
	archetypes, fields := map[string]int{}, map[string]int{}
	for _, s := range o.scenarios {
		archetypes[s.name()]++
		fields[s.Field]++
		if !usableSeed(s.MapSeed) {
			t.Errorf("sămânță de hartă interzisă: %d", s.MapSeed)
		}
		played, err := s.config(o.settings)
		if err != nil {
			t.Fatal(err)
		}
		// Comanda, fără "go run ./bench run"; ghilimelele le scoate terminalul.
		args := strings.Fields(strings.TrimPrefix(s.command(o.settings), "go run ./bench run "))
		for i := range args {
			args[i] = strings.Trim(args[i], `"`)
		}
		parsed, specs, options, err := parseRun(args)
		if err != nil {
			t.Fatal(err)
		}
		f, err := findField(options.fields[0])
		if err != nil {
			t.Fatal(err)
		}
		replayed := f.apply(parsed, options.mapsGiven)
		if scenario(replayed, "x") != scenario(played, "x") || !slices.Equal(specs, []string{"concurs"}) {
			t.Fatalf("rejucarea diferă:\n%+v\n%+v", played, replayed)
		}
	}
	if len(archetypes) != len(archetypeNames)+1 || len(fields) != 4 {
		t.Errorf("acoperire: %v %v", archetypes, fields)
	}
	for name, n := range archetypes {
		if n != 4 {
			t.Errorf("%s: %d scenarii", name, n)
		}
	}
	if usableSeed(0) || usableSeed(900) || usableSeed(102) || !usableSeed(899) {
		t.Error("limitele semințelor")
	}
	for _, bad := range [][]string{{"--paralel", "5"}, {"--campuri", "necunoscut"}, {"--arhetipuri", "x"}} {
		if _, err := parseSearch(bad); err == nil {
			t.Errorf("%v trebuia respins", bad)
		}
	}
}

func TestSearchOrderAndMutation(t *testing.T) {
	row := func(id, rank int, ratio float64, status string) searchResult {
		return searchResult{Scenario: Scenario{ID: id, MapSeed: uint64(id), Field: "v1", Money: 100000},
			Rank: rank, VsMedian: ratio, Status: status, Done: true}
	}
	failed := row(5, 0, 0, "")
	failed.Error = "x"
	rows := []searchResult{row(1, 3, 1.5, "OK"), failed, row(2, 18, 0.7, "OK"), row(3, 9, 1, "DNQ"), row(4, 18, 0.4, "OK")}
	slices.SortStableFunc(rows, worse)
	var ids []int
	for _, r := range rows {
		ids = append(ids, r.ID)
	}
	if !slices.Equal(ids, []int{3, 4, 2, 1, 5}) {
		t.Errorf("ordinea: %v", ids)
	}
	next := mutate(1, rows, 2, 3)
	if len(next) != 6 || next[0].Origin != 3 || next[3].Origin != 4 {
		t.Fatalf("%+v", next)
	}
	for _, s := range next {
		if !usableSeed(s.MapSeed) || s.MapSeed <= 5 || s.Field != "v1" {
			t.Errorf("%+v", s)
		}
	}

	var r searchResult
	r.auctionFacts([]brain.RoundRecord{{Quality: 2}, {Quality: 1, Won: true}, {Quality: 1}, {Quality: 1.5, Won: true}})
	if r.FirstRound != 2 || r.FirstQuality != 1 || r.PremiumEarly != 1 || r.PremiumLate != 1 || r.PremiumWon != 1 {
		t.Errorf("%+v", r)
	}
	if err := writeSearch(t.TempDir(), searchFile{Results: rows}); err != nil {
		t.Fatal(err)
	}
}
