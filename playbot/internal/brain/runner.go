package brain

import (
	"context"
	"encoding/csv"
	"io"
	"log/slog"
	"time"

	"github.com/hackathon/playbot/internal/client"
	"github.com/hackathon/playbot/internal/telemetry"
)

// Runner leagă lumea de funcțiile de decizie și trimite cererile. Aici sunt
// starea lui și bucla principală; restul e în fișierele runner_*.go.
//
// Totul rulează într-o singură gorutină, care face două lucruri:
//   - procesează evenimentele serverului, pe măsură ce vin (handle);
//   - revede licitația la fiecare decisionPeriod (onAuction), pentru că oferta
//     se trimite aproape de finalul rundei, nu când vine un eveniment.

const (
	requestTimeout  = 3 * time.Second
	decisionPeriod  = 200 * time.Millisecond // cât de des revedem licitația
	defaultCooldown = 500 * time.Millisecond // dacă serverul nu o spune
	cooldownMargin  = 100 * time.Millisecond // peste pauza serverului dintre oferte
)

// Config sunt valorile pe care nu le putem citi de la server.
type Config struct {
	PlayingTicks     int       // 0 = necunoscută
	ContractDuration int       // durata cerută; scade singură dacă serverul o refuză
	Log              io.Writer // CSV pe tick și avanpost; poate fi nil

	Variation  float64 // variația aleatoare din licitație (luck.go); 0 = fără
	Seed       uint64  // sămânța ei
	IgnorePool bool    // nu compara avanpostul cu cele rămase (pool.go)

	Metrics *telemetry.Recorder // măsurători pentru benchmark; nil = fără
}

// Runner joacă un meci.
type Runner struct {
	Client *client.Client
	Config Config
	World  World

	loaded      bool // harta e citită pentru jocul curent
	played      bool // am văzut licitația sau tranzacționarea
	decidedTick int64
	maxDuration int

	// Licitație.
	seenRound   int64
	clockOffset time.Duration // ceasul nostru minus al serverului, plus întârzierea
	haveOffset  bool
	lastBid     time.Time
	rounds      int    // câte runde am văzut deschise
	luck        Luck   // abaterea rundei curente
	market      market // cât plătesc ceilalți (market.go)
	// blind: am pierdut runde (pornire sau reconectare în plină licitație), deci
	// nu știm câte au rămas nevândute și marja de siguranță e prea optimistă.
	blind bool

	// Tranzacționare.
	marketTick int64 // tick-ul pentru care am primit stocul
	stores     map[int64]*storeMemory
	pending    []pendingContract // trimise, încă nevăzute în instantaneu
	queue      QueuePremiums     // unde trebuie să oferim peste prețul de listă
	csv        *csv.Writer

	track tracker // doar pentru măsurători (metrics.go)
}

// storeMemory este ce ținem minte despre un avanpost între tick-uri.
type storeMemory struct {
	state    PriceState
	prices   map[string]int64 // sku -> ultimul preț trimis
	tick     int64            // tick-ul la care am notat valorile de mai jos
	stock    int
	incoming int
	forecast float64
}

type pendingContract struct {
	request client.ContractRequest
	tick    int64
}

// Run consumă evenimentele până la finalul meciului sau până la anularea ctx.
func (r *Runner) Run(ctx context.Context) error {
	me, err := r.connect(ctx)
	if err != nil {
		return err
	}
	r.loaded = false // o recitim la primul eveniment al jocului
	r.blind = r.World.Map.Phase == "AUCTION"
	r.decidedTick, r.marketTick = -1, -1
	r.maxDuration = max(r.Config.ContractDuration, int(minContractTicks))
	r.stores = make(map[int64]*storeMemory)
	r.track = newTracker()
	defer r.finishMetrics()
	if r.Config.Log != nil {
		r.startTickLog()
	}
	slog.Info("bot pornit", "echipa", me.TeamName)

	events := r.Client.StreamEvents(ctx)
	timer := time.NewTicker(decisionPeriod)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
			r.onAuction(ctx)
		case ev, ok := <-events:
			if !ok {
				return ctx.Err()
			}
			if r.measuredHandle(ctx, ev, len(events)) {
				return nil
			}
		}
	}
}

// handle procesează un eveniment; întoarce true când meciul s-a terminat.
func (r *Runner) handle(ctx context.Context, ev client.Event) bool {
	if !r.loaded && (ev.Auction != nil || (ev.Tick != nil && ev.Tick.Phase == "PLAYING")) {
		if err := r.loadMap(ctx); err != nil {
			slog.Warn("harta: recitire eșuată", "err", err)
		}
	}
	r.World.Apply(ev)

	switch {
	case ev.Auction != nil:
		r.played = true
		r.onAuctionEvent(ctx, *ev.Auction)
	case ev.Tick != nil:
		if ev.Tick.Phase == "PLAYING" {
			r.played = true
		}
		if ev.Tick.Phase == "FINISHED" && r.played {
			slog.Info("meci încheiat", "cash", r.World.Cash)
			return true
		}
	case ev.Market != nil:
		r.marketTick = r.World.Tick
	case ev.Contracts != nil:
		// "contracts" e ultimul eveniment din tick. Serverul trimite însă unul și
		// după o anulare, oricând; de aceea așteptăm întâi stocul tick-ului.
		if r.World.Phase == "PLAYING" && r.World.Tick != r.decidedTick && r.marketTick == r.World.Tick {
			r.decidedTick = r.World.Tick
			r.timedPlayingTick(ctx)
		}
	}
	return false
}
