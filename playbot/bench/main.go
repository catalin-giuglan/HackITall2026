// Command bench compară versiuni ale botului în meciuri locale, pe servere pe
// care și le pornește singur (doar pe 127.0.0.1). Descriere în README.md.
//
//	go run ./bench snapshot v1
//	go run ./bench run --profil standard --variante v1,curent
//	go run ./bench report bench/results/<rulare>
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Config descrie o rulare; împreună cu variantele spune ce se poate compara.
type Config struct {
	Profile  string   `json:"profile"`
	Mode     string   `json:"mode"` // "mixt" sau "separat"
	Teams    int      `json:"teams"`
	Outposts int      `json:"outposts"`
	Ticks    int      `json:"ticks"`
	TickMs   int      `json:"tickMs"`
	RoundSec int      `json:"roundSec"`
	Money    int      `json:"startingBalance"`
	Copies   int      `json:"copies"` // boți din fiecare variantă într-un meci mixt
	Matches  int      `json:"matches"`
	MapSeeds []uint64 `json:"mapSeeds"`
	Seed     uint64   `json:"seed"`

	OpponentVariation float64 `json:"opponentVariation"`
	Population        int     `json:"population,omitempty"`
	Capacity          float64 `json:"capacity,omitempty"`
	ContractFraction  float64 `json:"contractFraction,omitempty"`
	// Unul din atâtea avanposturi e în două zone; 0 = cât are harta obișnuită.
	Overlap int `json:"overlap,omitempty"`
	// Economia hărții (adversari/harti.go); "" = harta obișnuită.
	Archetype string `json:"archetype,omitempty"`

	Latency  time.Duration `json:"latencyNs"` // întârziere dus-întors adăugată boților noștri
	CutSSE   time.Duration `json:"cutSseNs"`  // la cât timp le tăiem fluxul de evenimente
	Parallel int           `json:"parallel"`
	Tests    bool          `json:"tests"`
	Micro    bool          `json:"micro"`

	// Cu --mediu: un singur candidat contra acestor rivali, câte unul pe loc.
	Field  string   `json:"field,omitempty"`
	Rivals []string `json:"rivals,omitempty"`
	// Profilurile de adversari de pe locurile rămase; gol = cele implicite.
	Opponents []string `json:"opponents,omitempty"`
}

// profileConfig întoarce valorile de pornire ale unui profil. Hărțile 0 și 1
// sunt pentru reglaj; cele de la 101 în sus doar pentru validarea finală.
func profileConfig(name string) (Config, error) {
	c := Config{Profile: name, Mode: "mixt", Teams: 20, Outposts: 40, Ticks: 150, TickMs: 500, RoundSec: 3,
		Money: 100000, Copies: 5, Matches: 6, MapSeeds: []uint64{0, 1}, Seed: 1,
		OpponentVariation: 0.25, Parallel: 1, Micro: true}
	switch name {
	case "rapid":
		c.Teams, c.Outposts, c.Ticks, c.Copies, c.Matches, c.MapSeeds, c.Tests = 6, 12, 60, 2, 1, []uint64{0}, true
	case "standard":
	case "extins":
		c.Ticks, c.RoundSec, c.Matches, c.MapSeeds = 300, 5, 12, []uint64{0, 1, 2, 3}
		c.Latency, c.CutSSE = 80*time.Millisecond, 45*time.Second
	case "validare":
		c.Ticks, c.RoundSec, c.Matches, c.MapSeeds = 300, 5, 9, []uint64{101, 102, 103}
	default:
		return c, fmt.Errorf("profil necunoscut %q (rapid, standard, extins, validare)", name)
	}
	return c, nil
}

func parseRun(args []string) (Config, []string, runOptions, error) {
	var o runOptions
	// Profilul se citește întâi: celelalte opțiuni îi schimbă valorile.
	name := "rapid"
	for i, a := range args {
		a = strings.TrimLeft(a, "-")
		if value, ok := strings.CutPrefix(a, "profil="); ok {
			name = value
		} else if a == "profil" && i+1 < len(args) {
			name = args[i+1]
		}
	}
	c, err := profileConfig(name)
	if err != nil {
		return c, nil, o, err
	}

	f := flag.NewFlagSet("run", flag.ContinueOnError)
	f.String("profil", name, "rapid, standard, extins sau validare")
	fieldList := f.String("mediu", "", "un singur candidat contra unui câmp de rivali: slab, v1, amestec, puternic, necunoscut, amenintare, contra-<profil>, mai multe cu virgulă sau toate")
	variants := f.String("variante", "curent", "versiuni separate prin virgulă; prima e referința. nume sau \"nume:--opțiuni mybot\"")
	f.StringVar(&c.Mode, "mod", c.Mode, "mixt (variantele joacă în același meci) sau separat (câte un bot pe meci)")
	f.IntVar(&c.Teams, "echipe", c.Teams, "echipe în meci")
	f.IntVar(&c.Outposts, "avanposturi", c.Outposts, "avanposturi pe hartă")
	f.IntVar(&c.Ticks, "ticks", c.Ticks, "tick-uri de joc")
	f.IntVar(&c.TickMs, "tick-ms", c.TickMs, "durata unui tick (minim 500)")
	f.IntVar(&c.RoundSec, "runda", c.RoundSec, "secunde pe rundă de licitație")
	f.IntVar(&c.Money, "bani", c.Money, "cash de pornire")
	f.IntVar(&c.Copies, "copii", c.Copies, "boți din fiecare variantă într-un meci mixt")
	f.IntVar(&c.Matches, "meciuri", c.Matches, "număr de meciuri (în modul separat: pe variantă)")
	f.Uint64Var(&c.Seed, "seed", c.Seed, "sămânța boților și a adversarilor")
	seeds := f.String("harti", "", "semințe de hartă separate prin virgulă (0 = harta obișnuită)")
	f.Float64Var(&c.OpponentVariation, "variatie-adversari", c.OpponentVariation, "cât diferă adversarii de profil")
	f.IntVar(&c.Population, "populatie", 0, "locuitori de echipă; 0 = 335")
	f.Float64Var(&c.Capacity, "capacitate", 0, "capacitatea forajelor față de populație; 0 = 1,875")
	f.Float64Var(&c.ContractFraction, "fractie-contract", 0, "durata maximă a contractului ca parte din meci; 0 = a serverului")
	f.IntVar(&c.Overlap, "suprapunere", 0, "unul din atâtea avanposturi e în două zone (1 = toate); 0 = ca de obicei")
	f.DurationVar(&c.Latency, "latenta", c.Latency, "întârziere dus-întors pentru boții noștri, de ex. 80ms")
	f.DurationVar(&c.CutSSE, "taie-sse", c.CutSSE, "la cât timp li se taie fluxul de evenimente, de ex. 45s")
	f.IntVar(&c.Parallel, "paralel", c.Parallel, "meciuri simultane; peste 1 strică puțin timpii măsurați")
	f.BoolVar(&c.Tests, "teste", c.Tests, "rulează și go vet + go test")
	f.BoolVar(&c.Micro, "micro", c.Micro, "rulează și microbenchmark-urile")
	f.StringVar(&o.serverJar, "server-jar", "", "jar de server gata construit")
	f.StringVar(&o.java, "java", "", "executabilul java (25+)")
	f.StringVar(&o.maven, "mvn", "", "executabilul maven, pentru construit serverul")
	f.StringVar(&o.thresholds, "praguri", "", "fișier JSON cu pragurile de regresie")
	f.StringVar(&o.note, "nota", "", "ce ați schimbat; apare în raport și istoric")
	f.StringVar(&c.Archetype, "arhetip", "", "economia hărții: "+strings.Join(archetypeNames, ", ")+"; gol = harta obișnuită")
	if err := f.Parse(args); err != nil {
		return c, nil, o, err
	}
	if f.NArg() > 0 {
		return c, nil, o, fmt.Errorf("argumente în plus: %q (lista de variante se scrie fără spații sau între ghilimele)", f.Args())
	}
	if o.fields, err = parseFields(*fieldList); err != nil {
		return c, nil, o, err
	}
	if len(o.fields) > 0 {
		c.Mode, o.mapsGiven = "separat", *seeds != ""
	}
	if *seeds != "" {
		c.MapSeeds = nil
		for _, s := range strings.Split(*seeds, ",") {
			n, err := strconv.ParseUint(strings.TrimSpace(s), 10, 64)
			if err != nil {
				return c, nil, o, fmt.Errorf("--harti: %w", err)
			}
			c.MapSeeds = append(c.MapSeeds, n)
		}
	}
	var specs []string
	for _, v := range strings.Split(*variants, ",") {
		if v = strings.TrimSpace(v); v != "" {
			specs = append(specs, v)
		}
	}
	return c, specs, o, c.check(specs)
}

// check respinge combinațiile care n-ar da un meci valid și ajustează numărul de copii.
func (c *Config) check(specs []string) error {
	seen := make(map[string]bool)
	for _, s := range specs {
		if seen[s] {
			return fmt.Errorf("varianta %q apare de două ori", s)
		}
		seen[s] = true
	}
	switch {
	case c.Archetype != "" && !slices.Contains(archetypeNames, c.Archetype):
		return fmt.Errorf("--arhetip necunoscut %q (%s)", c.Archetype, strings.Join(archetypeNames, ", "))
	case c.Archetype != "" && c.Overlap > 0:
		return fmt.Errorf("--arhetip nu merge cu --suprapunere")
	case len(specs) == 0:
		return fmt.Errorf("--variante este goală")
	case c.Mode != "mixt" && c.Mode != "separat":
		return fmt.Errorf("--mod este mixt sau separat")
	case c.Teams < 2 || c.Teams > 31:
		return fmt.Errorf("--echipe între 2 și 31")
	case c.TickMs < 500:
		return fmt.Errorf("serverul cere --tick-ms de cel puțin 500")
	case c.Matches < 1 || c.Copies < 1 || c.Parallel < 1 || len(c.MapSeeds) == 0:
		return fmt.Errorf("--meciuri, --copii, --paralel și --harti trebuie să fie pozitive")
	case c.Mode == "mixt" && len(specs) > c.Teams:
		return fmt.Errorf("mai multe variante decât echipe")
	}
	if c.Mode == "separat" {
		c.Copies = 1
	} else if c.Copies*len(specs) > c.Teams {
		c.Copies = c.Teams / len(specs)
	}
	return nil
}

// root este directorul playbot.
func root() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		for _, candidate := range []string{dir, filepath.Join(dir, "playbot")} {
			if _, err := os.Stat(filepath.Join(candidate, "bench", "main.go")); err == nil {
				return candidate, nil
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("rulați din directorul playbot")
		}
		dir = parent
	}
}

const usage = `folosire:
  go run ./bench snapshot <nume> [--nota "..."]    păstrează versiunea curentă
  go run ./bench run [--profil rapid] [--variante v1,curent] [alte opțiuni]
  go run ./bench report <director> [--praguri f.json]   reface raportul
  go run ./bench cauta [--scenarii 24]             caută scenarii în care botul merge prost
  go run ./bench list                               versiunile păstrate
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	dir, err := root()
	if err == nil {
		args := os.Args[2:]
		switch os.Args[1] {
		case "snapshot":
			err = snapshot(ctx, dir, args)
		case "list":
			err = list(dir)
		case "run":
			var c Config
			var specs []string
			var o runOptions
			if c, specs, o, err = parseRun(args); err == nil {
				if len(o.fields) > 0 {
					err = runFields(ctx, dir, c, specs, o)
				} else {
					_, err = run(ctx, dir, c, specs, o)
				}
			}
		case "cauta":
			err = searchCommand(ctx, dir, args)
		case "report":
			err = reportCommand(dir, args)
		default:
			err = fmt.Errorf("comandă necunoscută %q\n%s", os.Args[1], usage)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "bench:", err)
		stop()
		os.Exit(1)
	}
}
