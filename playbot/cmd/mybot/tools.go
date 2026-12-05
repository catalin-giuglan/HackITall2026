package main

// Uneltele din jurul botului: --inspect și --watch (doar privesc), --metrics și
// profilarea. Niciuna nu influențează deciziile din meci.

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"runtime/pprof"
	"runtime/trace"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/hackathon/playbot/internal/brain"
	"github.com/hackathon/playbot/internal/client"
	"github.com/hackathon/playbot/internal/telemetry"
)

// show citește harta și fie urmărește licitația, fie afișează evaluarea.
func show(c *client.Client, watch bool, ticks, duration, teams int, mapFile string) {
	loadCtx, cancelLoad := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancelLoad()
	m, err := brain.LoadMap(loadCtx, c)
	if err != nil {
		slog.Error("nu am putut citi harta", "err", err)
		os.Exit(1)
	}
	if teams > 0 {
		m.Teams = teams
	}
	if mapFile != "" {
		raw, err := os.ReadFile(mapFile)
		var geo []client.GeoStore
		if err == nil {
			err = json.Unmarshal(raw, &geo)
		}
		if err != nil {
			slog.Error("nu am putut citi --map-file", "err", err)
			os.Exit(1)
		}
		m.SetGeo(geo)
	}

	valuationTicks := ticks
	if valuationTicks <= 0 {
		valuationTicks = 600
	}
	params := brain.ValuationParams{ContractDuration: duration, PlayingTicks: valuationTicks}
	fmt.Printf("avanposturi: %d, zone: %d, echipe: %d, R = %.1f, zone cunoscute pentru toate: %v\n",
		len(m.Outposts), len(m.Population), m.Teams, brain.ReservationPrice(m.Suppliers), m.MembershipComplete())

	if watch {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		defer stop()
		watchAuction(ctx, c, m, params)
		return
	}
	printAll(m, params)
}

// measure leagă măsurătorile de client și întoarce funcția care le scrie.
func measure(ctx context.Context, c *client.Client, path string) (*telemetry.Recorder, func(error)) {
	m := telemetry.New()
	c.SetTransport(m.Transport(nil))
	var lost time.Time
	c.OnStream = func(connected bool) {
		switch {
		case ctx.Err() != nil: // închidem noi fluxul, la final
		case !connected:
			lost = time.Now()
			m.Add("sse.disconnects", 1)
		default:
			m.Add("sse.connects", 1)
			if !lost.IsZero() {
				m.Duration("sse.recovery", time.Since(lost))
				lost = time.Time{}
			}
		}
	}
	sampling, stop := context.WithCancel(context.Background())
	done := m.SampleResources(sampling)
	return m, func(err error) {
		if err == nil {
			m.Add("game.finished", 1)
		}
		stop()
		<-done
		// Ce rămâne după închiderea fluxului și a conexiunilor ar fi o scurgere.
		http.DefaultTransport.(*http.Transport).CloseIdleConnections()
		time.Sleep(200 * time.Millisecond)
		m.Set("proc.goroutines_end", float64(runtime.NumGoroutine()))
		if err := m.WriteFile(path); err != nil {
			slog.Error("nu pot scrie --metrics", "err", err)
		}
	}
}

// profile pornește profilarea cerută; funcția întoarsă o închide.
func profile(cpu, tracing string) func() {
	var closers []func()
	start := func(path string, begin func(*os.File) error, end func()) {
		if path == "" {
			return
		}
		file, err := os.Create(path)
		if err == nil {
			err = begin(file)
		}
		if err != nil {
			slog.Error("nu pot porni profilarea", "fisier", path, "err", err)
			os.Exit(1)
		}
		closers = append(closers, func() { end(); file.Close() })
	}
	start(cpu, func(f *os.File) error { return pprof.StartCPUProfile(f) }, pprof.StopCPUProfile)
	start(tracing, func(f *os.File) error { return trace.Start(f) }, trace.Stop)
	return func() {
		for _, c := range closers {
			c()
		}
	}
}

// printAll afișează toate avanposturile, cele mai profitabile primele.
func printAll(m *brain.MapModel, params brain.ValuationParams) {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "avanpost\tpe baza\traft\tM\tpreț\tvânzări/tick\tprofit/tick\tcalitate\tcontract\tzone")
	for _, e := range brain.EstimateAll(m, params) {
		fmt.Fprintf(w, "%s\t%v\t%d\t%.0f\t%.0f\t%.0f\t%.0f\t%.2f\t%.0f\t%s\n",
			e.Name, e.Level, e.Capacity, e.MaxDemand, e.Price, e.Sales, e.ProfitPerTick, e.Quality,
			e.ContractCost, strings.Join(e.Zones, ", "))
	}
	w.Flush()
}

// watchAuction afișează evaluarea fiecărei runde, până începe tranzacționarea.
func watchAuction(ctx context.Context, c *client.Client, m *brain.MapModel, params brain.ValuationParams) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	seen := make(map[int64]bool)
	closed := make(map[int64]bool)
	fmt.Println("aștept licitația (Ctrl+C pentru oprire)...")
	for ev := range c.StreamEvents(ctx) {
		switch {
		case ev.Auction != nil:
			a := *ev.Auction
			m.ObserveAuction(a)
			if a.Status == "OPEN" && !seen[a.RoundId] {
				seen[a.RoundId] = true
				e := brain.EstimateOutpost(m, a.StoreName, params)
				// Modul de urmărire nu cumpără, deci are mereu 0 avanposturi.
				guard := fmt.Sprintf("marjă %3d", brain.SafetyMargin(m, a.StoreName, 0))
				if brain.MustBid(m, a.StoreName, 0) {
					guard += " OBLIGATORIU"
				}
				fmt.Printf("runda %2d  %-28s pe baza %-5v calitate %.2f  M %3.0f  profit/tick %4.0f  contract %6.0f  %-21s  %s\n",
					len(seen), a.StoreName, e.Level, e.Quality, e.MaxDemand, e.ProfitPerTick, e.ContractCost,
					guard, strings.Join(e.Zones, ", "))
			}
			if a.Status == "CLOSED" && !closed[a.RoundId] {
				closed[a.RoundId] = true
				fmt.Printf("          închis: %s, %d (%s)\n", a.CurrentLeader, a.CurrentHighBid, a.WinOutcome)
			}
		case ev.Tick != nil && ev.Tick.Phase == "PLAYING":
			fmt.Printf("licitația s-a încheiat: %d runde văzute\n", len(seen))
			return
		}
	}
}
