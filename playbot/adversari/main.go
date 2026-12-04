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
	secret := flag.String("admin-secret", "changeme-local", "secretul de administrare al serverului local")
	flag.Parse()

	if (len(list) == 0) == (cfg.teams == 0) || cfg.teams == 1 || cfg.teams > 31 {
		fmt.Fprintln(os.Stderr, "dați fie --echipe N (2–31), fie --bot profil=cheie; profiluri:", strings.Join(profileNames(), ", "))
		os.Exit(2)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	var prepared *match
	control := newAdmin(*server, *secret)
	if cfg.teams > 0 {
		m, err := control.prepare(ctx, cfg, profileNames())
		if err != nil {
			slog.Error("nu am putut pregăti meciul", "err", err)
			os.Exit(1)
		}
		prepared, list = m, m.opponents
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
		bots[i] = newBot(profile, client.New(*server, e.key), slog.With("adversar", name))
	}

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
