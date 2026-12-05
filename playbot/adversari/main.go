// Command adversari pornește unul sau mai mulți adversari de test, într-un singur
// proces. Comportamentele sunt descrise în README.md și în profiles/.
//
//	go run ./adversari --bot constant=<cheie> --bot lunetist=<cheie>
//
// Cu --echipe N pregătește singur un meci pe serverul local (hartă, echipe, joc),
// pornește N−1 adversari și dă drumul la licitație când se conectează și botul nostru.
//
//	go run ./adversari --echipe 20
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"sync"
	"time"

	"github.com/hackathon/playbot/internal/client"
)

type entry struct{ profile, key string }

// entries adună opțiunile --bot repetate.
type entries []entry

func (e *entries) String() string { return fmt.Sprint(len(*e)) }

func (e *entries) Set(value string) error {
	profile, key, ok := strings.Cut(value, "=")
	if !ok || profile == "" || key == "" {
		return fmt.Errorf("forma este profil=cheie")
	}
	*e = append(*e, entry{profile, key})
	return nil
}

// writeKeys scrie câte o linie „cheie echipă” pentru fiecare echipă rezervată.
func writeKeys(path string, teams []team) error {
	var out strings.Builder
	for _, t := range teams {
		fmt.Fprintf(&out, "%s %s\n", t.ApiKey, t.Name)
	}
	return os.WriteFile(path, []byte(out.String()), 0o600)
}

// writeRoles scrie ce profil joacă fiecare echipă adversă.
func writeRoles(path string, roles []team) error {
	var out strings.Builder
	for _, t := range roles {
		fmt.Fprintf(&out, "%s\t%s\n", t.Name, t.ApiKey)
	}
	return os.WriteFile(path, []byte(out.String()), 0o644)
}

// contractLimit este durata pe care o cere un profil cu strategie: a lui, dar cel
// mult limita serverului (implicit 10% din meci). Dacă ghicim greșit, refuzul o spune.
func contractLimit(wanted, ticks int, fraction float64) int {
	if fraction <= 0 {
		fraction = 0.1
	}
	return min(wanted, max(2, int(float64(ticks)*fraction)))
}

func main() {
	server := flag.String("server", "http://localhost:8080", "adresa serverului")
	var list entries
	flag.Var(&list, "bot", "profil=cheie; se poate repeta. Profiluri: "+strings.Join(profileNames(), ", "))
	var cfg matchConfig
	flag.IntVar(&cfg.teams, "echipe", 0, "pregătește un meci cu atâtea echipe, cu tot cu a noastră")
	flag.IntVar(&cfg.outposts, "avanposturi", 40, "avanposturi pe harta de test (cu --echipe)")
	flag.StringVar(&cfg.myTeam, "echipa-mea", "Team Alpha", "echipa botului nostru (cu --echipe)")
	flag.IntVar(&cfg.ticks, "ticks", 300, "tick-uri de joc (cu --echipe)")
	flag.IntVar(&cfg.tickMs, "tick-ms", 500, "durata unui tick în ms (cu --echipe)")
	flag.IntVar(&cfg.roundSec, "runda", 5, "secunde pe rundă de licitație (cu --echipe)")
	flag.IntVar(&cfg.startMoney, "bani", 100000, "cash de pornire (cu --echipe)")
	flag.IntVar(&cfg.reserved, "rezervate", 0, "echipe lăsate altor boți de-ai noștri, ca să comparăm variante (cu --echipe)")
	flag.Uint64Var(&cfg.mapSeed, "harta-seed", 0, "altă hartă de test; 0 = cea obișnuită (cu --echipe)")
	flag.IntVar(&cfg.population, "populatie", 0, "locuitori de echipă; 0 = 335 (cu --echipe)")
	flag.Float64Var(&cfg.capacity, "capacitate", 0, "capacitatea forajelor față de populație; 0 = 1,875 (cu --echipe)")
	flag.Float64Var(&cfg.contractFraction, "fractie-contract", 0, "durata maximă a contractului ca parte din meci; 0 = a serverului")
	flag.IntVar(&cfg.overlap, "suprapunere", 0, "unul din atâtea avanposturi e în două zone (1 = toate); 0 = ca de obicei (cu --echipe)")
	flag.StringVar(&cfg.archetype, "arhetip", "", "economia hărții (cu --echipe): "+strings.Join(archetypeNames(), ", ")+"; gol = harta obișnuită")
	roleFile := flag.String("roluri", "", "fișierul în care se scrie „echipă<tab>profil” pentru fiecare adversar")
	fill := flag.String("profiluri", "", "profilurile care ocupă locurile, cu virgulă (cu --echipe); gol = "+strings.Join(profileNames(), ","))
	keyFile := flag.String("chei", "", "fișierul în care se scriu cheile echipelor rezervate")
	secret := flag.String("admin-secret", "changeme-local", "secretul de administrare al serverului local")
	variation := flag.Float64("variatie", 0.25, "cât diferă adversarii de profil (0 = deloc, maxim 0.9)")
	seed := flag.Uint64("seed", 0, "sămânța variației; 0 = alta la fiecare rulare")
	flag.Parse()
	if *variation < 0 || *variation > 0.9 {
		fmt.Fprintln(os.Stderr, "--variatie trebuie să fie între 0 și 0.9")
		os.Exit(2)
	}
	if *seed == 0 {
		*seed = uint64(time.Now().UnixNano())%1_000_000 + 1
	}

	if (len(list) == 0) == (cfg.teams == 0) || cfg.teams == 1 || cfg.teams > 31 {
		fmt.Fprintln(os.Stderr, "dați fie --echipe N (2–31), fie --bot profil=cheie; profiluri:", strings.Join(profileNames(), ", "))
		os.Exit(2)
	}

	if cfg.reserved < 0 || (cfg.reserved > 0 && (cfg.reserved >= cfg.teams || *keyFile == "")) {
		fmt.Fprintln(os.Stderr, "--rezervate merge doar cu --echipe și --chei, și trebuie să fie mai mic decât numărul de echipe")
		os.Exit(2)
	}

	if cfg.archetype != "" {
		if _, err := findArchetype(cfg.archetype); err != nil || cfg.overlap > 0 {
			if err == nil {
				err = fmt.Errorf("--arhetip își stabilește singur zonele; nu merge cu --suprapunere")
			}
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	var prepared *match
	control := newAdmin(*server, *secret)
	if cfg.teams > 0 {
		names := profileNames()
		if *fill != "" {
			names = strings.Split(*fill, ",")
		}
		m, err := control.prepare(ctx, cfg, names)
		if err != nil {
			slog.Error("nu am putut pregăti meciul", "err", err)
			os.Exit(1)
		}
		prepared, list = m, m.opponents
		// Înaintea cheilor: bench așteaptă cheile, apoi citește rolurile.
		if *roleFile != "" {
			if err := writeRoles(*roleFile, m.roles); err != nil {
				slog.Error("nu am putut scrie rolurile", "err", err)
				os.Exit(1)
			}
		}
		if *keyFile != "" {
			if err := writeKeys(*keyFile, m.reserved); err != nil {
				slog.Error("nu am putut scrie cheile", "err", err)
				os.Exit(1)
			}
		}
	}

	// Lungimea meciului o știm din pregătire sau doar dacă --ticks e dat explicit.
	matchTicks := 0
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "ticks" {
			matchTicks = cfg.ticks
		}
	})
	if prepared != nil {
		matchTicks = cfg.ticks
	}

	// Citim toate profilurile înainte de a porni, ca o greșeală să se vadă imediat.
	bots := make([]*bot, len(list))
	for i, e := range list {
		profile, err := loadProfile(e.profile)
		if err != nil {
			slog.Error("profil greșit", "err", err)
			os.Exit(2)
		}
		name := e.profile
		if prepared != nil {
			name = fmt.Sprintf("%s%02d %s", opponentPrefix, i+1, e.profile)
		}
		bots[i] = newBot(vary(profile, *variation, *seed, i+1), client.New(*server, e.key), slog.With("adversar", name))
		bots[i].variation, bots[i].seed, bots[i].number = *variation, *seed, i+1
		bots[i].matchTicks = matchTicks
		if profile.Supply.Strategy != "" && matchTicks > 0 {
			bots[i].maxDuration = contractLimit(bots[i].maxDuration, matchTicks, cfg.contractFraction)
		}
	}
	slog.Info("variație adversari; același --seed repetă valorile", "seed", *seed, "variatie", *variation)

	var wg sync.WaitGroup
	for _, b := range bots {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := b.run(ctx); err != nil {
				b.log.Error("adversar oprit", "err", err)
			}
		}()
	}
	if prepared != nil {
		if err := control.startWhenReady(ctx, prepared); err != nil && ctx.Err() == nil {
			slog.Error("nu am putut porni licitația", "err", err)
			stop()
		}
	}
	wg.Wait()
}
