// Statistica din raport: rezumat pe variantă, comparație pe perechi, regresii și
// verdict.
package main

import (
	"fmt"
	"math"
	"slices"
)

func mean(values []float64) float64 {
	if len(values) == 0 {
		return math.NaN()
	}
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}

func median(values []float64) float64 {
	if len(values) == 0 {
		return math.NaN()
	}
	s := slices.Clone(values)
	slices.Sort(s)
	if n := len(s); n%2 == 0 {
		return (s[n/2-1] + s[n/2]) / 2
	}
	return s[len(s)/2]
}

// signTest este probabilitatea, dacă variantele ar fi la fel de bune, să vedem o
// împărțire cel puțin atât de inegală (test bilateral al semnelor).
func signTest(better, worse int) float64 {
	n := better + worse
	if n == 0 {
		return 1
	}
	tail, term := 0.0, math.Pow(0.5, float64(n))
	for k := 0; k <= min(better, worse); k++ {
		tail += term
		term *= float64(n-k) / float64(k+1)
	}
	return math.Min(1, 2*tail)
}

// Thresholds sunt pragurile de la care o diferență contează.
type Thresholds struct {
	MinPairs       int     `json:"minPairs"`       // sub atâtea perechi nu tragem concluzii
	MinGainPct     float64 `json:"minGainPct"`     // câștig median pe perechi ca să fie „mai bun”
	MinBetterShare float64 `json:"minBetterShare"` // în ce parte din perechi trebuie să fie mai bun

	MaxQualificationDropPct float64 `json:"maxQualificationDropPct"` // puncte procentuale
	MaxCompletionDropPct    float64 `json:"maxCompletionDropPct"`
	MaxMedianDropPct        float64 `json:"maxMedianDropPct"`
	MaxWorstDropPct         float64 `json:"maxWorstDropPct"`
	MaxDecisionFactor       float64 `json:"maxDecisionFactor"`
	DecisionFloorMs         float64 `json:"decisionFloorMs"` // sub atât creșterea nu contează
	MaxMemoryFactor         float64 `json:"maxMemoryFactor"`
	MaxHeapGrowthMB         float64 `json:"maxHeapGrowthMB"`
	MaxDroppedIncrease      float64 `json:"maxDroppedIncrease"`
	MaxMissedTicksIncrease  float64 `json:"maxMissedTicksIncrease"`
	MaxAPIErrorPctIncrease  float64 `json:"maxApiErrorPctIncrease"`
	MaxContractLossFactor   float64 `json:"maxContractLossFactor"`
	ContractLossFloor       float64 `json:"contractLossFloor"`
	MaxOverflowFactor       float64 `json:"maxOverflowFactor"`
	OverflowFloor           float64 `json:"overflowFloor"`
}

func defaultThresholds() Thresholds {
	return Thresholds{
		MinPairs: 6, MinGainPct: 5, MinBetterShare: 0.7,
		MaxMedianDropPct: 5, MaxWorstDropPct: 15,
		MaxDecisionFactor: 1.5, DecisionFloorMs: 5,
		MaxMemoryFactor: 1.5, MaxHeapGrowthMB: 20,
		MaxMissedTicksIncrease: 1, MaxAPIErrorPctIncrease: 1,
		MaxContractLossFactor: 1.25, ContractLossFloor: 1000,
		MaxOverflowFactor: 1.25, OverflowFloor: 50,
	}
}

func loadThresholds(path string) (Thresholds, error) {
	t := defaultThresholds()
	if path == "" {
		return t, nil
	}
	// Fișierul poate schimba doar câteva praguri.
	if err := readJSON(path, &t); err != nil {
		return t, fmt.Errorf("--praguri: %w", err)
	}
	return t, nil
}

// Stats rezumă o variantă peste toate meciurile reușite.
type Stats struct {
	Label         string             `json:"label"`
	Entries       int                `json:"entries"` // boți × meciuri
	Matches       int                `json:"matches"`
	Median        float64            `json:"medianScore"`
	Mean          float64            `json:"meanScore"`
	Worst         float64            `json:"worstScore"`
	Best          float64            `json:"bestScore"`
	Qualification float64            `json:"qualificationPct"`
	Completion    float64            `json:"completionPct"`
	Statuses      map[string]int     `json:"statuses"`
	Values        map[string]float64 `json:"means"`  // media fiecărei valori
	Counts        map[string]int     `json:"counts"` // din câți boți e media
}

func summarize(r *Run, variant int) Stats {
	s := Stats{Label: r.Variants[variant].Label, Statuses: map[string]int{},
		Values: map[string]float64{}, Counts: map[string]int{}}
	var scores []float64
	done := 0
	for _, m := range r.Matches {
		if m.Error != "" {
			continue
		}
		played := false
		for _, b := range m.Bots {
			if b.Variant != variant {
				continue
			}
			played = true
			s.Entries++
			s.Statuses[b.Status]++
			if b.Done {
				done++
			}
			scores = append(scores, b.Values["score"])
			for k, v := range b.Values {
				s.Values[k] += v
				s.Counts[k]++
			}
		}
		if played {
			s.Matches++
		}
	}
	for k := range s.Values {
		s.Values[k] /= float64(s.Counts[k])
	}
	if s.Entries > 0 {
		s.Median, s.Mean = median(scores), mean(scores)
		s.Worst, s.Best = slices.Min(scores), slices.Max(scores)
		s.Qualification = 100 * float64(s.Statuses["OK"]) / float64(s.Entries)
		s.Completion = 100 * float64(done) / float64(s.Entries)
	}
	return s
}

// Comparison pune o variantă lângă referință.
type Comparison struct {
	Label       string    `json:"label"`
	Pairs       []float64 `json:"pairDiffPct"` // diferența scorului mediu, pe pereche
	MedianDiff  float64   `json:"medianDiffPct"`
	Better      int       `json:"better"`
	Worse       int       `json:"worse"`
	P           float64   `json:"signTestP"`
	Regressions []string  `json:"regressions,omitempty"` // opresc adoptarea
	Warnings    []string  `json:"warnings,omitempty"`
	Verdict     string    `json:"verdict"`
}

const (
	verdictBetter  = "MAI BUN"
	verdictWorse   = "MAI SLAB"
	verdictRejects = "RESPINS (regresie)"
	verdictUnclear = "NECONCLUDENT"
	verdictFew     = "PREA PUȚINE MECIURI"
)

// pairDiffs compară scorul mediu al celor două variante în aceleași condiții.
func pairDiffs(r *Run, base, candidate int) []float64 {
	scores := make(map[int]*[2][]float64)
	var order []int
	for _, m := range r.Matches {
		if m.Error != "" {
			continue
		}
		pair := scores[m.Pair]
		if pair == nil {
			pair = &[2][]float64{}
			scores[m.Pair] = pair
			order = append(order, m.Pair)
		}
		for _, b := range m.Bots {
			switch b.Variant {
			case base:
				pair[0] = append(pair[0], b.Values["score"])
			case candidate:
				pair[1] = append(pair[1], b.Values["score"])
			}
		}
	}
	slices.Sort(order)
	var diffs []float64
	for _, key := range order {
		a, b := scores[key][0], scores[key][1]
		if len(a) > 0 && len(b) > 0 && mean(a) != 0 {
			diffs = append(diffs, 100*(mean(b)-mean(a))/math.Abs(mean(a)))
		}
	}
	return diffs
}

func change(base, value float64) float64 {
	if base == 0 {
		return 0
	}
	return 100 * (value - base) / math.Abs(base)
}

func compare(r *Run, base, candidate Stats, diffs []float64, t Thresholds) Comparison {
	c := Comparison{Label: candidate.Label, Pairs: diffs, MedianDiff: median(diffs)}
	if len(diffs) == 0 {
		c.MedianDiff = 0
	}
	for _, d := range diffs {
		switch {
		case d > 0:
			c.Better++
		case d < 0:
			c.Worse++
		}
	}
	c.P = signTest(c.Better, c.Worse)

	critical := func(format string, args ...any) { c.Regressions = append(c.Regressions, fmt.Sprintf(format, args...)) }
	warn := func(format string, args ...any) { c.Warnings = append(c.Warnings, fmt.Sprintf(format, args...)) }
	// both întoarce media la amândouă, dacă amândouă au măsurat ceva.
	both := func(key string) (a, b float64, ok bool) {
		return base.Values[key], candidate.Values[key], base.Counts[key] > 0 && candidate.Counts[key] > 0
	}

	if candidate.Entries == 0 || base.Entries == 0 {
		c.Verdict = verdictFew
		return c
	}
	if drop := base.Qualification - candidate.Qualification; drop > t.MaxQualificationDropPct {
		critical("calificare: %.0f%% → %.0f%%", base.Qualification, candidate.Qualification)
	}
	if drop := base.Completion - candidate.Completion; drop > t.MaxCompletionDropPct {
		critical("meciuri duse la capăt: %.0f%% → %.0f%%", base.Completion, candidate.Completion)
	}
	// Scorurile dintr-un singur meci variază mult: sub MinPairs doar avertizăm.
	scoreAlarm := critical
	if len(diffs) < t.MinPairs {
		scoreAlarm = warn
	}
	if d := change(base.Median, candidate.Median); d < -t.MaxMedianDropPct {
		scoreAlarm("scor median: %.0f → %.0f (%+.1f%%)", base.Median, candidate.Median, d)
	}
	if d := change(base.Worst, candidate.Worst); d < -t.MaxWorstDropPct {
		warn("cel mai slab scor: %.0f → %.0f (%+.1f%%)", base.Worst, candidate.Worst, d)
	}
	if a, b, ok := both("sse.dropped"); ok && b-a > t.MaxDroppedIncrease {
		critical("evenimente pierdute pe bot: %.1f → %.1f", a, b)
	}
	if a, b, ok := both("ticks.missed"); ok && b-a > t.MaxMissedTicksIncrease {
		critical("tick-uri fără decizie pe meci: %.1f → %.1f", a, b)
	}
	if a, b, ok := both("api.error_pct"); ok && b-a > t.MaxAPIErrorPctIncrease {
		critical("erori API (fără oferte): %.2f%% → %.2f%%", a, b)
	}
	for _, m := range []struct{ key, label string }{{"decision.compute_p95", "calculul deciziei pe tick, p95 (ms)"}, {"decision.auction_p95", "decizia de licitație, p95 (ms)"}} {
		if a, b, ok := both(m.key); ok && b > t.DecisionFloorMs && b > a*t.MaxDecisionFactor {
			warn("%s: %.2f → %.2f", m.label, a, b)
		}
	}
	if a, b, ok := both("mem.rss_peak_mb"); ok && b > a*t.MaxMemoryFactor {
		warn("memorie rezidentă de vârf (MB): %.0f → %.0f", a, b)
	}
	if a, b, ok := both("mem.heap_growth_mb"); ok && b > t.MaxHeapGrowthMB && b > a {
		warn("creșterea memoriei în meci (MB): %.1f → %.1f", a, b)
	}
	if a, b, ok := both("contracts.loss_est"); ok && b-a > t.ContractLossFloor && b > a*t.MaxContractLossFactor {
		warn("bani pierduți pe contracte (estimat): %.0f → %.0f", a, b)
	}
	if a, b, ok := both("inventory.overflow_est"); ok && b-a > t.OverflowFloor && b > a*t.MaxOverflowFactor {
		warn("marfă care n-a încăput (estimat): %.0f → %.0f", a, b)
	}

	share := 0.0
	if len(diffs) > 0 {
		share = float64(c.Better) / float64(len(diffs))
	}
	switch {
	case len(c.Regressions) > 0:
		c.Verdict = verdictRejects
	case len(diffs) < t.MinPairs:
		c.Verdict = verdictFew
	case c.MedianDiff >= t.MinGainPct && share >= t.MinBetterShare:
		c.Verdict = verdictBetter
	case c.MedianDiff <= -t.MinGainPct && share <= 1-t.MinBetterShare:
		c.Verdict = verdictWorse
	default:
		c.Verdict = verdictUnclear
	}
	return c
}

// ThreeRounds adună câte trei meciuri, ca la clasamentul pe trei runde: scorurile
// se adună, iar statutul este cel mai rău dintre cele trei.
type ThreeRounds struct {
	Groups    int     `json:"groups"`
	MeanTotal float64 `json:"meanTotal"`
	Qualified float64 `json:"qualifiedPct"`
}

func threeRounds(r *Run, variant int) ThreeRounds {
	type entry struct {
		total float64
		ok    bool
	}
	var played [][]entry // per meci, boții variantei în ordinea locurilor
	for _, m := range r.Matches {
		if m.Error != "" {
			continue
		}
		var row []entry
		for _, b := range m.Bots {
			if b.Variant == variant {
				row = append(row, entry{b.Values["score"], b.Status == "OK"})
			}
		}
		if len(row) > 0 {
			played = append(played, row)
		}
	}
	var totals []float64
	groups, qualified := 0, 0
	for g := 0; g+3 <= len(played); g += 3 {
		groups++
		width := min(len(played[g]), len(played[g+1]), len(played[g+2]))
		for k := range width {
			a, b, c := played[g][k], played[g+1][k], played[g+2][k]
			totals = append(totals, a.total+b.total+c.total)
			if a.ok && b.ok && c.ok {
				qualified++
			}
		}
	}
	if len(totals) == 0 {
		return ThreeRounds{}
	}
	return ThreeRounds{groups, mean(totals), 100 * float64(qualified) / float64(len(totals))}
}

// ranking ordonează variantele: întâi calificarea, apoi mediana, apoi cel mai slab.
func ranking(all []Stats) []Stats {
	sorted := slices.Clone(all)
	slices.SortStableFunc(sorted, func(a, b Stats) int {
		for _, pair := range [][2]float64{{a.Qualification, b.Qualification}, {a.Completion, b.Completion},
			{a.Median, b.Median}, {a.Worst, b.Worst}} {
			if pair[0] > pair[1] {
				return -1
			}
			if pair[0] < pair[1] {
				return 1
			}
		}
		return 0
	})
	return sorted
}
