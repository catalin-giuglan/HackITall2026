// Command mybot pornește botul echipei. Botul de referință rămâne în cmd/bot.
// Cum e organizat codul: docs/GHID_COD.md.
//
// Implicit joacă meciul. --watch doar urmărește licitația, --inspect doar
// afișează evaluarea avanposturilor (tools.go). Deciziile sunt în
// internal/brain.
package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/hackathon/playbot/internal/brain"
	"github.com/hackathon/playbot/internal/client"
)

func main() {
	server := flag.String("server", "http://localhost:8080", "adresa serverului")
	apiKey := flag.String("api-key", "", "cheia echipei (obligatorie)")
	ticks := flag.Int("playing-ticks", 0, "lungimea meciului în tick-uri; 0 = necunoscută")
	duration := flag.Int("contract-dur", 20, "durata cerută pentru contracte")
	teams := flag.Int("teams", 0, "numărul de echipe; 0 = cât spune serverul")
	watch := flag.Bool("watch", false, "doar urmărește licitația, fără să cumpere")
	inspect := flag.Bool("inspect", false, "doar afișează evaluarea avanposturilor")
	logFile := flag.String("log-file", "", "CSV cu o linie pe tick și avanpost")
	mapFile := flag.String("map-file", "", "stores-geo.json, doar pentru comparații locale")
	variation := flag.Float64("variatie", 0.15, "variația aleatoare a ofertelor (0 = deloc, maxim 0.5)")
	seed := flag.Uint64("seed", 0, "sămânța variației; 0 = alta la fiecare pornire")
	noPool := flag.Bool("fara-comparatie", false, "nu compara avanpostul cu cele rămase de licitat")
	metricsFile := flag.String("metrics", "", "JSON cu măsurătorile meciului (pentru benchmark)")
	cpuProfile := flag.String("cpuprofile", "", "profil de procesor pentru go tool pprof")
	traceFile := flag.String("trace", "", "urmă de execuție pentru go tool trace")
	var overrides []string
	flag.Func("param", "reglaj nume=valoare, se poate repeta: "+
		strings.Join(brain.AuctionParamNames(), ", "), func(spec string) error {
		overrides = append(overrides, spec)
		return brain.SetAuctionParam(spec)
	})
	flag.Parse()
	if *variation < 0 || *variation > 0.5 {
		slog.Error("--variatie trebuie să fie între 0 și 0.5")
		os.Exit(1)
	}
	if *seed == 0 {
		*seed = uint64(time.Now().UnixNano())%1_000_000 + 1
	}

	if *apiKey == "" {
		slog.Error("--api-key este obligatoriu")
		os.Exit(1)
	}

	c := client.New(*server, *apiKey)
	if !*watch && !*inspect {
		slog.Info("licitație", "variatie", *variation, "seed", *seed, "comparam_cu_ramasele", !*noPool,
			"parametri_schimbati", strings.Join(overrides, " "))
		defer profile(*cpuProfile, *traceFile)()
		play(c, brain.Config{PlayingTicks: *ticks, ContractDuration: *duration,
			Variation: *variation, Seed: *seed, IgnorePool: *noPool}, *logFile, *metricsFile)
		return
	}
	show(c, *watch, *ticks, *duration, *teams, *mapFile)
}

// play joacă un meci, până la final sau până la Ctrl+C.
func play(c *client.Client, config brain.Config, logFile, metricsFile string) {
	if logFile != "" {
		file, err := os.Create(logFile)
		if err != nil {
			slog.Error("nu pot crea --log-file", "err", err)
			os.Exit(1)
		}
		defer file.Close()
		config.Log = file
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	// Fluxul de evenimente trăiește cât runCtx.
	runCtx, stopRun := context.WithCancel(ctx)
	defer stopRun()
	var finish func(error)
	if metricsFile != "" {
		config.Metrics, finish = measure(runCtx, c, metricsFile)
	}
	runner := &brain.Runner{Client: c, Config: config}
	err := runner.Run(runCtx)
	completed := err == nil && ctx.Err() == nil
	stopRun()
	if finish != nil {
		var result error
		if !completed {
			result = context.Canceled
		}
		finish(result)
	}
	if err != nil && ctx.Err() == nil {
		slog.Error("botul s-a oprit", "err", err)
		os.Exit(1)
	}
}
