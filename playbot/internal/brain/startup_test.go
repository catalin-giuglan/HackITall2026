package brain

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hackathon/playbot/internal/client"
)

// startupRunner pornește un server care răspunde la /teams/me cu status
// primele failures dăți, apoi normal. Întoarce și câte cereri au venit.
func startupRunner(t *testing.T, status int, failures int32) (*Runner, *atomic.Int32) {
	t.Helper()
	pause := startupPause
	startupPause = time.Millisecond
	t.Cleanup(func() { startupPause = pause })

	fake := &fakeServer{state: `{"phase":"LOBBY","stores":[{"id":1,"name":"Unu"}]}`}
	asked := new(atomic.Int32)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/teams/me" && asked.Add(1) <= failures {
			http.Error(w, "nu acum", status)
			return
		}
		fake.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)
	return &Runner{Client: client.New(server.URL, "cheie")}, asked
}

func TestStartupRetriesUntilServerAnswers(t *testing.T) {
	for _, status := range []int{500, 503, 429, 404} {
		r, asked := startupRunner(t, status, 3)
		me, err := r.connect(context.Background())
		if err != nil || me.TeamName != "noi" || asked.Load() != 4 {
			t.Fatalf("HTTP %d: %v, %d cereri", status, err, asked.Load())
		}
		if r.World.Map == nil || r.World.Cash != 100000 {
			t.Errorf("HTTP %d: harta sau banii lipsesc", status)
		}
	}
}

func TestStartupStopsOnRefusedKey(t *testing.T) {
	for _, status := range []int{401, 403} {
		r, asked := startupRunner(t, status, 1000)
		if _, err := r.connect(context.Background()); err == nil || asked.Load() != 1 {
			t.Errorf("HTTP %d: %v, %d cereri", status, err, asked.Load())
		}
	}
}

func TestStartupStopsWhenCancelled(t *testing.T) {
	r, _ := startupRunner(t, 500, 1<<30)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, err := r.connect(ctx); err == nil {
		t.Error("trebuia să se oprească odată cu botul")
	}
}
