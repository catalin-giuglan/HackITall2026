// Rularea completă: pregătire, meciuri, salvare, raport.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

type runOptions struct {
	serverJar, java, maven, thresholds, note string
	fields                                   []string // --mediu
	mapsGiven                                bool     // --harti dat explicit
}

// Environment descrie mașina și serverul pe care s-a jucat.
type Environment struct {
	System     string `json:"system"`
	CPUs       int    `json:"cpus"`
	Java       string `json:"java"`
	ServerHash string `json:"serverSourceHash"` // sau amprenta jar-ului dat cu --server-jar
}

// Run este tot ce se salvează; raportul se poate reface din el.
type Run struct {
	Name        string      `json:"name"`
	Started     time.Time   `json:"started"`
	Note        string      `json:"note,omitempty"`
	Command     string      `json:"command"`
	Config      Config      `json:"config"`
	Environment Environment `json:"environment"`
	Variants    []Variant   `json:"variants"`
	Rivals      []Variant   `json:"rivalVersions,omitempty"` // fiecare stil o singură dată
	Tests       string      `json:"tests,omitempty"`         // "trecute" sau "picate"
	Matches     []Match     `json:"matches"`
}

// scenario este amprenta condițiilor: rulări cu aceeași amprentă se pot compara.
func scenario(c Config, serverHash string) string {
	c.Profile, c.Parallel, c.Tests, c.Micro = "", 0, false, false
	data, _ := json.Marshal(c)
	sum := sha256.Sum256(append(data, serverHash...))
	return hex.EncodeToString(sum[:])[:8]
}

func run(ctx context.Context, dir string, c Config, specs []string, o runOptions) (summary Summary, err error) {
	limits, err := loadThresholds(o.thresholds)
	if err != nil {
		return summary, err
	}
	r := &Run{Started: time.Now().Truncate(time.Second), Note: o.note, Config: c,
		Command:     "go run ./bench run " + strings.Join(quoted(os.Args[2:]), " "),
		Environment: Environment{System: runtime.GOOS + "/" + runtime.GOARCH, CPUs: runtime.NumCPU()}}
	r.Name = r.Started.Format("20060102-150405") + "-" + c.Profile
	if c.Field != "" {
		r.Name += "-" + c.Field
	}
	out := filepath.Join(dir, "bench", "results", r.Name)
	bin := filepath.Join(out, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		return summary, err
	}

	var tools runtimeTools
	var javaVersion string
	if o.java != "" {
		tools.java, javaVersion = o.java, "dat cu --java"
	} else if tools.java, javaVersion, err = findJava(ctx); err != nil {
		return summary, err
	}
	r.Environment.Java = javaVersion
	cache := filepath.Join(dir, "bench", ".cache")
	if err := os.MkdirAll(cache, 0o755); err != nil {
		return summary, err
	}
	if o.serverJar != "" {
		if tools.jar, err = filepath.Abs(o.serverJar); err != nil {
			return summary, err
		}
		sum, err := fileSHA256(tools.jar)
		if err != nil {
			return summary, err
		}
		r.Environment.ServerHash = sum[:12]
	} else if tools.jar, r.Environment.ServerHash, err = serverJar(ctx, dir, tools.java, o.maven); err != nil {
		return summary, err
	}

	built := make(map[string]Version)
	for i, spec := range specs {
		v, err := loadVariant(ctx, dir, spec, bin, i, built)
		if err != nil {
			return summary, err
		}
		r.Variants = append(r.Variants, v)
	}
	// Rivalii din --mediu: un binar pentru fiecare stil, apoi unul pe loc.
	loaded := make(map[string]Variant)
	for _, spec := range c.Rivals {
		v, ok := loaded[spec]
		if !ok {
			if v, err = loadVariant(ctx, dir, spec, bin, 100+len(loaded), built); err != nil {
				return summary, fmt.Errorf("rival %q: %w (versiunile de bază: go run ./bench snapshot v1 și snapshot rivali)", spec, err)
			}
			loaded[spec] = v
			r.Rivals = append(r.Rivals, v)
		}
		tools.rivals = append(tools.rivals, v)
	}
	tools.adversaries = filepath.Join(bin, exe("adversari"))
	if err := goBuild(ctx, dir, tools.adversaries, "./adversari"); err != nil {
		return summary, err
	}

	if c.Tests {
		r.Tests = "trecute"
		var log strings.Builder
		for _, args := range [][]string{{"vet", "./..."}, {"test", "-count=1", "./..."}} {
			text, err := output(ctx, dir, goTool(), args...)
			log.WriteString(text)
			if err != nil {
				r.Tests = "picate"
				fmt.Println("go", args[0], "a eșuat; vedeți teste.log")
			}
		}
		os.WriteFile(filepath.Join(out, "teste.log"), []byte(log.String()), 0o644)
	}
	if c.Micro {
		// Microbenchmark-urile se pot măsura doar pe sursele de acum; versiunile
		// păstrate le au deja în manifest.
		for i := range r.Variants {
			if r.Variants[i].Version.Name != "curent" {
				continue
			}
			fmt.Println("microbenchmark-uri...")
			micro, text, err := runMicro(ctx, dir)
			if err != nil {
				fmt.Println("microbenchmark-urile au eșuat:", err)
			}
			os.WriteFile(filepath.Join(out, "microbench.txt"), []byte(text), 0o644)
			for j := i; j < len(r.Variants); j++ {
				if r.Variants[j].Version.Name == "curent" {
					r.Variants[j].Version.Micro = micro
				}
			}
			break
		}
	}

	all := plans(c, len(r.Variants))
	fmt.Printf("%d meciuri, %d variante, rezultate în %s\n", len(all), len(r.Variants), out)
	r.Matches = make([]Match, len(all))
	var (
		wait  sync.WaitGroup
		mu    sync.Mutex
		slots = make(chan struct{}, c.Parallel)
	)
	for i, p := range all {
		r.Matches[i] = Match{Plan: p, Error: "nejucat"}
		select {
		case slots <- struct{}{}:
		case <-ctx.Done():
		}
		if ctx.Err() != nil {
			break
		}
		wait.Add(1)
		go func() {
			defer wait.Done()
			defer func() { <-slots }()
			fmt.Printf("meciul %d/%d pornit (hartă %d)\n", i+1, len(all), p.MapSeed)
			m := playMatch(ctx, tools, c, r.Variants, p, filepath.Join(out, "matches", fmt.Sprintf("%02d", i+1)))
			mu.Lock()
			defer mu.Unlock()
			r.Matches[i] = m
			fmt.Printf("meciul %d/%d: %s\n", i+1, len(all), matchLine(m, r.Variants))
			writeJSON(filepath.Join(out, "run.json"), r) // salvăm pe parcurs
		}()
	}
	wait.Wait()
	if err := writeJSON(filepath.Join(out, "run.json"), r); err != nil {
		return summary, err
	}
	os.RemoveAll(bin) // binarele se pot reface; amprentele rămân în run.json

	summary, err = writeReport(out, r, limits)
	if err != nil {
		return summary, err
	}
	if err := appendHistory(filepath.Join(dir, "bench", "results", "istoric.csv"), r, summary); err != nil {
		return summary, err
	}
	fmt.Printf("\n%s\nraport: %s\n", summary.Console(), filepath.Join(out, "RAPORT.md"))
	if ctx.Err() != nil {
		return summary, fmt.Errorf("oprit înainte de final")
	}
	for _, m := range r.Matches {
		if m.Error == "" {
			return summary, nil
		}
	}
	return summary, fmt.Errorf("niciun meci nu s-a terminat")
}

func quoted(args []string) []string {
	out := make([]string, len(args))
	for i, a := range args {
		if strings.ContainsAny(a, " ,:") {
			a = `"` + a + `"`
		}
		out[i] = a
	}
	return out
}

func matchLine(m Match, variants []Variant) string {
	if m.Error != "" {
		return "EȘUAT: " + m.Error
	}
	scores := make([][]float64, len(variants))
	for _, b := range m.Bots {
		scores[b.Variant] = append(scores[b.Variant], b.Values["score"])
	}
	var parts []string
	for i, s := range scores {
		if len(s) > 0 {
			parts = append(parts, fmt.Sprintf("%s %.0f", variants[i].Label, mean(s)))
		}
	}
	return fmt.Sprintf("%.0f s, scor mediu: %s", m.Seconds, strings.Join(parts, " | "))
}
