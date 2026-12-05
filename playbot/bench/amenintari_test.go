package main

import (
	"strings"
	"testing"
)

func TestThreatsAreRankedAgainstTheCandidate(t *testing.T) {
	me := Standing{Team: "Team Alpha", Role: Role{kindCandidate, "concurs"}, Score: 100, Status: "OK"}
	m := Match{Standings: []Standing{me,
		{Team: "a", Role: Role{kindOpponent, "elita"}, Score: 150, Status: "OK", Outposts: 2},
		{Team: "b", Role: Role{kindOpponent, "elita"}, Score: 90, Status: "OK", Outposts: 2},
		{Team: "c", Role: Role{kindRival, "concurs"}, Score: 120, Status: "OK", Outposts: 2},
		{Team: "d", Role: Role{kindOpponent, "valoare"}, Score: 300, Status: "DNQ"},
	}}
	got := threatsAgainst([]Match{m}, "concurs")
	if len(got) != 3 || got[0].Type != "concurs" || got[0].Kind != kindRival || got[1].Type != "elita" || got[2].Type != "valoare" {
		t.Fatalf("%+v", got)
	}
	// Un necalificat nu e peste noi, oricât scor ar avea.
	if got[1].Entries != 2 || got[1].Above != 1 || got[1].MeanDiff != 20 || got[1].MaxDiff != 50 || got[2].Above != 0 || got[2].DNQ != 1 {
		t.Errorf("%+v", got)
	}
	var b strings.Builder
	threatSection(&b, &Run{Variants: []Variant{{Label: "concurs"}}, Matches: []Match{m}})
	if !strings.Contains(b.String(), "| `elita` | adversar | 2 | 1 (50%) | +20.0% | +50.0% | 2.0 | 0 |") {
		t.Error(b.String())
	}
}

func TestThreatFields(t *testing.T) {
	c, _ := profileConfig("standard")
	mixed, err := findField("amenintare")
	if err != nil {
		t.Fatal(err)
	}
	// 5 boți de concurs și câte două din fiecare amenințare pe locurile rămase.
	if got := mixed.apply(c, false); len(got.Rivals) != 5 || c.Teams-1-len(got.Rivals) != 2*len(got.Opponents) {
		t.Errorf("%d rivali, %v", len(got.Rivals), got.Opponents)
	}
	for _, name := range threats {
		f, err := findField("contra-" + name)
		if err != nil {
			t.Fatal(err)
		}
		if got := f.apply(c, false); len(got.Rivals) != 15 || len(got.Opponents) != 1 {
			t.Errorf("%s: %d rivali", name, len(got.Rivals))
		}
		for _, other := range []field{f, mixed} {
			for _, g := range other.rivals {
				if g.spec != competition && !strings.HasPrefix(g.spec, competition+":--param ") {
					t.Errorf("%s: rival %q", other.name, g.spec)
				}
			}
		}
	}
	if _, err := findField("contra-nimic"); err == nil {
		t.Error("amenințare necunoscută")
	}
	// Opțiunea nouă nu schimbă amprenta rulărilor vechi.
	if old, _, _, err := parseRun([]string{"--profil", "standard"}); err != nil || old.Overlap != 0 || scenario(old, "x") != scenario(c, "x") {
		t.Errorf("%v %+v", err, old)
	}
}
