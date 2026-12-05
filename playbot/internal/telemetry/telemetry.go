// Package telemetry adună măsurători despre un meci, pentru benchmark.
// Toate metodele merg și pe un Recorder nil, caz în care nu fac nimic: botul
// pornit fără --metrics nu plătește nimic și nu se comportă altfel.
package telemetry

import (
	"encoding/json"
	"math"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strconv"
	"sync"
	"time"
)

// Recorder poate fi folosit din mai multe goroutine.
type Recorder struct {
	mu       sync.Mutex
	start    time.Time
	counters map[string]int64
	gauges   map[string]float64
	samples  map[string][]float64
	records  map[string][]any
	busy     time.Duration // timpul total petrecut în cereri REST
	res      resources
}

// Dist rezumă o mulțime de valori. Duratele sunt în milisecunde.
type Dist struct {
	Count int     `json:"count"`
	Mean  float64 `json:"mean"`
	P50   float64 `json:"p50"`
	P95   float64 `json:"p95"`
	P99   float64 `json:"p99"`
	Max   float64 `json:"max"`
}

// Report este ce se scrie în fișierul de metrici.
type Report struct {
	DurationSeconds float64            `json:"durationSeconds"`
	Counters        map[string]int64   `json:"counters"`
	Gauges          map[string]float64 `json:"gauges"`
	Dists           map[string]Dist    `json:"dists"`
	Records         map[string][]any   `json:"records"`
}

// New creează un Recorder gol.
func New() *Recorder {
	return &Recorder{
		start:    time.Now(),
		counters: make(map[string]int64),
		gauges:   make(map[string]float64),
		samples:  make(map[string][]float64),
		records:  make(map[string][]any),
	}
}

// Add adună delta la un contor.
func (r *Recorder) Add(name string, delta int64) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.counters[name] += delta
}

// Set fixează o valoare.
func (r *Recorder) Set(name string, value float64) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.gauges[name] = value
}

// Max păstrează cea mai mare valoare văzută.
func (r *Recorder) Max(name string, value float64) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if old, ok := r.gauges[name]; !ok || value > old {
		r.gauges[name] = value
	}
}

// Sample adaugă o valoare într-o distribuție.
func (r *Recorder) Sample(name string, value float64) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.samples[name] = append(r.samples[name], value)
}

// Duration adaugă o durată, în milisecunde.
func (r *Recorder) Duration(name string, d time.Duration) {
	r.Sample(name, float64(d)/float64(time.Millisecond))
}

// Record adaugă un eveniment într-o listă.
func (r *Recorder) Record(list string, item any) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.records[list] = append(r.records[list], item)
}

// Busy este timpul petrecut până acum în cereri REST. Diferența dintre două
// citiri separă timpul de calcul de cel de așteptat serverul.
func (r *Recorder) Busy() time.Duration {
	if r == nil {
		return 0
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.busy
}

// Summarize calculează distribuția; percentila e cea mai apropiată de rang.
func Summarize(values []float64) Dist {
	if len(values) == 0 {
		return Dist{}
	}
	sorted := slices.Clone(values)
	slices.Sort(sorted)
	sum := 0.0
	for _, v := range sorted {
		sum += v
	}
	at := func(p float64) float64 {
		i := int(math.Ceil(p*float64(len(sorted)))) - 1
		return sorted[min(max(i, 0), len(sorted)-1)]
	}
	return Dist{len(sorted), sum / float64(len(sorted)), at(0.50), at(0.95), at(0.99), sorted[len(sorted)-1]}
}

// Report face o copie a măsurătorilor de până acum.
func (r *Recorder) Report() Report {
	if r == nil {
		return Report{}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	out := Report{
		DurationSeconds: time.Since(r.start).Seconds(),
		Counters:        make(map[string]int64, len(r.counters)),
		Gauges:          make(map[string]float64, len(r.gauges)),
		Dists:           make(map[string]Dist, len(r.samples)),
		Records:         make(map[string][]any, len(r.records)),
	}
	for k, v := range r.counters {
		out.Counters[k] = v
	}
	for k, v := range r.gauges {
		out.Gauges[k] = v
	}
	for k, v := range r.samples {
		out.Dists[k] = Summarize(v)
	}
	for k, v := range r.records {
		out.Records[k] = slices.Clone(v)
	}
	return out
}

// WriteFile scrie raportul ca JSON.
func (r *Recorder) WriteFile(path string) error {
	data, err := json.MarshalIndent(r.Report(), "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

var numbers = regexp.MustCompile(`/\d+`)

// Route este cererea fără numerele din cale: "PUT /stores/{id}/pricing".
func Route(method, path string) string {
	return method + " " + numbers.ReplaceAllString(path, "/{id}")
}

type transport struct {
	r    *Recorder
	next http.RoundTripper
}

// Transport măsoară cererile: durata până la răspuns (rețea plus server), codul
// și erorile, pe fiecare rută. Fluxul SSE este doar numărat, fiindcă stă deschis.
func (r *Recorder) Transport(next http.RoundTripper) http.RoundTripper {
	if next == nil {
		next = http.DefaultTransport
	}
	if r == nil {
		return next
	}
	return &transport{r, next}
}

func (t *transport) RoundTrip(req *http.Request) (*http.Response, error) {
	route := Route(req.Method, req.URL.Path)
	stream := req.URL.Path == "/stream"
	start := time.Now()
	resp, err := t.next.RoundTrip(req)
	took := time.Since(start)

	t.r.Add("api.requests."+route, 1)
	if !stream {
		t.r.Duration("api.latency."+route, took)
		t.r.Duration("api.latency", took)
		t.r.mu.Lock()
		t.r.busy += took
		t.r.mu.Unlock()
	}
	switch {
	case err != nil:
		// La oprirea botului fluxul se închide cu o eroare care nu e a serverului.
		if req.Context().Err() == nil || !stream {
			t.r.Add("api.errors", 1)
			t.r.Add("api.errors."+route, 1)
			if os.IsTimeout(err) || req.Context().Err() != nil {
				t.r.Add("api.timeouts", 1)
			}
		}
	case resp.StatusCode >= 400:
		t.r.Add("api.errors", 1)
		t.r.Add("api.errors."+route, 1)
		t.r.Add("api.status."+strconv.Itoa(resp.StatusCode), 1)
	}
	return resp, err
}
