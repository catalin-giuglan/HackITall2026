package main

import (
	"context"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestPlansRotateSlots(t *testing.T) {
	c, err := profileConfig("standard")
	if err != nil {
		t.Fatal(err)
	}
	if err := c.check([]string{"a", "b"}); err != nil {
		t.Fatal(err)
	}
	count := map[[2]int]int{} // {loc, variantă}
	for _, p := range plans(c, 2) {
		if len(p.Slots) != 10 {
			t.Fatalf("locuri: %v", p.Slots)
		}
		for slot, v := range p.Slots {
			count[[2]int{slot, v}]++
		}
	}
	// În 6 meciuri fiecare variantă stă de 3 ori pe fiecare loc.
	for key, n := range count {
		if n != 3 {
			t.Errorf("locul %d, varianta %d: %d", key[0], key[1], n)
		}
	}
}

func TestSeparateModePairsConditions(t *testing.T) {
	c, _ := profileConfig("validare")
	c.Mode = "separat"
	if err := c.check([]string{"a", "b"}); err != nil {
		t.Fatal(err)
	}
	all := plans(c, 2)
	if len(all) != 18 {
		t.Fatalf("meciuri: %d", len(all))
	}
	for i := 0; i < len(all); i += 2 {
		a, b := all[i], all[i+1]
		if a.Pair != b.Pair || a.MapSeed != b.MapSeed || a.Seed != b.Seed || a.Slots[0] == b.Slots[0] || len(a.Slots) != 1 {
			t.Fatalf("pereche greșită: %+v %+v", a, b)
		}
		if a.MapSeed < 101 {
			t.Fatalf("validarea nu folosește hărțile de reglaj: %d", a.MapSeed)
		}
	}
}

func TestParseRun(t *testing.T) {
	c, specs, _, err := parseRun([]string{"--meciuri", "3", "--profil", "standard", "--variante", "v1,curent:--fara-comparatie,v2", "--harti", "7, 8"})
	if err != nil {
		t.Fatal(err)
	}
	if c.Matches != 3 || c.Teams != 20 || c.Copies != 5 || !slices.Equal(c.MapSeeds, []uint64{7, 8}) ||
		!slices.Equal(specs, []string{"v1", "curent:--fara-comparatie", "v2"}) {
		t.Errorf("%+v %v", c, specs)
	}
	for _, bad := range [][]string{{"--tick-ms", "100"}, {"--variante", "a,a"}, {"--mod", "x"}, {"--profil", "nimic"}, {"--server", "http://x"}} {
		if _, _, _, err := parseRun(bad); err == nil {
			t.Errorf("%v trebuia respins", bad)
		}
	}
}

// fakeRun construiește o rulare cu un bot din fiecare variantă pe meci.
func fakeRun(base, candidate []float64, status string) *Run {
	r := &Run{Name: "test", Config: Config{Profile: "standard", Mode: "mixt", TickMs: 500},
		Variants: []Variant{{Label: "v1"}, {Label: "curent"}}}
	for i := range base {
		r.Matches = append(r.Matches, Match{Plan: Plan{Index: i, Pair: i}, Bots: []Bot{
			{Variant: 0, Team: "a", Done: true, Status: "OK", Values: map[string]float64{"score": base[i]}},
			{Variant: 1, Team: "b", Done: true, Status: status, Values: map[string]float64{"score": candidate[i]}},
		}})
	}
	return r
}

func TestVerdicts(t *testing.T) {
	base := []float64{100, 100, 100, 100, 100, 100}
	verdict := func(r *Run) Comparison { return analyze(r, defaultThresholds()).Comparisons[0] }

	better := verdict(fakeRun(base, []float64{120, 115, 110, 130, 95, 125}, "OK"))
	if better.Verdict != verdictBetter || better.Better != 5 || better.Worse != 1 || math.Abs(better.MedianDiff-17.5) > 1e-9 {
		t.Errorf("%+v", better)
	}
	if v := verdict(fakeRun(base, []float64{101, 99, 102, 98, 100, 101}, "OK")).Verdict; v != verdictUnclear {
		t.Errorf("zgomot: %s", v)
	}
	if v := verdict(fakeRun(base, []float64{80, 70, 85, 75, 90, 80}, "OK")).Verdict; v != verdictRejects {
		t.Errorf("scor mult mai mic: %s", v)
	}
	// Un singur meci nu ajunge nici pentru bine, nici pentru rău.
	if v := verdict(fakeRun(base[:1], []float64{200}, "OK")).Verdict; v != verdictFew {
		t.Errorf("un meci: %s", v)
	}
	if v := verdict(fakeRun(base[:1], []float64{50}, "OK")).Verdict; v != verdictFew {
		t.Errorf("un meci slab: %s", v)
	}
	// Calificarea pierdută respinge oricât de bun ar fi scorul.
	if v := verdict(fakeRun(base, []float64{200, 200, 200, 200, 200, 200}, "DNQ")).Verdict; v != verdictRejects {
		t.Errorf("descalificat: %s", v)
	}
}

func TestSignTest(t *testing.T) {
	for _, c := range []struct {
		better, worse int
		want          float64
	}{{0, 0, 1}, {6, 0, 0.03125}, {5, 1, 0.21875}, {3, 3, 1}} {
		if got := signTest(c.better, c.worse); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("%d/%d: %v", c.better, c.worse, got)
		}
	}
}

func TestThreeRoundsKeepWorstStatus(t *testing.T) {
	r := fakeRun([]float64{1, 2, 3, 4, 5, 6, 7}, []float64{1, 1, 1, 1, 1, 1, 1}, "OK")
	r.Matches[4].Bots[0].Status = "DNQ"
	got := threeRounds(r, 0)
	if got.Groups != 2 || got.MeanTotal != 10.5 || got.Qualified != 50 {
		t.Errorf("%+v", got)
	}
}

func TestReportSurvivesFailedMatches(t *testing.T) {
	r := fakeRun([]float64{100}, []float64{110}, "OK")
	r.Matches = append(r.Matches, Match{Plan: Plan{Index: 1, Pair: 1}, Error: "serverul | nu a pornit"})
	empty := &Run{Name: "gol", Variants: r.Variants, Matches: r.Matches[1:]}
	dir := t.TempDir()
	for _, run := range []*Run{r, empty} {
		s, err := writeReport(dir, run, defaultThresholds())
		if err != nil {
			t.Fatal(err)
		}
		if s.Failed != 1 {
			t.Errorf("eșuate: %d", s.Failed)
		}
		if err := appendHistory(filepath.Join(dir, "istoric.csv"), run, s); err != nil {
			t.Fatal(err)
		}
		var reread Run
		if err := writeJSON(filepath.Join(dir, "run.json"), run); err != nil {
			t.Fatal(err)
		}
		if err := readJSON(filepath.Join(dir, "run.json"), &reread); err != nil {
			t.Fatal(err)
		}
	}
}

func TestParseMicro(t *testing.T) {
	text := "goos: windows\nBenchmarkPrice-16    \t 1000000\t      1042 ns/op\t      16 B/op\t       1 allocs/op\nBenchmarkEstimateAll/40-16 \t 100\t 12.5 ns/op\nPASS\n"
	got := parseMicro(text)
	want := []Micro{{"Price", 1042, 16, 1}, {"EstimateAll/40", 12.5, 0, 0}}
	if !slices.Equal(got, want) {
		t.Errorf("%+v", got)
	}
}

func TestProxyDelaysAndCutsStream(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/stream" {
			w.(http.Flusher).Flush()
			<-r.Context().Done()
			return
		}
		w.Write([]byte("ok"))
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	p, url, err := startProxy(ctx, server.URL, 100*time.Millisecond, 0)
	if err != nil {
		t.Fatal(err)
	}

	start := time.Now()
	resp, err := http.Get(url + "/x")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if string(body) != "ok" || time.Since(start) < 90*time.Millisecond {
		t.Errorf("răspuns %q după %v", body, time.Since(start))
	}

	// O conexiune nouă, ca fluxul să fie primul lucru de pe ea.
	client := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
	stream, err := client.Get(url + "/stream")
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Body.Close()
	p.cut()
	done := make(chan struct{})
	go func() {
		io.Copy(io.Discard, stream.Body)
		close(done)
	}()
	select {
	case <-done:
	case <-ctx.Done():
		t.Fatal("fluxul nu a fost tăiat")
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.cuts != 1 {
		t.Errorf("tăieri: %d", p.cuts)
	}
}

func TestScenarioIgnoresHowItWasRun(t *testing.T) {
	a, _ := profileConfig("standard")
	b := a
	b.Parallel, b.Micro, b.Profile = 3, false, "altul"
	if scenario(a, "x") != scenario(b, "x") {
		t.Error("aceleași condiții de joc")
	}
	b.Ticks++
	if scenario(a, "x") == scenario(b, "x") || scenario(a, "x") == scenario(a, "y") || strings.TrimSpace(scenario(a, "x")) == "" {
		t.Error("condiții diferite")
	}
}
