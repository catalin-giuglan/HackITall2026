// Clasamentul complet al fiecărui meci și cine a terminat peste candidat.
package main

import (
	"bufio"
	"cmp"
	"encoding/csv"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

const (
	kindCandidate = "candidat"
	kindRival     = "rival"
	kindOpponent  = "adversar"
)

// Role spune cine joacă o echipă: ce fel și care (profil, stil de rival, variantă).
type Role struct {
	Kind string `json:"kind"`
	Type string `json:"type"`
}

// Standing este rezultatul final al unei echipe într-un meci.
type Standing struct {
	Team string `json:"team"`
	Role
	Score    int64  `json:"score"`
	Rank     int    `json:"rank"`
	Status   string `json:"status"`
	Outposts int64  `json:"outposts"`
}

// readRoles citește „echipă<tab>profil” scris de adversari.
func readRoles(path string) (map[string]Role, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	roles := make(map[string]Role)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		if team, profile, ok := strings.Cut(scanner.Text(), "\t"); ok {
			roles[team] = Role{kindOpponent, profile}
		}
	}
	return roles, scanner.Err()
}

func finalStandings(results map[string]teamResult, status map[string]string, roles map[string]Role) []Standing {
	var all []Standing
	for name, t := range results {
		all = append(all, Standing{Team: name, Role: roles[name], Score: t.FinalScore, Rank: t.Rank,
			Status: status[name], Outposts: t.OwnedStores})
	}
	slices.SortFunc(all, func(x, y Standing) int {
		return cmp.Or(cmp.Compare(x.Rank, y.Rank), cmp.Compare(x.Team, y.Team))
	})
	return all
}

// Threat adună, pentru un tip de adversar, comparațiile cu candidatul.
type Threat struct {
	Role
	Entries  int     // echipe × meciuri
	Above    int     // de câte ori a terminat peste candidat
	MeanDiff float64 // scorul lui față de al candidatului, %
	MaxDiff  float64
	Outposts float64
	DNQ      int
}

func (t Threat) share() float64 { return 100 * float64(t.Above) / float64(t.Entries) }

// above: o echipă calificată e peste una necalificată oricare ar fi scorul.
func above(other, candidate Standing) bool {
	if (other.Status == "OK") != (candidate.Status == "OK") {
		return other.Status == "OK"
	}
	return other.Score > candidate.Score
}

// threatsAgainst compară fiecare echipă cu boții variantei din același meci și
// ordonează tipurile de la cel mai periculos.
func threatsAgainst(matches []Match, label string) []Threat {
	byRole := make(map[Role]*Threat)
	for _, m := range matches {
		for _, mine := range m.Standings {
			if mine.Kind != kindCandidate || mine.Type != label {
				continue
			}
			for _, other := range m.Standings {
				if other.Role == mine.Role {
					continue
				}
				t := byRole[other.Role]
				if t == nil {
					t = &Threat{Role: other.Role}
					byRole[other.Role] = t
				}
				diff := change(float64(mine.Score), float64(other.Score))
				if t.Entries == 0 || diff > t.MaxDiff {
					t.MaxDiff = diff
				}
				t.Entries++
				t.MeanDiff += diff
				t.Outposts += float64(other.Outposts)
				if above(other, mine) {
					t.Above++
				}
				if other.Status != "OK" {
					t.DNQ++
				}
			}
		}
	}
	var all []Threat
	for _, t := range byRole {
		t.MeanDiff /= float64(t.Entries)
		t.Outposts /= float64(t.Entries)
		all = append(all, *t)
	}
	slices.SortFunc(all, func(x, y Threat) int {
		return cmp.Or(cmp.Compare(y.share(), x.share()), cmp.Compare(y.MeanDiff, x.MeanDiff), cmp.Compare(x.Type, y.Type))
	})
	return all
}

// threatSection scrie în raport cine a terminat peste fiecare variantă.
func threatSection(b *strings.Builder, r *Run) {
	header := false
	for _, v := range r.Variants {
		all := threatsAgainst(r.Matches, v.Label)
		if len(all) == 0 {
			continue
		}
		if !header {
			b.WriteString("\n## Cine a terminat peste candidat\n\nFiecare echipă comparată cu candidatul din același meci, de la cea mai periculoasă. Diferența este scorul ei față de al candidatului. Toate echipele, meci cu meci, sunt în `clasament.csv`.\n")
			header = true
		}
		fmt.Fprintf(b, "\n### `%s`\n\n| tip | fel | echipe×meciuri | peste candidat | dif. medie | dif. maximă | avanposturi | necalificate |\n|---|---|---|---|---|---|---|---|\n", v.Label)
		for _, t := range all {
			fmt.Fprintf(b, "| `%s` | %s | %d | %d (%.0f%%) | %+.1f%% | %+.1f%% | %.1f | %d |\n", t.Type, t.Kind, t.Entries,
				t.Above, t.share(), t.MeanDiff, t.MaxDiff, t.Outposts, t.DNQ)
		}
	}
}

// writeStandings scrie câte un rând pe echipă și meci.
func writeStandings(path string, r *Run) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	w := csv.NewWriter(file)
	w.Write([]string{"match", "map_seed", "rank", "team", "kind", "type", "score", "status", "outposts"})
	for _, m := range r.Matches {
		for _, s := range m.Standings {
			w.Write([]string{strconv.Itoa(m.Index + 1), strconv.FormatUint(m.MapSeed, 10), strconv.Itoa(s.Rank), s.Team,
				s.Kind, s.Type, strconv.FormatInt(s.Score, 10), s.Status, strconv.FormatInt(s.Outposts, 10)})
		}
	}
	w.Flush()
	return w.Error()
}
