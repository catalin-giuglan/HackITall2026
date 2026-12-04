// Command adversari pornește unul sau mai mulți adversari de test, într-un singur
// proces. Comportamentele sunt descrise în README.md și în profiles/.
//
//	go run ./adversari --bot constant=<cheie> --bot lunetist=<cheie>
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
	flag.Parse()

	if len(list) == 0 {
		fmt.Fprintln(os.Stderr, "dați cel puțin un --bot profil=cheie; profiluri:", strings.Join(profileNames(), ", "))
		os.Exit(2)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// Citim toate profilurile înainte de a porni, ca o greșeală să se vadă imediat.
	bots := make([]*bot, len(list))
	for i, e := range list {
		profile, err := loadProfile(e.profile)
		if err != nil {
			slog.Error("profil greșit", "err", err)
			os.Exit(2)
		}
		bots[i] = newBot(profile, client.New(*server, e.key), slog.With("adversar", e.profile))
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
	wg.Wait()
}
