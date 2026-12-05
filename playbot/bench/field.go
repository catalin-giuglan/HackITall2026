// Mediile în care un singur candidat joacă contra unui câmp de rivali (--mediu).
// Fiecare variantă joacă singură, pe același loc, cu aceeași hartă și aceiași
// rivali; prima variantă este reperul.
package main

import (
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// rivalGroup sunt count boți porniți la fel, scriși ca la --variante.
type rivalGroup struct {
	spec  string
	count int
}

// field este un mediu. Locurile neocupate de rivals rămân adversarilor de test.
type field struct {
	name, text string
	rivals     []rivalGroup
	maps       []uint64 // nil = hărțile profilului
	opponents  []string // adversarii care ocupă restul locurilor; nil = cei impliciți
}

// Stilurile de rivali pornesc din versiunea păstrată "rivali" (are --param), ca
// să nu se schimbe când schimbăm codul candidatului.
// Amenințările din adversari/profiles/puternici/ făcute după regulile serverului.
var threats = []string{"allin", "sniper", "vanatorplafon", "subcotator", "eficient", "valoare", "elita"}

// Rivalii din amenintare și contra-<profil> pornesc din binarul de concurs păstrat.
const (
	competition       = "concurs"
	competitionBold   = "concurs:--param firstFraction=0.45 --param secondFraction=0.4"
	competitionChoosy = "concurs:--param firstMinQuality=1.2 --param secondMinQuality=1.2 --param firstFraction=0.45"
)

// against este mediul în care un singur profil apare în mai multe copii: cu 20 de
// echipe, 4, restul fiind boți de concurs.
func against(profile string) field {
	return field{name: "contra-" + profile, text: "o singură amenințare (" + profile + ") printre boți de concurs",
		rivals:    []rivalGroup{{competition, 11}, {competitionBold, 2}, {competitionChoosy, 2}},
		opponents: []string{profile}}
}

var fields = []field{
	{name: "slab", text: "doar adversarii de test"},
	{name: "v1", text: "toți rivalii sunt v1", rivals: []rivalGroup{{"v1", 19}}},
	{name: "amestec", text: "stiluri diferite, v1 și adversari de test", rivals: []rivalGroup{
		// vânător de top
		{"rivali:--param qualityExponent=2 --param firstFraction=0.4", 2},
		// agresiv
		{"rivali:--param firstFraction=0.45 --param secondFraction=0.4", 2},
		// pretențios
		{"rivali:--param firstMinQuality=1.2 --param secondMinQuality=1.3", 2},
		// zgârcit
		{"rivali:--param firstFraction=0.18 --param secondFraction=0.15", 2},
		// grăbit după al doilea
		{"rivali:--param secondMinQuality=0.5 --param secondMaxBetter=1", 2},
		{"v1", 2},
	}},
	// Cât mai greu: boți de-ai noștri în stiluri tari și adversari independenți
	// care judecă avanposturile (adversari/profiles/puternici).
	{name: "puternic", text: "adversari puternici independenți, v1 și stiluri agresive", rivals: []rivalGroup{
		{"v1", 3},
		{"rivali:--param qualityExponent=2 --param firstFraction=0.4", 2},
		{"rivali:--param firstFraction=0.45 --param secondFraction=0.4", 2},
	}, opponents: []string{"analist", "razboinic", "vanator"}},
	// Ținut deoparte: nu reglăm nimic după el. Se rulează doar la final.
	{name: "necunoscut", text: "stiluri și hărți nefolosite la reglaj", maps: []uint64{101, 102, 103}, rivals: []rivalGroup{
		// lunetist cu judecată
		{"rivali:--param bidWindow=500ms --param openingShare=1 --param firstFraction=0.45", 3},
		// totul dintr-odată
		{"rivali:--param openingShare=1 --param firstFraction=0.38", 3},
		// pași mici
		{"rivali:--param openingShare=0.2 --param raiseShare=0.05", 3},
		// al doilea scump
		{"rivali:--param secondFraction=0.55 --param secondMinQuality=1.1", 3},
	}},
	// Câte două din fiecare amenințare, plus botul de concurs în trei stiluri.
	{name: "amenintare", text: "toate amenințările noi, plus boți de concurs", rivals: []rivalGroup{
		{competition, 3}, {competitionBold, 1}, {competitionChoosy, 1},
	}, opponents: threats},
	// Adversari care iau două avanposturi, plus cele mai periculoase amenințări.
	{name: "pereche", text: "adversari cu două avanposturi bune, plus boți de concurs", rivals: []rivalGroup{
		{competition, 3}, {competitionBold, 1}, {competitionChoosy, 1},
	}, opponents: []string{"pereche", "perecheluneta", "perechecontinua", "vanatorplafon", "sniper"}},
	// Cei mai puternici adversari independenți de până acum, plus boți de concurs.
	{name: "pro", text: "adversari cu aprovizionare expertă, plus boți de concurs", rivals: []rivalGroup{
		{competition, 3}, {competitionBold, 1}, {competitionChoosy, 1},
	}, opponents: []string{"premium", "campion", "aprovizionare-expert", "sniper", "perecheluneta", "valoare"}},
}

// tuningFields sunt cele pe care le înseamnă "toate".
var tuningFields = []string{"slab", "v1", "amestec"}

func findField(name string) (field, error) {
	var names []string
	for _, f := range fields {
		if f.name == name {
			return f, nil
		}
		names = append(names, f.name)
	}
	if profile, ok := strings.CutPrefix(name, "contra-"); ok && slices.Contains(threats, profile) {
		return against(profile), nil
	}
	names = append(names, "contra-<"+strings.Join(threats, "|")+">")
	return field{}, fmt.Errorf("mediu necunoscut %q (%s sau toate)", name, strings.Join(names, ", "))
}

// parseFields citește --mediu: nume separate prin virgulă sau "toate".
func parseFields(list string) ([]string, error) {
	var names []string
	for _, name := range strings.Split(list, ",") {
		switch name = strings.TrimSpace(name); name {
		case "":
		case "toate":
			names = append(names, tuningFields...)
		default:
			if _, err := findField(name); err != nil {
				return nil, err
			}
			names = append(names, name)
		}
	}
	for i, name := range names {
		if slices.Contains(names[:i], name) {
			return nil, fmt.Errorf("mediul %q apare de două ori", name)
		}
	}
	return names, nil
}

// apply pune mediul în configurație. Într-un meci mai mic decât 20 de echipe
// intră doar primii rivali: e bun de probă, nu de comparat.
func (f field) apply(c Config, mapsGiven bool) Config {
	c.Field, c.Mode, c.Copies, c.Rivals, c.Opponents = f.name, "separat", 1, nil, f.opponents
	for _, g := range f.rivals {
		for range g.count {
			if len(c.Rivals) < c.Teams-1 {
				c.Rivals = append(c.Rivals, g.spec)
			}
		}
	}
	if f.maps != nil && !mapsGiven {
		c.MapSeeds = f.maps
	}
	return c
}

// overall rezumă verdictele unei variante peste medii: o păstrăm doar dacă e mai
// bună în majoritatea și nu e mai slabă în niciunul.
func overall(verdicts []string) string {
	better, worse := 0, 0
	for _, v := range verdicts {
		switch v {
		case verdictBetter:
			better++
		case verdictWorse, verdictRejects:
			worse++
		}
	}
	switch {
	case worse > 0:
		return fmt.Sprintf("DE RESPINS (mai slabă în %d din %d medii)", worse, len(verdicts))
	case 2*better > len(verdicts):
		return fmt.Sprintf("DE PĂSTRAT (mai bună în %d din %d medii)", better, len(verdicts))
	}
	return fmt.Sprintf("NECLAR (mai bună în %d din %d medii)", better, len(verdicts))
}

// fieldTable pune mediile alături.
func fieldTable(names []string, summaries []Summary) string {
	var b strings.Builder
	b.WriteString("| mediu | variantă | scor mediu | scor median | cel mai slab | loc mediu | calificare | dif. mediană | verdict |\n|---|---|---|---|---|---|---|---|---|\n")
	verdicts := map[string][]string{}
	var candidates []string
	for i, s := range summaries {
		for k, v := range s.Variants {
			diff, verdict := "", "reper"
			if k > 0 {
				c := s.Comparisons[k-1]
				diff, verdict = fmt.Sprintf("%+.1f%%", c.MedianDiff), c.Verdict
				if _, seen := verdicts[v.Label]; !seen {
					candidates = append(candidates, v.Label)
				}
				verdicts[v.Label] = append(verdicts[v.Label], c.Verdict)
			}
			rank := math.NaN()
			if v.Counts["rank"] > 0 {
				rank = v.Values["rank"]
			}
			fmt.Fprintf(&b, "| %s | `%s` | %.0f | %.0f | %.0f | %s | %.0f%% | %s | %s |\n", names[i], v.Label,
				v.Mean, v.Median, v.Worst, number(rank), v.Qualification, diff, verdict)
		}
	}
	if len(candidates) > 0 {
		b.WriteString("\n")
		for _, label := range candidates {
			fmt.Fprintf(&b, "- `%s`: **%s**\n", label, overall(verdicts[label]))
		}
	}
	return b.String()
}

// runFields joacă mediile pe rând, fiecare cu raportul lui, apoi le adună.
func runFields(ctx context.Context, dir string, c Config, specs []string, o runOptions) error {
	started := time.Now()
	var names []string
	var summaries []Summary
	var failure error
	for _, name := range o.fields {
		f, err := findField(name)
		if err != nil {
			return err
		}
		fmt.Printf("\n=== mediul %s: %s ===\n", f.name, f.text)
		summary, err := run(ctx, dir, f.apply(c, o.mapsGiven), specs, o)
		if len(summary.Variants) > 0 {
			names, summaries = append(names, f.name), append(summaries, summary)
		}
		if err != nil {
			failure = fmt.Errorf("mediul %s: %w", f.name, err)
			fmt.Println(failure)
			// Un mediu eșuat nu le oprește pe celelalte; Ctrl+C da.
			if ctx.Err() != nil {
				break
			}
		}
	}
	if len(summaries) > 0 {
		table := fieldTable(names, summaries)
		path := filepath.Join(dir, "bench", "results", started.Format("20060102-150405")+"-medii.md")
		text := "# Un singur candidat în mai multe medii\n\n"
		if o.note != "" {
			text += "**Notă:** " + o.note + "\n\n"
		}
		if err := os.WriteFile(path, []byte(text+table), 0o644); err != nil {
			return err
		}
		fmt.Printf("\n%s\nrezumat pe medii: %s\n", table, path)
	}
	return failure
}
