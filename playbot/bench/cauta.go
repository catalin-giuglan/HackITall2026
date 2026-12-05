// Căutarea de scenarii: din o sămânță alege combinații arhetip × hartă × foraje ×
// bani × mediu, joacă un meci cu botul nostru în fiecare și le ordonează după cât
// de prost am ieșit. Fiecare rând are comanda care îl rejoacă.
//
//	go run ./bench cauta --scenarii 24 --paralel 3
//	go run ./bench cauta --reia bench/results/<data>-cauta --cele-mai-rele 5
package main

import (
	"cmp"
	"context"
	"encoding/csv"
	"flag"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hackathon/playbot/internal/brain"
	"github.com/hackathon/playbot/internal/telemetry"
)

// archetypeNames trebuie să fie cele din adversari/harti.go (verificat în teste).
var archetypeNames = []string{"echilibrat", "metropola", "saracie-de-premium", "coridor", "insule", "gatuire",
	"inegal", "rafturi-mici", "pustiu", "foraje-fragmentate", "foraj-scump", "retea"}

const (
	// heldOutSeed: semințele de hartă de aici în sus nu se folosesc niciodată în
	// căutare; sunt pentru verificarea finală.
	heldOutSeed = 900
	premium     = 1.4 // calitatea de la care un avanpost e „premium”
	usualMap    = "implicit"
)

// usableSeed spune dacă o sămânță de hartă poate intra în căutare. 101–103 sunt
// deja ținute deoparte de profilul validare și de mediul necunoscut.
func usableSeed(s uint64) bool { return s > 0 && s < heldOutSeed && (s < 101 || s > 103) }

// Scenario este tot ce alege căutarea pentru un meci.
type Scenario struct {
	ID        int     `json:"id"`
	Archetype string  `json:"archetype"` // "" = harta obișnuită
	MapSeed   uint64  `json:"mapSeed"`
	Seed      uint64  `json:"seed"` // adversari și bot
	Capacity  float64 `json:"capacity"`
	Money     int     `json:"money"`
	Field     string  `json:"field"`
	Origin    int     `json:"origin,omitempty"` // la reluare: din ce scenariu vine
}

type searchSettings struct {
	Ticks    int    `json:"ticks"`
	TickMs   int    `json:"tickMs"`
	RoundSec int    `json:"roundSec"`
	Spec     string `json:"variant"`
}

func (s Scenario) name() string { return cmp.Or(s.Archetype, usualMap) }

// command este comanda (din playbot) care rejoacă scenariul. Ordinea la licitație o
// trage serverul, deci meciul nu iese identic.
func (s Scenario) command(set searchSettings) string {
	args := []string{"--profil", "standard", "--mediu", s.Field}
	if s.Archetype != "" {
		args = append(args, "--arhetip", s.Archetype)
	}
	args = append(args, "--harti", strconv.FormatUint(s.MapSeed, 10), "--seed", strconv.FormatUint(s.Seed, 10),
		"--capacitate", fmt.Sprint(s.Capacity), "--bani", strconv.Itoa(s.Money),
		"--ticks", strconv.Itoa(set.Ticks), "--tick-ms", strconv.Itoa(set.TickMs), "--runda", strconv.Itoa(set.RoundSec),
		"--meciuri", "1", "--micro=false", "--variante", set.Spec)
	return "go run ./bench run " + strings.Join(quoted(args), " ")
}

// config este configurația pe care o dă și comanda de mai sus.
func (s Scenario) config(set searchSettings) (Config, error) {
	c, err := profileConfig("standard")
	if err != nil {
		return c, err
	}
	c.Ticks, c.TickMs, c.RoundSec, c.Money, c.Capacity = set.Ticks, set.TickMs, set.RoundSec, s.Money, s.Capacity
	c.MapSeeds, c.Seed, c.Matches, c.Micro, c.Archetype = []uint64{s.MapSeed}, s.Seed, 1, false, s.Archetype
	f, err := findField(s.Field)
	if err != nil {
		return c, err
	}
	c = f.apply(c, true)
	return c, c.check([]string{set.Spec})
}

// balancedPick întinde nivelurile pe n locuri în blocuri amestecate: în fiecare bloc
// apare fiecare nivel, deci niciunul nu rămâne pe dinafară.
func balancedPick[T any](random *rand.Rand, levels []T, n int) []T {
	var out []T
	for len(out) < n {
		for _, i := range random.Perm(len(levels)) {
			out = append(out, levels[i])
		}
	}
	return out[:n]
}

func newMapSeed(random *rand.Rand, used map[uint64]bool) uint64 {
	for {
		if s := 1 + random.Uint64N(heldOutSeed-1); usableSeed(s) && !used[s] {
			used[s] = true
			return s
		}
	}
}

// sample alege stratificat n scenarii; aceeași sămânță dă aceleași scenarii.
func sample(seed uint64, n int, archetypes, fields []string, capacities []float64, money []int) []Scenario {
	random := rand.New(rand.NewPCG(seed, 0xca07a))
	a := balancedPick(random, archetypes, n)
	f := balancedPick(random, fields, n)
	c := balancedPick(random, capacities, n)
	m := balancedPick(random, money, n)
	used := map[uint64]bool{}
	var all []Scenario
	for i := range n {
		s := Scenario{ID: i + 1, Archetype: a[i], Field: f[i], Capacity: c[i], Money: m[i],
			MapSeed: newMapSeed(random, used), Seed: 1 + random.Uint64N(100000)}
		if s.Archetype == usualMap {
			s.Archetype = ""
		}
		// Gâtuirea înseamnă foraje puține: nu-i schimbăm capacitatea.
		if s.Archetype == "gatuire" {
			s.Capacity = 0
		}
		all = append(all, s)
	}
	return all
}

// mutate rejoacă cele mai rele scenarii pe alte hărți, restul rămânând la fel.
func mutate(seed uint64, previous []searchResult, worst, seeds int) []Scenario {
	random := rand.New(rand.NewPCG(seed, 0x3a7a))
	used := map[uint64]bool{}
	var played []searchResult
	for _, r := range previous {
		used[r.MapSeed] = true
		if r.Error == "" {
			played = append(played, r)
		}
	}
	slices.SortStableFunc(played, worse)
	var all []Scenario
	for _, r := range played[:min(worst, len(played))] {
		for range seeds {
			s := r.Scenario
			s.ID, s.Origin, s.MapSeed = len(all)+1, r.ID, newMapSeed(random, used)
			all = append(all, s)
		}
	}
	return all
}

// searchResult este un scenariu jucat.
type searchResult struct {
	Scenario
	Command      string  `json:"command"`
	Error        string  `json:"error,omitempty"`
	Rank         int     `json:"rank"`
	Teams        int     `json:"teams"`
	Score        int64   `json:"score"`
	VsMedian     float64 `json:"scoreVsMedian"`
	VsTop        float64 `json:"scoreVsTop"`
	Status       string  `json:"status"`
	Done         bool    `json:"completed"`
	Outposts     int     `json:"outposts"`
	FirstQuality float64 `json:"firstQuality"` // 0 = necunoscut
	FirstRound   int     `json:"firstRound"`
	PremiumEarly int     `json:"premiumEarly"` // avanposturi premium în prima jumătate a licitației
	PremiumLate  int     `json:"premiumLate"`
	PremiumWon   int     `json:"premiumWon"`
	Stockout     float64 `json:"stockoutPct"`
	Activation   float64 `json:"activationPct"`
	Match        Match   `json:"match"`
}

// worse ordonează de la cel mai rău: neterminat sau necalificat, apoi locul, apoi
// scorul față de mediana meciului. Meciurile nejucate vin la sfârșit.
func worse(a, b searchResult) int {
	flag := func(bad bool) int {
		if bad {
			return 1
		}
		return 0
	}
	return cmp.Or(
		cmp.Compare(flag(a.Error != ""), flag(b.Error != "")),
		cmp.Compare(flag(!b.Done || b.Status != "OK"), flag(!a.Done || a.Status != "OK")),
		cmp.Compare(b.Rank, a.Rank),
		cmp.Compare(a.VsMedian, b.VsMedian),
		cmp.Compare(a.ID, b.ID))
}

// auctionFacts trage din rundele botului primul avanpost luat și când au ieșit cele
// premium (calitatea este estimarea botului; ordinea o alege serverul).
func (r *searchResult) auctionFacts(rounds []brain.RoundRecord) {
	for i, round := range rounds {
		if round.Won && r.FirstRound == 0 {
			r.FirstRound, r.FirstQuality = i+1, round.Quality
		}
		if round.Quality >= premium {
			if 2*i < len(rounds) {
				r.PremiumEarly++
			} else {
				r.PremiumLate++
			}
			if round.Won {
				r.PremiumWon++
			}
		}
	}
}

// summarizeMatch pune în rând ce s-a întâmplat în meciul din dir.
func summarizeMatch(s Scenario, set searchSettings, m Match, dir string) searchResult {
	r := searchResult{Scenario: s, Command: s.command(set), Error: m.Error, Match: m}
	if r.Error == "" && len(m.Bots) != 1 {
		r.Error = "meci fără rezultatul botului"
	}
	if r.Error != "" {
		return r
	}
	b := m.Bots[0]
	r.Rank, r.Teams, r.Score = int(b.Values["rank"]), len(m.Standings), int64(b.Values["score"])
	r.Status, r.Done, r.Outposts = b.Status, b.Done, int(b.Values["outposts"])
	r.Stockout, r.Activation = value(b, "inventory.stockout_pct"), value(b, "contracts.activation_pct")
	var scores []float64
	for _, t := range m.Standings {
		scores = append(scores, float64(t.Score))
	}
	if len(scores) > 0 {
		if mid := median(scores); mid > 0 {
			r.VsMedian = float64(r.Score) / mid
		}
		if top := slices.Max(scores); top > 0 {
			r.VsTop = float64(r.Score) / top
		}
	}
	var report telemetry.Report
	if readJSON(filepath.Join(dir, "metrics-00.json"), &report) == nil {
		r.auctionFacts(records[brain.RoundRecord](report, "rounds"))
	}
	return r
}

// value întoarce o măsurătoare a botului, sau -1 dacă lipsește.
func value(b Bot, key string) float64 {
	if v, ok := b.Values[key]; ok && !math.IsNaN(v) {
		return v
	}
	return -1
}

// searchFile este tot ce rămâne după o căutare (cautare.json).
type searchFile struct {
	Command     string         `json:"command"`
	Seed        uint64         `json:"searchSeed"`
	Settings    searchSettings `json:"settings"`
	Variant     Variant        `json:"variant"`
	Commit      string         `json:"commit"` // depozitul din care vin adversarii și hărțile
	Dirty       bool           `json:"dirty"`
	Environment Environment    `json:"environment"`
	Results     []searchResult `json:"results"`
}

func optional(v float64, format string) string {
	if v < 0 {
		return "—"
	}
	return fmt.Sprintf(format, v)
}

// writeSearch scrie tabelul Markdown și CSV, de la cel mai rău la cel mai bun.
func writeSearch(dir string, f searchFile) error {
	rows := slices.Clone(f.Results)
	slices.SortStableFunc(rows, worse)
	if err := writeJSON(filepath.Join(dir, "cautare.json"), f); err != nil {
		return err
	}

	header := []string{"id", "arhetip", "harta", "seed", "mediu", "capacitate", "bani", "loc", "echipe", "scor",
		"scor_fata_de_mediana", "scor_fata_de_primul", "status", "terminat", "avanposturi", "calitate_primul", "runda_primul",
		"premium_devreme", "premium_tarziu", "premium_luate", "raft_gol_pct", "activare_pct", "din_scenariul", "eroare", "comanda"}
	var table strings.Builder
	w := csv.NewWriter(&table)
	w.Write(header)
	var md strings.Builder
	fmt.Fprintf(&md, "# Căutare de scenarii\n\n- Comanda: `%s`\n- Bot: `%s` (commit `%s`, sha256 `%.12s`); depozit `%s`, modificări necomise: %v; server `%s`.\n- %d tick-uri × %d ms, runde de %d s, 20 de echipe, 40 de avanposturi.\n",
		f.Command, f.Variant.Label, f.Variant.Version.Commit, f.Variant.Version.SHA256, f.Commit, f.Dirty, f.Environment.ServerHash,
		f.Settings.Ticks, f.Settings.TickMs, f.Settings.RoundSec)
	fmt.Fprintf(&md, "- Un singur meci pe rând, iar ordinea la licitație e a serverului: un rând rău e o pistă de verificat, nu o dovadă.\n")
	fmt.Fprintf(&md, "- Premium = calitate estimată de bot ≥ %g în momentul rundei (se schimbă pe parcursul licitației); devreme/târziu = prima/a doua jumătate a licitației. Capacitate 0 = a arhetipului.\n\n", premium)
	md.WriteString("De la cel mai rău:\n\n| id | arhetip | hartă | mediu | cap. | bani | loc | scor | /mediană | /primul | calificare | avanp. | primul (calitate, runda) | premium devreme/târziu (luate) | raft gol % | activate % |\n|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|\n")

	type total struct{ n, rank, ratio float64 }
	totals := map[string]*total{}
	for _, r := range rows {
		w.Write([]string{strconv.Itoa(r.ID), r.name(), strconv.FormatUint(r.MapSeed, 10), strconv.FormatUint(r.Seed, 10), r.Field,
			fmt.Sprint(r.Capacity), strconv.Itoa(r.Money), strconv.Itoa(r.Rank), strconv.Itoa(r.Teams), strconv.FormatInt(r.Score, 10),
			fmt.Sprintf("%.3f", r.VsMedian), fmt.Sprintf("%.3f", r.VsTop), r.Status, strconv.FormatBool(r.Done), strconv.Itoa(r.Outposts),
			fmt.Sprintf("%.2f", r.FirstQuality), strconv.Itoa(r.FirstRound), strconv.Itoa(r.PremiumEarly), strconv.Itoa(r.PremiumLate),
			strconv.Itoa(r.PremiumWon), fmt.Sprintf("%.1f", r.Stockout), fmt.Sprintf("%.1f", r.Activation),
			strconv.Itoa(r.Origin), r.Error, r.Command})
		start := fmt.Sprintf("| %d | %s | %d | %s | %g | %d ", r.ID, r.name(), r.MapSeed, r.Field, r.Capacity, r.Money)
		if r.Error != "" {
			fmt.Fprintf(&md, "%s| EȘUAT: %s |\n", start, strings.ReplaceAll(r.Error, "|", "/"))
			continue
		}
		status := r.Status
		if !r.Done {
			status += ", neterminat"
		}
		first := "—"
		if r.FirstRound > 0 {
			first = fmt.Sprintf("%.2f, %d", r.FirstQuality, r.FirstRound)
		}
		fmt.Fprintf(&md, "%s| %d/%d | %d | %.2f | %.2f | %s | %d | %s | %d/%d (%d) | %s | %s |\n", start, r.Rank, r.Teams, r.Score,
			r.VsMedian, r.VsTop, status, r.Outposts, first, r.PremiumEarly, r.PremiumLate, r.PremiumWon,
			optional(r.Stockout, "%.1f"), optional(r.Activation, "%.1f"))
		t := totals[r.name()]
		if t == nil {
			t = &total{}
			totals[r.name()] = t
		}
		t.n, t.rank, t.ratio = t.n+1, t.rank+float64(r.Rank), t.ratio+r.VsMedian
	}

	md.WriteString("\n## Pe arhetip\n\n| arhetip | meciuri | loc mediu | scor/mediană mediu |\n|---|---|---|---|\n")
	var names []string
	for name := range totals {
		names = append(names, name)
	}
	slices.SortFunc(names, func(a, b string) int {
		return cmp.Or(cmp.Compare(totals[b].rank/totals[b].n, totals[a].rank/totals[a].n), cmp.Compare(a, b))
	})
	for _, name := range names {
		t := totals[name]
		fmt.Fprintf(&md, "| %s | %.0f | %.1f | %.2f |\n", name, t.n, t.rank/t.n, t.ratio/t.n)
	}
	md.WriteString("\n## Rejucare (din `playbot`)\n\n")
	for _, r := range rows {
		fmt.Fprintf(&md, "- %d: `%s`\n", r.ID, r.Command)
	}
	w.Flush()
	if err := os.WriteFile(filepath.Join(dir, "tabel.csv"), []byte(table.String()), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "TABEL.md"), []byte(md.String()), 0o644)
}

func parseList[T any](text string, parse func(string) (T, error)) ([]T, error) {
	var out []T
	for _, part := range strings.Split(text, ",") {
		v, err := parse(strings.TrimSpace(part))
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

type searchOptions struct {
	scenarios                 []Scenario
	settings                  searchSettings
	seed                      uint64
	parallel                  int
	planOnly                  bool
	serverJar, java, mavenCmd string
}

func parseSearch(args []string) (searchOptions, error) {
	var o searchOptions
	f := flag.NewFlagSet("cauta", flag.ContinueOnError)
	n := f.Int("scenarii", 24, "câte scenarii (fiecare e un meci)")
	f.Uint64Var(&o.seed, "seed", 1, "sămânța căutării: aceeași dă aceleași scenarii")
	archetypes := f.String("arhetipuri", usualMap+","+strings.Join(archetypeNames, ","), "din care se alege; "+usualMap+" = harta obișnuită")
	fieldList := f.String("campuri", "amenintare,pereche,amestec,v1", "mediile de adversari din care se alege (vezi --mediu)")
	capacities := f.String("capacitati", "0,0,1.2,2.5", "niveluri de capacitate a forajelor; 0 = a arhetipului; repetarea dă pondere")
	money := f.String("sume", "100000,100000,60000,150000", "niveluri de bani la start; repetarea dă pondere")
	f.IntVar(&o.settings.Ticks, "ticks", 500, "tick-uri de joc")
	f.IntVar(&o.settings.TickMs, "tick-ms", 500, "durata unui tick (minim 500)")
	f.IntVar(&o.settings.RoundSec, "runda", 3, "secunde pe rundă de licitație")
	f.StringVar(&o.settings.Spec, "varianta", competition, "botul căutat: versiune păstrată sau curent, ca la --variante")
	f.IntVar(&o.parallel, "paralel", 3, "meciuri simultane, cel mult 4")
	previous := f.String("reia", "", "directorul unei căutări: rejoacă cele mai rele scenarii pe alte hărți")
	worst := f.Int("cele-mai-rele", 5, "cu --reia: câte scenarii")
	seeds := f.Int("seminte", 2, "cu --reia: câte hărți noi pe scenariu")
	f.BoolVar(&o.planOnly, "doar-plan", false, "doar scrie comenzile scenariilor, fără să joace")
	f.StringVar(&o.serverJar, "server-jar", "", "jar de server gata construit")
	f.StringVar(&o.java, "java", "", "executabilul java (25+)")
	f.StringVar(&o.mavenCmd, "mvn", "", "executabilul maven, pentru construit serverul")
	if err := f.Parse(args); err != nil {
		return o, err
	}
	if f.NArg() > 0 {
		return o, fmt.Errorf("argumente în plus: %q (listele se scriu între ghilimele)", f.Args())
	}
	if o.parallel < 1 || o.parallel > 4 || *n < 1 || *worst < 1 || *seeds < 1 {
		return o, fmt.Errorf("--paralel între 1 și 4; --scenarii, --cele-mai-rele și --seminte pozitive")
	}

	if *previous != "" {
		var old searchFile
		if err := readJSON(filepath.Join(*previous, "cautare.json"), &old); err != nil {
			return o, fmt.Errorf("--reia: %w", err)
		}
		// Aceleași condiții de meci ca prima oară, ca rândurile să se poată compara.
		o.settings = old.Settings
		o.scenarios = mutate(o.seed, old.Results, *worst, *seeds)
	} else {
		known := func(name string) (string, error) {
			if name != usualMap && !slices.Contains(archetypeNames, name) {
				return "", fmt.Errorf("arhetip necunoscut %q", name)
			}
			return name, nil
		}
		a, err := parseList(*archetypes, known)
		if err != nil {
			return o, err
		}
		fields, err := parseList(*fieldList, func(name string) (string, error) {
			_, err := findField(name)
			// necunoscut e ținut deoparte, ca la --mediu.
			if name == "necunoscut" {
				err = fmt.Errorf("mediul necunoscut e ținut deoparte de căutare")
			}
			return name, err
		})
		if err != nil {
			return o, err
		}
		c, err := parseList(*capacities, func(s string) (float64, error) { return strconv.ParseFloat(s, 64) })
		if err != nil {
			return o, fmt.Errorf("--capacitati: %w", err)
		}
		m, err := parseList(*money, strconv.Atoi)
		if err != nil {
			return o, fmt.Errorf("--sume: %w", err)
		}
		o.scenarios = sample(o.seed, *n, a, fields, c, m)
	}
	if len(o.scenarios) == 0 {
		return o, fmt.Errorf("niciun scenariu de jucat")
	}
	for _, s := range o.scenarios {
		if _, err := s.config(o.settings); err != nil {
			return o, fmt.Errorf("scenariul %d: %w", s.ID, err)
		}
	}
	return o, nil
}

func searchCommand(ctx context.Context, dir string, args []string) error {
	o, err := parseSearch(args)
	if err != nil {
		return err
	}
	if o.planOnly {
		for _, s := range o.scenarios {
			fmt.Printf("%3d  %s\n", s.ID, s.command(o.settings))
		}
		return nil
	}

	out := filepath.Join(dir, "bench", "results", time.Now().Format("20060102-150405")+"-cauta")
	bin := filepath.Join(out, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		return err
	}
	defer os.RemoveAll(bin)
	file := searchFile{Command: "go run ./bench cauta " + strings.Join(quoted(args), " "), Seed: o.seed, Settings: o.settings,
		Environment: Environment{System: runtime.GOOS + "/" + runtime.GOARCH, CPUs: runtime.NumCPU()}}
	if head, err := output(ctx, dir, "git", "rev-parse", "--short", "HEAD"); err == nil {
		file.Commit = strings.TrimSpace(head)
	}
	if state, err := output(ctx, dir, "git", "status", "--porcelain", "--", "."); err == nil {
		file.Dirty = strings.TrimSpace(state) != ""
	}

	var tools runtimeTools
	if o.java != "" {
		tools.java, file.Environment.Java = o.java, "dat cu --java"
	} else if tools.java, file.Environment.Java, err = findJava(ctx); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(dir, "bench", ".cache"), 0o755); err != nil {
		return err
	}
	if o.serverJar != "" {
		if tools.jar, err = filepath.Abs(o.serverJar); err != nil {
			return err
		}
		sum, err := fileSHA256(tools.jar)
		if err != nil {
			return err
		}
		file.Environment.ServerHash = sum[:12]
	} else if tools.jar, file.Environment.ServerHash, err = serverJar(ctx, dir, tools.java, o.mavenCmd); err != nil {
		return err
	}
	built := map[string]Version{}
	if file.Variant, err = loadVariant(ctx, dir, o.settings.Spec, bin, 0, built); err != nil {
		return err
	}
	loaded := map[string]Variant{}
	rivals := func(specs []string) (out []Variant, err error) {
		for _, spec := range specs {
			v, ok := loaded[spec]
			if !ok {
				if v, err = loadVariant(ctx, dir, spec, bin, 100+len(loaded), built); err != nil {
					return nil, fmt.Errorf("rival %q: %w", spec, err)
				}
				loaded[spec] = v
			}
			out = append(out, v)
		}
		return out, nil
	}
	// Toate binarele se pregătesc înainte, ca o greșeală să se vadă imediat.
	configs := make([]Config, len(o.scenarios))
	fieldRivals := make([][]Variant, len(o.scenarios))
	for i, s := range o.scenarios {
		if configs[i], err = s.config(o.settings); err != nil {
			return err
		}
		if fieldRivals[i], err = rivals(configs[i].Rivals); err != nil {
			return err
		}
	}
	tools.adversaries = filepath.Join(bin, exe("adversari"))
	if err := goBuild(ctx, dir, tools.adversaries, "./adversari"); err != nil {
		return err
	}

	fmt.Printf("%d scenarii, %d în paralel, rezultate în %s\n", len(o.scenarios), o.parallel, out)
	var (
		wait  sync.WaitGroup
		mu    sync.Mutex
		slots = make(chan struct{}, o.parallel)
		saved error
	)
	for i, s := range o.scenarios {
		select {
		case slots <- struct{}{}:
		case <-ctx.Done():
		}
		if ctx.Err() != nil {
			break
		}
		wait.Add(1)
		go func() {
			defer wait.Done()
			defer func() { <-slots }()
			c := configs[i]
			own := tools
			own.rivals = fieldRivals[i]
			matchDir := filepath.Join(out, "matches", fmt.Sprintf("%03d", s.ID))
			fmt.Printf("scenariul %d/%d pornit: %s, hartă %d, mediu %s\n", s.ID, len(o.scenarios), s.name(), s.MapSeed, s.Field)
			m := playMatch(ctx, own, c, []Variant{file.Variant}, plans(c, 1)[0], matchDir)
			r := summarizeMatch(s, o.settings, m, matchDir)
			mu.Lock()
			defer mu.Unlock()
			file.Results = append(file.Results, r)
			if r.Error != "" {
				fmt.Printf("scenariul %d: EȘUAT: %s\n", s.ID, r.Error)
			} else {
				fmt.Printf("scenariul %d: %.0f s, loc %d/%d, scor %d, %s\n", s.ID, m.Seconds, r.Rank, r.Teams, r.Score, r.Status)
			}
			if err := writeSearch(out, file); err != nil { // salvăm pe parcurs
				saved = err
			}
		}()
	}
	wait.Wait()
	if saved != nil {
		return saved
	}
	fmt.Printf("\ntabel: %s\n", filepath.Join(out, "TABEL.md"))
	if ctx.Err() != nil {
		return fmt.Errorf("oprit înainte de final")
	}
	if !slices.ContainsFunc(file.Results, func(r searchResult) bool { return r.Error == "" }) {
		return fmt.Errorf("niciun meci nu s-a terminat")
	}
	return nil
}
