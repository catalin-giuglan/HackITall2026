package telemetry

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestSummarize(t *testing.T) {
	values := make([]float64, 100)
	for i := range values {
		values[i] = float64(100 - i) // în ordine inversă
	}
	d := Summarize(values)
	if d.Count != 100 || d.P50 != 50 || d.P95 != 95 || d.P99 != 99 || d.Max != 100 || d.Mean != 50.5 {
		t.Errorf("%+v", d)
	}
	if Summarize(nil) != (Dist{}) {
		t.Error("gol")
	}
}

func TestNilRecorderDoesNothing(t *testing.T) {
	var r *Recorder
	r.Add("a", 1)
	r.Set("a", 1)
	r.Max("a", 1)
	r.Duration("a", time.Second)
	r.Record("a", 1)
	<-r.SampleResources(context.Background())
	if r.Busy() != 0 || r.Transport(nil) != http.DefaultTransport {
		t.Error("un Recorder nil nu măsoară nimic")
	}
}

func TestTransportCountsByRoute(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			w.WriteHeader(http.StatusTooManyRequests)
		}
	}))
	defer server.Close()
	r := New()
	c := &http.Client{Transport: r.Transport(nil)}
	for _, request := range []struct{ method, path string }{{"GET", "/stores/7"}, {"GET", "/stores/8"}, {"PUT", "/stores/7/pricing"}} {
		req, _ := http.NewRequest(request.method, server.URL+request.path, nil)
		resp, err := c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
	}
	got := r.Report()
	if got.Counters["api.requests.GET /stores/{id}"] != 2 || got.Counters["api.status.429"] != 1 ||
		got.Counters["api.errors.PUT /stores/{id}/pricing"] != 1 || got.Dists["api.latency"].Count != 3 || r.Busy() <= 0 {
		t.Errorf("%+v", got)
	}
}

func TestResourcesAreReported(t *testing.T) {
	r := New()
	ctx, cancel := context.WithCancel(context.Background())
	done := r.SampleResources(ctx)
	time.Sleep(600 * time.Millisecond)
	cancel()
	<-done
	g := r.Report().Gauges
	for _, name := range []string{"mem.rss_peak_mb", "mem.heap_peak_mb", "mem.alloc_mb", "proc.goroutines_peak"} {
		if g[name] <= 0 {
			t.Errorf("%s = %v", name, g[name])
		}
	}
}
