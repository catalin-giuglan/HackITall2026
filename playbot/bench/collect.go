// Din ce spune serverul și ce a măsurat botul, valorile unui bot într-un meci.
// „observat” vine de la server sau din contoare, „derivat” din formule pe
// valori observate, „estimat” din schimbarea stocului de la un tick la altul.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/hackathon/playbot/internal/brain"
	"github.com/hackathon/playbot/internal/telemetry"
)

type teamResult struct {
	Rank                int    `json:"rank"`
	TeamName            string `json:"teamName"`
	FinalScore          int64  `json:"finalScore"`
	Balance             int64  `json:"balance"`
	TotalRevenue        int64  `json:"totalRevenue"`
	InventoryValue      int64  `json:"inventoryValue"`
	ContractRefundValue int64  `json:"contractRefundValue"`
	OwnedStores         int64  `json:"ownedStores"`
}

// finalResults citește clasamentul final și statutul fiecărei echipe.
func finalResults(ctx context.Context, game *server) (map[string]teamResult, map[string]string, error) {
	var games []struct {
		GameId int64  `json:"gameId"`
		Status string `json:"status"`
	}
	var results struct {
		ResultsAvailable bool         `json:"resultsAvailable"`
		Standings        []teamResult `json:"standings"`
	}
	for attempt := 0; !results.ResultsAvailable; attempt++ {
		if attempt == 60 {
			return nil, nil, fmt.Errorf("serverul nu are rezultate finale")
		}
		if attempt > 0 {
			time.Sleep(500 * time.Millisecond)
		}
		if err := game.get(ctx, "/admin/games", "", &games); err != nil {
			return nil, nil, err
		}
		for _, g := range games {
			if g.Status == "FINISHED" {
				if err := game.get(ctx, fmt.Sprintf("/admin/game/%d/results", g.GameId), "", &results); err != nil {
					return nil, nil, err
				}
			}
		}
	}
	var board []struct {
		TeamName             string `json:"teamName"`
		ClassificationStatus string `json:"classificationStatus"`
	}
	if err := game.get(ctx, "/leaderboard", demoKey, &board); err != nil {
		return nil, nil, err
	}
	standings := make(map[string]teamResult)
	for _, t := range results.Standings {
		standings[t.TeamName] = t
	}
	status := make(map[string]string)
	for name := range standings {
		status[name] = "OK"
	}
	for _, e := range board {
		if e.ClassificationStatus != "" {
			status[e.TeamName] = e.ClassificationStatus
		}
	}
	return standings, status, nil
}

func serverValues(v map[string]float64, c Config, t teamResult, teams int) {
	v["score"] = float64(t.FinalScore)
	v["rank"] = float64(t.Rank)
	v["win"] = flag01(t.Rank == 1)
	v["top3"] = flag01(t.Rank <= 3)
	v["teams"] = float64(teams)
	v["balance"] = float64(t.Balance)
	v["revenue"] = float64(t.TotalRevenue)
	v["inventory.terminal"] = float64(t.InventoryValue)
	v["contracts.refund_terminal"] = float64(t.ContractRefundValue)
	v["outposts"] = float64(t.OwnedStores)
	v["return_pct"] = 100 * float64(t.FinalScore-int64(c.Money)) / float64(c.Money)
}

func flag01(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// records întoarce o listă din raport în tipul ei.
func records[T any](r telemetry.Report, name string) []T {
	var out []T
	for _, item := range r.Records[name] {
		data, err := json.Marshal(item)
		var v T
		if err == nil && json.Unmarshal(data, &v) == nil {
			out = append(out, v)
		}
	}
	return out
}

func routes(r telemetry.Report) map[string]telemetry.Dist {
	out := make(map[string]telemetry.Dist)
	for name, d := range r.Dists {
		if route, ok := strings.CutPrefix(name, "api.latency."); ok {
			out[route] = d
		}
	}
	return out
}

// cancelPenalty este penalizarea implicită a serverului la anularea unui contract.
const cancelPenalty = 0.20

func botValues(v map[string]float64, c Config, r telemetry.Report) {
	count := func(key, counter string) { v[key] = float64(r.Counters[counter]) }
	gauge := func(key string) {
		if x, ok := r.Gauges[key]; ok {
			v[key] = x
		}
	}
	dist := func(name string, pick map[string]func(telemetry.Dist) float64) {
		if d, ok := r.Dists[name]; ok {
			for key, f := range pick {
				v[key] = f(d)
			}
		}
	}
	p50 := func(d telemetry.Dist) float64 { return d.P50 }
	p95 := func(d telemetry.Dist) float64 { return d.P95 }
	p99 := func(d telemetry.Dist) float64 { return d.P99 }
	top := func(d telemetry.Dist) float64 { return d.Max }
	mean := func(d telemetry.Dist) float64 { return d.Mean }

	// Resurse.
	for _, key := range []string{"cpu.seconds", "cpu.avg_percent", "cpu.peak_percent", "mem.rss_peak_mb",
		"mem.heap_peak_mb", "mem.heap_growth_mb", "mem.alloc_mb", "mem.alloc_mb_per_s", "gc.cycles",
		"gc.pause_total_ms", "gc.pause_max_ms", "proc.goroutines_peak"} {
		gauge(key)
	}
	if start, ok := r.Gauges["proc.goroutines_start"]; ok {
		v["proc.goroutines_left"] = r.Gauges["proc.goroutines_end"] - start
	}

	// Server și rețea.
	requests := 0.0
	for name, n := range r.Counters {
		if strings.HasPrefix(name, "api.requests.") {
			requests += float64(n)
		}
	}
	v["api.requests"] = requests
	if r.DurationSeconds > 0 {
		v["api.requests_per_s"] = requests / r.DurationSeconds
	}
	count("api.errors", "api.errors")
	count("api.timeouts", "api.timeouts")
	count("api.429", "api.status.429")
	// Ofertele respinse (depășite de altcineva) sunt normale; restul erorilor nu.
	if requests > 0 {
		v["api.error_pct"] = 100 * float64(r.Counters["api.errors"]-r.Counters["api.errors.POST /auction/bid"]) / requests
	}
	dist("api.latency", map[string]func(telemetry.Dist) float64{
		"api.latency_p50": p50, "api.latency_p95": p95, "api.latency_p99": p99, "api.latency_max": top})

	// Decizii și flux de evenimente.
	dist("decision.auction", map[string]func(telemetry.Dist) float64{"decision.auction_p95": p95, "decision.auction_max": top})
	dist("decision.tick_compute", map[string]func(telemetry.Dist) float64{
		"decision.compute_p50": p50, "decision.compute_p95": p95, "decision.compute_max": top})
	dist("decision.tick_total", map[string]func(telemetry.Dist) float64{"decision.total_p95": p95})
	dist("cycle.tick", map[string]func(telemetry.Dist) float64{"cycle.p95": p95, "cycle.max": top})
	if x, ok := v["cycle.p95"]; ok && c.TickMs > 0 {
		v["cycle.budget_pct"] = 100 * x / float64(c.TickMs)
	}
	dist("sse.wait", map[string]func(telemetry.Dist) float64{"sse.wait_p95": p95, "sse.wait_max": top})
	dist("sse.snapshot_age", map[string]func(telemetry.Dist) float64{"sse.snapshot_age_p95": p95})
	gauge("sse.queue_max")
	count("sse.dropped", "sse.dropped")
	count("sse.disconnects", "sse.disconnects")
	dist("sse.recovery", map[string]func(telemetry.Dist) float64{"sse.recovery_max_ms": top})
	count("ticks.decided", "ticks.decided")
	// Botul vede în PLAYING tick-urile 0..N−1 și decide pe fiecare; ultimul
	// instantaneu poate coincide cu finalul, așa că așteptăm N−1.
	v["ticks.missed"] = float64(max(0, int64(c.Ticks-1)-r.Counters["ticks.decided"]))
	count("ticks.duplicate", "ticks.duplicate")
	count("ticks.outdated", "ticks.outdated")
	count("ticks.incomplete", "ticks.incomplete_state")

	// Licitație.
	for _, key := range []string{"auction.bids", "auction.bids_accepted", "auction.bids_rejected",
		"auction.bids_rejected.BID_TOO_LOW", "auction.bids_rejected.ROUND_EXPIRED",
		"auction.bids_rejected.BID_RATE_LIMITED", "auction.won", "auction.spent", "auction.missed", "auction.rounds"} {
		count(key, key)
	}
	dist("auction.time_left_ms", map[string]func(telemetry.Dist) float64{"auction.time_left_ms": p50})
	spent := float64(r.Counters["auction.spent"])
	v["capital.after_auction"] = float64(c.Money) - spent

	// Bani. Balanța finală = start − licitație − marfă netă + venit.
	if score, ok := v["score"]; ok {
		v["profit.operating"] = score - float64(c.Money) + spent
		v["supply.net_cost"] = float64(c.Money) - spent + v["revenue"] - v["balance"]
	}

	// Contracte.
	for _, key := range []string{"contracts.submitted", "contracts.rejected", "contracts.activated",
		"contracts.cancelled", "contracts.expired_queued", "contracts.completed", "contracts.cost_submitted",
		"contracts.cost_cancelled", "contracts.cost_expired_queued", "contracts.premium", "contracts.units_ordered"} {
		count(key, key)
	}
	if seen := float64(r.Counters["contracts.seen"]); seen > 0 {
		v["contracts.activation_pct"] = 100 * float64(r.Counters["contracts.activated"]) / seen
	}
	dist("contracts.queue_wait_ticks", map[string]func(telemetry.Dist) float64{"contracts.queue_wait_p50": p50, "contracts.queue_wait_p95": p95})
	v["contracts.loss_est"] = cancelPenalty*float64(r.Counters["contracts.cost_cancelled"]) +
		float64(r.Counters["contracts.cost_expired_queued"])
	dist("capital.committed", map[string]func(telemetry.Dist) float64{"capital.committed_mean": mean})
	dist("capital.queued", map[string]func(telemetry.Dist) float64{"capital.queued_mean": mean, "capital.queued_max": top})
	dist("capital.cash", map[string]func(telemetry.Dist) float64{"capital.cash_mean": mean})

	// Avanposturi: totaluri și medii ponderate cu numărul de tick-uri.
	var sum brain.StoreRecord
	ticks, first, last := 0.0, 0.0, 0.0
	stores := records[brain.StoreRecord](r, "stores")
	for _, s := range stores {
		n := float64(s.Ticks)
		ticks += n
		sum.Stockouts += s.Stockouts
		sum.Delivered += s.Delivered
		sum.Overflow += s.Overflow
		sum.Units += s.Units
		sum.Revenue += s.Revenue
		sum.Utilization += s.Utilization * n
		sum.MeanRating += s.MeanRating * n
		sum.Share += s.Share * n
		first += s.FirstRating
		last += s.LastRating
	}
	if ticks > 0 {
		v["inventory.stockout_pct"] = 100 * float64(sum.Stockouts) / ticks
		v["inventory.utilization_pct"] = 100 * sum.Utilization / ticks
		v["inventory.delivered_est"] = sum.Delivered
		v["inventory.overflow_est"] = sum.Overflow
		v["sales.units_est"] = sum.Units
		if sum.Units > 0 {
			v["sales.price_est"] = sum.Revenue / sum.Units
		}
		if sum.Delivered > 0 && v["supply.net_cost"] > 0 {
			v["supply.cost_per_unit_est"] = v["supply.net_cost"] / sum.Delivered
		}
		n := float64(len(stores))
		v["rating.first"], v["rating.mean"], v["rating.last"] = first/n, sum.MeanRating/ticks, last/n
		v["rating.share_pct"] = 100 * sum.Share / ticks
	}
}
