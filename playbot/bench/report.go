// Raportul Markdown, tabelul CSV, rezumatul JSON și istoricul rulărilor.
package main

import (
	"encoding/csv"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type row struct {
	key, label, kind string
}

// Tabelele din raport. „obs” = observat, „der” = derivat din valori observate,
// „est” = estimat din schimbarea stocului.
var sections = []struct {
	title string
	rows  []row
}{
	{"Rezultat și profit", []row{
		{"score", "scor final (avere netă)", "obs"}, {"return_pct", "randament față de start, %", "der"},
		{"rank", "loc mediu", "obs"}, {"win", "câștigate (parte din meciuri)", "obs"}, {"top3", "în primii 3", "obs"},
		{"balance", "cash final", "obs"}, {"revenue", "venit total", "obs"},
		{"profit.operating", "profit din exploatare (scor − start + licitație)", "der"},
		{"inventory.terminal", "valoarea stocului la final", "obs"},
		{"contracts.refund_terminal", "rambursabil din contracte la final", "obs"},
	}},
	{"Licitație", []row{
		{"auction.bids", "oferte trimise", "obs"}, {"auction.bids_accepted", "acceptate", "obs"},
		{"auction.bids_rejected.BID_TOO_LOW", "respinse: depășite", "obs"},
		{"auction.bids_rejected.ROUND_EXPIRED", "respinse: runda expirată", "obs"},
		{"auction.bids_rejected.BID_RATE_LIMITED", "respinse: prea des", "obs"},
		{"auction.won", "runde câștigate", "obs"}, {"outposts", "avanposturi la final", "obs"},
		{"auction.spent", "plătit la licitație", "obs"}, {"capital.after_auction", "capital rămas după licitație", "der"},
		{"auction.missed", "runde pierdute sub limita noastră", "obs"},
		{"auction.time_left_ms", "timp rămas la ofertă, mediană (ms)", "obs"},
	}},
	{"Aprovizionare și capital", []row{
		{"contracts.submitted", "contracte trimise", "obs"}, {"contracts.rejected", "respinse la trimitere", "obs"},
		{"contracts.activation_pct", "activate, %", "obs"}, {"contracts.queue_wait_p50", "așteptare în coadă p50 (tick)", "obs"},
		{"contracts.queue_wait_p95", "așteptare în coadă p95 (tick)", "obs"}, {"contracts.cancelled", "anulate", "obs"},
		{"contracts.expired_queued", "expirate în coadă", "obs"}, {"contracts.cost_submitted", "valoare contractată", "obs"},
		{"contracts.cost_cancelled", "valoare anulată", "obs"}, {"contracts.loss_est", "pierdut pe anulări și expirări", "est"},
		{"contracts.premium", "plătit peste lista de preț", "obs"}, {"supply.net_cost", "cost net al mărfii", "der"},
		{"contracts.units_ordered", "unități comandate", "obs"}, {"inventory.delivered_est", "unități livrate", "est"},
		{"supply.cost_per_unit_est", "cost pe unitate livrată", "est"},
		{"capital.cash_mean", "cash mediu în joc", "obs"}, {"capital.committed_mean", "bani în contracte vii, medie", "est"},
		{"capital.queued_mean", "bani în coadă, medie", "obs"}, {"capital.queued_max", "bani în coadă, maxim", "obs"},
	}},
	{"Vânzare, stoc și reputație", []row{
		{"sales.units_est", "unități vândute", "est"}, {"sales.price_est", "preț mediu de vânzare", "est"},
		{"inventory.utilization_pct", "ocupare raft, %", "obs"}, {"inventory.stockout_pct", "tick-uri cu raft gol, %", "obs"},
		{"inventory.overflow_est", "unități care n-au încăput", "est"}, {"rating.first", "reputație inițială", "obs"},
		{"rating.mean", "reputație medie", "obs"}, {"rating.last", "reputație finală", "obs"},
		{"rating.share_pct", "parte din reputația zonelor, %", "der"},
	}},
	{"Fiabilitate", []row{
		{"ticks.decided", "tick-uri cu decizie", "obs"}, {"ticks.missed", "tick-uri fără decizie", "der"},
		{"ticks.duplicate", "tick-uri duplicate", "obs"}, {"ticks.outdated", "tick-uri vechi", "obs"},
		{"ticks.incomplete", "decizii amânate: stare incompletă", "obs"},
		{"sse.dropped", "evenimente pierdute", "obs"}, {"sse.disconnects", "flux pierdut", "obs"},
		{"sse.recovery_max_ms", "cea mai lungă reconectare (ms)", "obs"}, {"sse.queue_max", "coada de evenimente, maxim", "obs"},
		{"api.errors", "erori API (toate)", "obs"}, {"api.error_pct", "erori API fără oferte, %", "der"},
		{"api.timeouts", "expirări de timp", "obs"}, {"api.429", "răspunsuri 429", "obs"},
		{"log.warnings", "avertismente în log", "obs"}, {"log.errors", "erori în log", "obs"},
	}},
	{"Performanță tehnică (procesul botului)", []row{
		{"api.requests", "cereri pe meci", "obs"}, {"api.requests_per_s", "cereri pe secundă", "obs"},
		{"api.latency_p50", "latență API p50 (ms)", "obs"}, {"api.latency_p95", "latență API p95 (ms)", "obs"},
		{"api.latency_p99", "latență API p99 (ms)", "obs"}, {"api.latency_max", "latență API maximă (ms)", "obs"},
		{"decision.auction_p95", "decizie de licitație p95 (ms)", "obs"}, {"decision.compute_p50", "calcul pe tick p50 (ms)", "obs"},
		{"decision.compute_p95", "calcul pe tick p95 (ms)", "obs"}, {"decision.compute_max", "calcul pe tick maxim (ms)", "obs"},
		{"decision.total_p95", "decizie și cereri pe tick p95 (ms)", "obs"},
		{"cycle.p95", "de la tick la ultima cerere p95 (ms)", "obs"}, {"cycle.budget_pct", "din durata tick-ului, %", "der"},
		{"sse.wait_p95", "așteptarea unui eveniment p95 (ms)", "obs"}, {"sse.snapshot_age_p95", "vechimea stării la decizie p95 (ms)", "obs"},
		{"cpu.seconds", "procesor (s)", "obs"}, {"cpu.avg_percent", "procesor mediu, % dintr-un nucleu", "obs"},
		{"cpu.peak_percent", "procesor de vârf, %", "obs"}, {"mem.rss_peak_mb", "memorie rezidentă de vârf (MB)", "obs"},
		{"mem.heap_peak_mb", "heap de vârf (MB)", "obs"}, {"mem.heap_growth_mb", "creșterea heap-ului (MB)", "der"},
		{"mem.alloc_mb_per_s", "alocări (MB/s)", "obs"}, {"gc.cycles", "cicluri GC", "obs"},
		{"gc.pause_total_ms", "pauze GC total (ms)", "obs"}, {"gc.pause_max_ms", "pauză GC maximă (ms)", "obs"},
		{"proc.goroutines_peak", "goroutine, maxim", "obs"}, {"proc.goroutines_left", "goroutine rămase peste cele de la start", "der"},
	}},
}

// number scrie o valoare cu atâtea zecimale câte au sens.
func number(v float64) string {
	switch a := math.Abs(v); {
	case math.IsNaN(v):
		return "—"
	case a >= 100 || v == math.Trunc(v):
		return strconv.FormatFloat(v, 'f', 0, 64)
	case a >= 1:
		return strconv.FormatFloat(v, 'f', 2, 64)
	default:
		return strconv.FormatFloat(v, 'f', 3, 64)
	}
}

// Summary este ce se vede în consolă și în sumar.json.
type Summary struct {
	Scenario    string        `json:"scenario"`
	Variants    []Stats       `json:"variants"`
	Comparisons []Comparison  `json:"comparisons"`
	ThreeRounds []ThreeRounds `json:"threeRounds"`
	Ranking     []string      `json:"ranking"`
	Failed      int           `json:"failedMatches"`
	Thresholds  Thresholds    `json:"thresholds"`
}

func analyze(r *Run, t Thresholds) Summary {
	s := Summary{Scenario: scenario(r.Config, r.Environment.ServerHash), Thresholds: t}
	for i := range r.Variants {
		s.Variants = append(s.Variants, summarize(r, i))
		s.ThreeRounds = append(s.ThreeRounds, threeRounds(r, i))
	}
	for i := 1; i < len(r.Variants); i++ {
		s.Comparisons = append(s.Comparisons, compare(r, s.Variants[0], s.Variants[i], pairDiffs(r, 0, i), t))
	}
	for _, v := range ranking(s.Variants) {
		s.Ranking = append(s.Ranking, v.Label)
	}
	for _, m := range r.Matches {
		if m.Error != "" {
			s.Failed++
		}
	}
	return s
}

func (s Summary) scoreTable(b *strings.Builder) {
	b.WriteString("| variantă | boți×meciuri | scor median | scor mediu | cel mai slab | cel mai bun | calificare | duse la capăt | DNQ/DNS/DSQ |\n|---|---|---|---|---|---|---|---|---|\n")
	for _, v := range s.Variants {
		fmt.Fprintf(b, "| `%s` | %d | %.0f | %.0f | %.0f | %.0f | %.0f%% | %.0f%% | %d/%d/%d |\n", v.Label, v.Entries, v.Median, v.Mean,
			v.Worst, v.Best, v.Qualification, v.Completion, v.Statuses["DNQ"], v.Statuses["DNS"], v.Statuses["DSQ"])
	}
}

func (c Comparison) line() string {
	if len(c.Pairs) == 0 {
		return fmt.Sprintf("%s: %s (nicio pereche de comparat)", c.Label, c.Verdict)
	}
	return fmt.Sprintf("%s: %s — diferență mediană %+.1f%% pe %d perechi, mai bun în %d, mai slab în %d (testul semnelor p=%.2f)",
		c.Label, c.Verdict, c.MedianDiff, len(c.Pairs), c.Better, c.Worse, c.P)
}

// Console este rezumatul scurt de la finalul rulării.
func (s Summary) Console() string {
	var b strings.Builder
	for _, v := range s.Variants {
		fmt.Fprintf(&b, "%-28s median %8.0f  mediu %8.0f  cel mai slab %8.0f  calificare %3.0f%%  (%d boți×meciuri)\n",
			v.Label, v.Median, v.Mean, v.Worst, v.Qualification, v.Entries)
	}
	for _, c := range s.Comparisons {
		b.WriteString(c.line() + "\n")
		for _, x := range c.Regressions {
			b.WriteString("  REGRESIE " + x + "\n")
		}
		for _, x := range c.Warnings {
			b.WriteString("  atenție  " + x + "\n")
		}
	}
	if s.Failed > 0 {
		fmt.Fprintf(&b, "meciuri eșuate: %d\n", s.Failed)
	}
	return b.String()
}

func markdown(r *Run, s Summary) string {
	var b strings.Builder
	p := func(format string, args ...any) { fmt.Fprintf(&b, format, args...) }
	c := r.Config

	p("# Benchmark %s\n\n", r.Name)
	if r.Note != "" {
		p("**Notă:** %s\n\n", r.Note)
	}
	p("- Scenariu `%s`: %d echipe, %d avanposturi, %d tick-uri × %d ms, runde de %d s, start %d, hărți %v, mod %s, variația adversarilor %g, sămânță %d.\n",
		s.Scenario, c.Teams, c.Outposts, c.Ticks, c.TickMs, c.RoundSec, c.Money, c.MapSeeds, c.Mode, c.OpponentVariation, c.Seed)
	if c.Field != "" {
		p("- Mediul `%s`: un singur candidat, %d rivali din boți de-ai noștri și %d adversari de test.\n", c.Field, len(c.Rivals), c.Teams-1-len(c.Rivals))
		if len(c.Opponents) > 0 {
			p("- Adversarii de test din mediu: %s.\n", strings.Join(c.Opponents, ", "))
		}
		for _, v := range r.Rivals {
			n := 0
			for _, spec := range c.Rivals {
				if spec == v.Label {
					n++
				}
			}
			p("  - %d × `%s` (sha256 `%.12s`)\n", n, v.Label, v.Version.SHA256)
		}
	}
	if c.Archetype != "" {
		p("- Arhetipul de hartă: `%s`.\n", c.Archetype)
	}
	if c.Overlap > 0 {
		p("- Suprapunerea zonelor: unul din %d avanposturi e în două zone.\n", c.Overlap)
	}
	if c.Latency > 0 || c.CutSSE > 0 {
		cuts := 0
		for _, m := range r.Matches {
			cuts += m.Cuts
		}
		p("- Rețea stricată pentru boții noștri: +%v dus-întors, flux tăiat la %v (%d tăieri în total).\n", c.Latency, c.CutSSE, cuts)
	}
	p("- Server construit din surse `%s`, Java %s, %s, %d nuclee, meciuri simultane: %d.\n", r.Environment.ServerHash, r.Environment.Java, r.Environment.System, r.Environment.CPUs, c.Parallel)
	if r.Tests != "" {
		p("- `go vet` și `go test`: **%s**.\n", r.Tests)
	}
	p("- Meciuri reușite: %d din %d.\n\n", len(r.Matches)-s.Failed, len(r.Matches))

	p("## Versiuni\n\n| variantă | commit | modificări necomise | sha256 binar | go | opțiuni | notă |\n|---|---|---|---|---|---|---|\n")
	for i, v := range r.Variants {
		role := ""
		if i == 0 && len(r.Variants) > 1 {
			role = " (referință)"
		}
		p("| `%s`%s | %s | %v | `%.12s` | %s | %s | %s |\n", v.Label, role, v.Version.Commit, v.Version.Dirty,
			v.Version.SHA256, v.Version.Go, strings.Join(v.Args, " "), v.Version.Note)
	}

	p("\n## Scor și calificare\n\n")
	s.scoreTable(&b)
	if len(s.Variants) > 1 {
		p("\nOrdinea variantelor (calificare, apoi mediană, apoi cel mai slab): %s.\n", "`"+strings.Join(s.Ranking, "` > `")+"`")
		p("\n## Verdict față de `%s`\n\n", s.Variants[0].Label)
		for _, cmp := range s.Comparisons {
			p("- **%s**\n", cmp.line())
			for _, x := range cmp.Regressions {
				p("  - regresie: %s\n", x)
			}
			for _, x := range cmp.Warnings {
				p("  - atenție: %s\n", x)
			}
			if len(cmp.Pairs) > 0 {
				parts := make([]string, len(cmp.Pairs))
				for i, d := range cmp.Pairs {
					parts[i] = fmt.Sprintf("%+.1f%%", d)
				}
				p("  - pe perechi: %s\n", strings.Join(parts, ", "))
			}
		}
		p("\n„MAI BUN” cere cel puțin %d perechi, mediană peste +%g%% și mai bun în %.0f%% din ele, fără regresii. Este o regulă de decizie, nu o dovadă statistică: p arată cât de ușor ar ieși la fel din întâmplare.\n",
			s.Thresholds.MinPairs, s.Thresholds.MinGainPct, 100*s.Thresholds.MinBetterShare)
		if c.Mode == "mixt" {
			p("\nÎn modul mixt variantele concurează între ele. Pentru confirmarea finală rulați și cu `--mod separat`.\n")
		}
	}

	threatSection(&b, r)

	if s.ThreeRounds[0].Groups > 0 {
		p("\n## Trei runde cumulate\n\nMeciurile sunt grupate câte trei, în ordine; statutul este cel mai rău din cele trei.\n\n| variantă | grupe | total mediu pe 3 runde | calificat în toate |\n|---|---|---|---|\n")
		for i, t := range s.ThreeRounds {
			p("| `%s` | %d | %.0f | %.0f%% |\n", s.Variants[i].Label, t.Groups, t.MeanTotal, t.Qualified)
		}
	}

	missing := []string{}
	for _, section := range sections {
		p("\n## %s\n\nMedii pe bot și meci. Sursa: obs = observat, der = derivat, est = estimat.\n\n| măsură | sursa |", section.title)
		for _, v := range s.Variants {
			p(" `%s` |", v.Label)
		}
		if len(s.Variants) > 1 {
			p(" dif. ultima față de ref. |")
		}
		p("\n|---|---|%s\n", strings.Repeat("---|", len(s.Variants)+min(1, len(s.Variants)-1)))
		for _, row := range section.rows {
			present := false
			for _, v := range s.Variants {
				present = present || v.Counts[row.key] > 0
			}
			if !present {
				missing = append(missing, row.label)
				continue
			}
			p("| %s | %s |", row.label, row.kind)
			for _, v := range s.Variants {
				if v.Counts[row.key] == 0 {
					p(" — |")
				} else {
					p(" %s |", number(v.Values[row.key]))
				}
			}
			if n := len(s.Variants); n > 1 {
				a, z := s.Variants[0], s.Variants[n-1]
				if a.Counts[row.key] > 0 && z.Counts[row.key] > 0 && a.Values[row.key] != 0 {
					p(" %+.1f%% |", change(a.Values[row.key], z.Values[row.key]))
				} else {
					p(" — |")
				}
			}
			p("\n")
		}
	}

	routeTable(&b, r)
	microTable(&b, r)

	p("\n## Server și rulări\n\n| meci | hartă | locuri | durată (s) | procesor server (s) | rezultat |\n|---|---|---|---|---|---|\n")
	for _, m := range r.Matches {
		outcome := "ok"
		if m.Error != "" {
			outcome = "EȘUAT: " + strings.ReplaceAll(strings.ReplaceAll(m.Error, "\n", " "), "|", "/")
		}
		p("| %02d | %d | %d | %.0f | %.1f | %s |\n", m.Index+1, m.MapSeed, len(m.Slots), m.Seconds, m.ServerCPU, outcome)
	}

	p("\n## Ce lipsește\n\n")
	if len(missing) > 0 {
		p("- Fără nicio valoare în rularea aceasta: %s.\n", strings.Join(missing, ", "))
	}
	p("- Cererea neîndeplinită nu se poate afla: serverul nu o publică.\n")
	p("- Detectorul de curse (`-race`) cere cgo și un compilator C; benchmark-ul nu îl rulează.\n")
	p("- Latențele sunt locale; includ serverul, dar nu o rețea reală.\n")
	if strings.HasPrefix(r.Environment.System, "windows") {
		p("- Pe Windows ceasul botului avansează în pași de circa 0,5 ms: un calcul mai scurt apare ca 0. Timpii preciși sunt în microbenchmark-uri.\n")
	}
	p("- Adversarii sunt profilurile noastre, mai slabe probabil decât echipele reale: comparați versiunile între ele, nu scorurile cu concursul.\n")

	p("\n## Reproducere\n\nDin directorul `playbot`:\n\n```\n%s\n```\n\nOrdinea la licitație o trage serverul la întâmplare și nu se poate fixa; cea jucată este în `run.json` (`auctionOrder`). Logurile brute sunt în `matches/`.\n", r.Command)
	return b.String()
}

func routeTable(b *strings.Builder, r *Run) {
	type total struct {
		count         int
		p95, max, sum float64
		bots          int
	}
	routes := make([]map[string]*total, len(r.Variants))
	var names []string
	for i := range routes {
		routes[i] = map[string]*total{}
	}
	for _, m := range r.Matches {
		for _, bot := range m.Bots {
			for name, d := range bot.Routes {
				t := routes[bot.Variant][name]
				if t == nil {
					t = &total{}
					routes[bot.Variant][name] = t
					if !slices.Contains(names, name) {
						names = append(names, name)
					}
				}
				t.count += d.Count
				t.p95 += d.P95
				t.max = math.Max(t.max, d.Max)
				t.bots++
			}
		}
	}
	if len(names) == 0 {
		return
	}
	slices.Sort(names)
	b.WriteString("\n## Latență pe rută\n\nCereri pe bot și meci, p95 mediu și maximul (ms).\n\n| rută |")
	for _, v := range r.Variants {
		fmt.Fprintf(b, " `%s` cereri / p95 / max |", v.Label)
	}
	b.WriteString("\n|---|" + strings.Repeat("---|", len(r.Variants)) + "\n")
	for _, name := range names {
		fmt.Fprintf(b, "| `%s` |", name)
		for i := range r.Variants {
			if t := routes[i][name]; t != nil {
				fmt.Fprintf(b, " %s / %s / %s |", number(float64(t.count)/float64(t.bots)), number(t.p95/float64(t.bots)), number(t.max))
			} else {
				b.WriteString(" — |")
			}
		}
		b.WriteString("\n")
	}
}

func microTable(b *strings.Builder, r *Run) {
	var names []string
	for _, v := range r.Variants {
		for _, m := range v.Version.Micro {
			if !slices.Contains(names, m.Name) {
				names = append(names, m.Name)
			}
		}
	}
	if len(names) == 0 {
		return
	}
	b.WriteString("\n## Microbenchmark-uri (`internal/brain`)\n\nns/op · B/op · alocări/op. Cele ale versiunilor păstrate au fost măsurate la păstrare, posibil în alte condiții.\n\n| funcție |")
	for _, v := range r.Variants {
		fmt.Fprintf(b, " `%s` |", v.Label)
	}
	b.WriteString("\n|---|" + strings.Repeat("---|", len(r.Variants)) + "\n")
	for _, name := range names {
		fmt.Fprintf(b, "| %s |", name)
		for _, v := range r.Variants {
			cell := " — |"
			for _, m := range v.Version.Micro {
				if m.Name == name {
					cell = fmt.Sprintf(" %s · %s · %s |", number(m.NsOp), number(m.BOp), number(m.Allocs))
				}
			}
			b.WriteString(cell)
		}
		b.WriteString("\n")
	}
}

// writeCSV scrie câte un rând pe bot și meci, cu toate valorile.
func writeCSV(path string, r *Run) error {
	var keys []string
	seen := map[string]bool{}
	for _, m := range r.Matches {
		for _, bot := range m.Bots {
			for k := range bot.Values {
				if !seen[k] {
					seen[k] = true
					keys = append(keys, k)
				}
			}
		}
	}
	slices.Sort(keys)
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	w := csv.NewWriter(file)
	w.Write(append([]string{"match", "map_seed", "variant", "team", "status", "completed"}, keys...))
	for _, m := range r.Matches {
		for _, bot := range m.Bots {
			record := []string{strconv.Itoa(m.Index + 1), strconv.FormatUint(m.MapSeed, 10), r.Variants[bot.Variant].Label,
				bot.Team, bot.Status, strconv.FormatBool(bot.Done)}
			for _, k := range keys {
				value := ""
				if v, ok := bot.Values[k]; ok {
					value = strconv.FormatFloat(v, 'f', -1, 64)
				}
				record = append(record, value)
			}
			w.Write(record)
		}
	}
	w.Flush()
	return w.Error()
}

// writeReport reface din run.json tot ce se citește de oameni.
func writeReport(dir string, r *Run, t Thresholds) (Summary, error) {
	s := analyze(r, t)
	if err := os.WriteFile(filepath.Join(dir, "RAPORT.md"), []byte(markdown(r, s)), 0o644); err != nil {
		return s, err
	}
	if err := writeCSV(filepath.Join(dir, "rezultate.csv"), r); err != nil {
		return s, err
	}
	// O variantă fără niciun meci n-are medii; JSON nu știe NaN.
	for i := range s.Variants {
		if s.Variants[i].Entries == 0 {
			s.Variants[i].Median, s.Variants[i].Mean = 0, 0
		}
	}
	if err := writeStandings(filepath.Join(dir, "clasament.csv"), r); err != nil {
		return s, err
	}
	return s, writeJSON(filepath.Join(dir, "sumar.json"), s)
}

// appendHistory adaugă câte un rând pe variantă, ca să urmărim versiunile în timp.
// Se compară între ele doar rândurile cu același scenariu.
func appendHistory(path string, r *Run, s Summary) error {
	_, statErr := os.Stat(path)
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer file.Close()
	w := csv.NewWriter(file)
	if os.IsNotExist(statErr) {
		w.Write([]string{"rulare", "profil", "scenariu", "varianta", "commit", "necomise", "sha256", "boti_x_meciuri",
			"scor_median", "scor_mediu", "cel_mai_slab", "calificare_pct", "dif_fata_de_ref_pct", "verdict", "nota"})
	}
	for i, v := range s.Variants {
		if v.Entries == 0 {
			continue
		}
		diff, verdict := "", "referință"
		if i > 0 {
			diff, verdict = fmt.Sprintf("%.1f", s.Comparisons[i-1].MedianDiff), s.Comparisons[i-1].Verdict
		} else if len(s.Variants) == 1 {
			verdict = ""
		}
		version := r.Variants[i].Version
		w.Write([]string{r.Name, r.Config.Profile, s.Scenario, v.Label, version.Commit, strconv.FormatBool(version.Dirty),
			fmt.Sprintf("%.12s", version.SHA256), strconv.Itoa(v.Entries), fmt.Sprintf("%.0f", v.Median), fmt.Sprintf("%.0f", v.Mean),
			fmt.Sprintf("%.0f", v.Worst), fmt.Sprintf("%.0f", v.Qualification), diff, verdict, r.Note})
	}
	w.Flush()
	return w.Error()
}

// reportCommand reface raportul unei rulări, de exemplu cu alte praguri.
func reportCommand(dir string, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("dați directorul rulării")
	}
	out := args[0]
	thresholds := ""
	if len(args) == 3 && strings.TrimLeft(args[1], "-") == "praguri" {
		thresholds = args[2]
	} else if len(args) != 1 {
		return fmt.Errorf("folosire: report <director> [--praguri f.json]")
	}
	t, err := loadThresholds(thresholds)
	if err != nil {
		return err
	}
	var r Run
	if err := readJSON(filepath.Join(out, "run.json"), &r); err != nil {
		return err
	}
	s, err := writeReport(out, &r, t)
	if err != nil {
		return err
	}
	fmt.Println(s.Console())
	return nil
}
