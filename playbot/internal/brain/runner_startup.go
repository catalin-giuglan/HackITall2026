package brain

import (
	"context"
	"log/slog"
	"regexp"
	"time"

	"github.com/hackathon/playbot/internal/client"
)

// Pornirea: cine suntem și cum arată harta.

// La pornire serverul poate răspunde greu (abia pornit, toate echipele intră
// deodată). Un bot închis aici nu mai joacă, așa că reîncercăm până merge.
var startupPause = time.Second // variabilă doar pentru teste

const startupTimeout = 10 * time.Second // mai răbdător decât în timpul meciului

var refusedKey = regexp.MustCompile(`: HTTP (401|403) `)

// connect citește echipa și harta. Renunță doar la oprirea botului sau când
// serverul nu acceptă cheia, fiindcă atunci reîncercarea nu ajută.
func (r *Runner) connect(ctx context.Context) (*client.TeamInfo, error) {
	for attempt := 1; ; attempt++ {
		me, err := r.hello(ctx)
		if err == nil {
			return me, nil
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if refusedKey.MatchString(err.Error()) {
			return nil, err
		}
		slog.Warn("pornire eșuată, reîncercăm", "incercare", attempt, "err", err)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(startupPause):
		}
	}
}

// hello este o singură încercare de conectare.
func (r *Runner) hello(ctx context.Context) (*client.TeamInfo, error) {
	c, cancel := context.WithTimeout(ctx, startupTimeout)
	defer cancel()
	me, err := r.Client.GetMe(c)
	if err != nil {
		return nil, err
	}
	r.World.MyName, r.World.Cash = me.TeamName, me.Balance
	return me, r.loadMap(ctx)
}

func (r *Runner) loadMap(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	m, err := LoadMap(ctx, r.Client)
	if err != nil {
		return err
	}
	r.World.Map, r.World.Suppliers, r.loaded = m, m.Suppliers, true
	return nil
}
