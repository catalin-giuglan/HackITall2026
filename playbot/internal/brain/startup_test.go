package brain

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hackathon/playbot/internal/client"
)

func TestRunRecoversFromTemporaryStartupFailures(t *testing.T) {
	var teamCalls, mapCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/teams/me":
			if teamCalls.Add(1) <= 2 {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			fmt.Fprint(w, `{"teamName":"noi","balance":100000}`)
		case "/game/state":
			if mapCalls.Add(1) == 1 {
				w.WriteHeader(http.StatusBadGateway)
				return
			}
			fmt.Fprint(w, `{"phase":"LOBBY"}`)
		case "/suppliers":
			fmt.Fprint(w, `[]`)
		case "/stream":
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprint(w, "event:tick\ndata:{\"tick\":1,\"phase\":\"PLAYING\"}\n\n")
			fmt.Fprint(w, "event:tick\ndata:{\"tick\":2,\"phase\":\"FINISHED\"}\n\n")
			w.(http.Flusher).Flush()
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	r := &Runner{Client: client.New(server.URL, "test-key")}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	if err := r.Run(ctx); err != nil {
		t.Fatal(err)
	}
	if teamCalls.Load() != 4 || mapCalls.Load() < 2 {
		t.Fatalf("team requests=%d, game-state requests=%d", teamCalls.Load(), mapCalls.Load())
	}
}

func TestRunStopsWhenStartupAuthenticationFails(t *testing.T) {
	for _, status := range []int{http.StatusUnauthorized, http.StatusForbidden} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				calls.Add(1)
				w.WriteHeader(status)
			}))
			defer server.Close()
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			r := &Runner{Client: client.New(server.URL, "invalid-test-key")}
			if err := r.Run(ctx); err == nil || !strings.Contains(err.Error(), fmt.Sprintf("HTTP %d", status)) {
				t.Fatalf("authentication error = %v", err)
			}
			if calls.Load() != 1 {
				t.Fatalf("authentication failure caused %d requests", calls.Load())
			}
		})
	}
}

func TestRunStopsWhenCancelledDuringStartup(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		cancel()
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()
	r := &Runner{Client: client.New(server.URL, "test-key")}
	if err := r.Run(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("startup cancellation error = %v", err)
	}
}
