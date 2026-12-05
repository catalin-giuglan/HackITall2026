// Un meci: server nou, adversari, boții noștri, apoi rezultatele de la server.
package main

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/hackathon/playbot/internal/brain"
	"github.com/hackathon/playbot/internal/telemetry"
)

// Cheia demonstrativă a echipei „Team Alpha” din contextul local al serverului.
const demoKey = "alpha-key-0000000100000000000000"

// Plan este ce urmează să se joace într-un meci.
type Plan struct {
	Index   int    `json:"index"`
	Pair    int    `json:"pair"` // meciurile cu același Pair se compară între ele
	MapSeed uint64 `json:"mapSeed"`
	Seed    uint64 `json:"opponentSeed"`
	Slots   []int  `json:"slots"` // varianta fiecărui bot al nostru
}

// plans stabilește meciurile. Mixt: toate variantele în fiecare meci, cu locurile
// rotite. Separat: câte un meci pe variantă, cu aceeași hartă și aceiași adversari.
func plans(c Config, variants int) []Plan {
	var all []Plan
	for m := range c.Matches {
		base := Plan{Pair: m, MapSeed: c.MapSeeds[m%len(c.MapSeeds)], Seed: c.Seed + uint64(m)}
		if c.Mode == "separat" {
			for k := range variants {
				p := base
				p.Index, p.Slots = len(all), []int{(k + m) % variants} // și ordinea de rulare se rotește
				all = append(all, p)
			}
			continue
		}
		p := base
		p.Index = len(all)
		for slot := range c.Copies * variants {
			p.Slots = append(p.Slots, (slot+m)%variants)
		}
		all = append(all, p)
	}
	return all
}

// Bot este rezultatul unui bot de-al nostru într-un meci.
type Bot struct {
	Variant int                `json:"variant"`
	Team    string             `json:"team"`
	Done    bool               `json:"completed"` // a ajuns singur la finalul meciului
	Status  string             `json:"status"`    // OK, DNQ, DNS, DSQ
	Values  map[string]float64 `json:"values"`    // o cheie lipsă înseamnă „nu știm”

	Routes map[string]telemetry.Dist `json:"routes,omitempty"`
}

// Match este tot ce rămâne dintr-un meci.
type Match struct {
	Plan
	Error     string   `json:"error,omitempty"`
	Seconds   float64  `json:"seconds"`
	ServerCPU float64  `json:"serverCpuSeconds"`
	Order     []string `json:"auctionOrder,omitempty"` // ordinea în care s-au licitat avanposturile
	Cuts      int      `json:"sseCuts,omitempty"`
	Bots      []Bot    `json:"bots"`
	// Clasamentul final al tuturor echipelor.
	Standings []Standing `json:"standings,omitempty"`
}

type runtimeTools struct {
	java, jar, adversaries string
	rivals                 []Variant // din --mediu, câte unul pe loc
}

// timeout este cât lăsăm un meci înainte să-l considerăm blocat.
func (c Config) timeout() time.Duration {
	auction := time.Duration(c.Outposts*c.RoundSec) * time.Second
	playing := time.Duration(c.Ticks*c.TickMs) * time.Millisecond
	return (auction+playing)*3/2 + 2*time.Minute
}

type process struct {
	cmd  *exec.Cmd
	log  *os.File
	done chan error
}

func startProcess(ctx context.Context, dir, logName, binary string, args ...string) (*process, error) {
	logFile, err := os.Create(filepath.Join(dir, logName))
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = dir, logFile, logFile
	cmd.WaitDelay = 5 * time.Second
	if err := cmd.Start(); err != nil {
		logFile.Close()
		return nil, err
	}
	p := &process{cmd, logFile, make(chan error, 1)}
	go func() {
		p.done <- cmd.Wait()
		logFile.Close()
		close(p.done)
	}()
	return p, nil
}

func (p *process) kill() {
	p.cmd.Process.Kill()
	<-p.done
}

// playMatch joacă un meci în dir. Orice proces pornit aici este oprit la ieșire.
func playMatch(ctx context.Context, tools runtimeTools, c Config, variants []Variant, p Plan, dir string) (result Match) {
	result.Plan = p
	started := time.Now()
	fail := func(err error) Match {
		result.Error = err.Error()
		return result
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fail(err)
	}
	ctx, cancel := context.WithTimeout(ctx, c.timeout())
	defer cancel()
	defer func() { result.Seconds = time.Since(started).Seconds() }()

	game, err := startServer(ctx, tools.java, tools.jar, dir)
	if err != nil {
		return fail(err)
	}
	defer func() { result.ServerCPU = game.stop().Seconds() }()

	botURL := game.url
	var net *proxy
	if c.Latency > 0 || c.CutSSE > 0 {
		if net, botURL, err = startProxy(ctx, game.url, c.Latency, c.CutSSE); err != nil {
			return fail(err)
		}
	}

	roleFile := filepath.Join(dir, "roluri.tsv")
	keyFile := filepath.Join(dir, "chei.tmp")
	defer os.Remove(keyFile)
	reserved := len(p.Slots) - 1 + len(tools.rivals)
	args := []string{"--server", game.url, "--admin-secret", adminSecret,
		"--echipe", strconv.Itoa(c.Teams), "--avanposturi", strconv.Itoa(c.Outposts),
		"--ticks", strconv.Itoa(c.Ticks), "--tick-ms", strconv.Itoa(c.TickMs),
		"--runda", strconv.Itoa(c.RoundSec), "--bani", strconv.Itoa(c.Money),
		"--rezervate", strconv.Itoa(reserved), "--chei", keyFile,
		"--variatie", fmt.Sprint(c.OpponentVariation), "--seed", strconv.FormatUint(p.Seed, 10),
		"--harta-seed", strconv.FormatUint(p.MapSeed, 10), "--populatie", strconv.Itoa(c.Population),
		"--capacitate", fmt.Sprint(c.Capacity), "--fractie-contract", fmt.Sprint(c.ContractFraction),
		"--suprapunere", strconv.Itoa(c.Overlap), "--roluri", roleFile}
	if c.Archetype != "" {
		args = append(args, "--arhetip", c.Archetype)
	}
	if len(c.Opponents) > 0 {
		args = append(args, "--profiluri", strings.Join(c.Opponents, ","))
	}
	opponents, err := startProcess(ctx, dir, "adversari.log", tools.adversaries, args...)
	if err != nil {
		return fail(err)
	}
	defer opponents.kill()

	keys, teams, err := waitKeys(ctx, opponents, keyFile, reserved)
	if err != nil {
		return fail(err)
	}
	keys, teams = append([]string{demoKey}, keys...), append([]string{"Team Alpha"}, teams...)

	duration := c.contractDuration()
	var bots []*process
	defer func() {
		for _, b := range bots {
			b.kill()
		}
	}()
	for slot, v := range p.Slots {
		botArgs := []string{"--server", botURL, "--api-key", keys[slot],
			"--playing-ticks", strconv.Itoa(c.Ticks), "--contract-dur", strconv.Itoa(duration),
			"--seed", strconv.FormatUint(p.Seed*100+uint64(slot)+1, 10),
			"--metrics", fmt.Sprintf("metrics-%02d.json", slot)}
		b, err := startProcess(ctx, dir, fmt.Sprintf("bot-%02d.log", slot), variants[v].binary, append(botArgs, variants[v].Args...)...)
		if err != nil {
			return fail(err)
		}
		bots = append(bots, b)
	}

	// Rivalii din mediu: aceleași opțiuni de meci, dar direct la server și fără
	// măsurători; scorul lor nu intră în rezultate.
	var rivals []*process
	defer func() {
		for _, r := range rivals {
			r.kill()
		}
	}()
	for i, v := range tools.rivals {
		rivalArgs := []string{"--server", game.url, "--api-key", keys[len(p.Slots)+i],
			"--playing-ticks", strconv.Itoa(c.Ticks), "--contract-dur", strconv.Itoa(duration),
			"--seed", strconv.FormatUint(p.Seed*100+uint64(len(p.Slots)+i)+1, 10)}
		r, err := startProcess(ctx, dir, fmt.Sprintf("rival-%02d.log", i+1), v.binary, append(rivalArgs, v.Args...)...)
		if err != nil {
			return fail(err)
		}
		rivals = append(rivals, r)
	}

	// Adversarii ies la finalul meciului sau, dacă toate echipele sunt ale noastre,
	// imediat ce pornesc licitația. Dacă ies și jocul e încă în lobby, n-au pornit-o.
	exited := make([]error, len(bots))
	adversariesDone := opponents.done
	for i := 0; i < len(bots); {
		select {
		case exited[i] = <-bots[i].done:
			i++
		case err := <-adversariesDone:
			adversariesDone = nil
			var status struct {
				Phase string `json:"phase"`
			}
			if err == nil {
				err = game.get(ctx, "/admin/status", "", &status)
			}
			if err != nil || status.Phase == "LOBBY" {
				return fail(fmt.Errorf("meciul nu a pornit (faza %q): %v; vedeți adversari.log", status.Phase, err))
			}
		case <-ctx.Done():
			return fail(fmt.Errorf("meci neterminat în %v: %w", c.timeout(), ctx.Err()))
		}
	}
	// Adversarii mai au de citit ultimul tick; altfel îi oprim în mijlocul lui.
	if adversariesDone != nil {
		select {
		case <-adversariesDone:
		case <-time.After(5 * time.Second):
		}
	}
	// Un rival oprit cu eroare ar face mediul mai ușor decât îl credem.
	for i, r := range rivals {
		select {
		case err := <-r.done:
			if err != nil {
				return fail(fmt.Errorf("rivalul %d s-a oprit cu eroare: %v; vedeți rival-%02d.log", i+1, err, i+1))
			}
		default:
		}
	}
	if net != nil {
		net.mu.Lock()
		result.Cuts = net.cuts
		net.mu.Unlock()
	}

	standings, status, err := finalResults(ctx, game)
	if err != nil {
		return fail(err)
	}
	roles, err := readRoles(roleFile)
	if err != nil {
		return fail(err)
	}
	for slot, v := range p.Slots {
		roles[teams[slot]] = Role{kindCandidate, variants[v].Label}
	}
	for i, v := range tools.rivals {
		roles[teams[len(p.Slots)+i]] = Role{kindRival, v.Label}
	}
	result.Standings = finalStandings(standings, status, roles)
	for slot, v := range p.Slots {
		var report telemetry.Report
		metricsErr := readJSON(filepath.Join(dir, fmt.Sprintf("metrics-%02d.json", slot)), &report)
		bot := Bot{Variant: v, Team: teams[slot], Values: make(map[string]float64)}
		bot.Done = exited[slot] == nil && metricsErr == nil && report.Counters["game.finished"] == 1
		bot.Status = status[teams[slot]]
		if team, ok := standings[teams[slot]]; ok {
			serverValues(bot.Values, c, team, len(standings))
		} else {
			return fail(fmt.Errorf("echipa %q lipsește din rezultate", teams[slot]))
		}
		if metricsErr == nil {
			botValues(bot.Values, c, report)
			bot.Routes = routes(report)
			if result.Order == nil {
				for _, round := range records[brain.RoundRecord](report, "rounds") {
					result.Order = append(result.Order, round.Store)
				}
			}
		}
		if data, err := os.ReadFile(filepath.Join(dir, fmt.Sprintf("bot-%02d.log", slot))); err == nil {
			bot.Values["log.warnings"] = float64(bytes.Count(data, []byte(" WARN ")))
			bot.Values["log.errors"] = float64(bytes.Count(data, []byte(" ERROR ")))
		}
		result.Bots = append(result.Bots, bot)
	}
	return result
}

// contractDuration este durata cerută de boți: cât permite meciul, dar cel mult 20.
func (c Config) contractDuration() int {
	fraction := c.ContractFraction
	if fraction <= 0 {
		fraction = 0.1
	}
	return min(20, max(2, int(float64(c.Ticks)*fraction)))
}

// waitKeys așteaptă ca adversarii să pregătească meciul și să scrie cheile.
func waitKeys(ctx context.Context, opponents *process, path string, want int) (keys, teams []string, err error) {
	for {
		if file, err := os.Open(path); err == nil {
			keys, teams = nil, nil
			scanner := bufio.NewScanner(file)
			for scanner.Scan() {
				if key, team, ok := strings.Cut(scanner.Text(), " "); ok {
					keys, teams = append(keys, key), append(teams, team)
				}
			}
			file.Close()
			// Fișierul gol e valid când nu rezervăm nimic.
			if len(keys) == want {
				return keys, teams, nil
			}
		}
		select {
		case <-opponents.done:
			return nil, nil, fmt.Errorf("adversarii s-au oprit înainte de meci; vedeți adversari.log")
		case <-ctx.Done():
			return nil, nil, ctx.Err()
		case <-time.After(200 * time.Millisecond):
		}
	}
}
