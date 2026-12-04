package client

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// sseServer answers every connection with serve and counts the connections.
func sseServer(t *testing.T, serve func(w http.ResponseWriter, r *http.Request, flush func())) (*Client, *atomic.Int32) {
	t.Helper()
	var connections atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		connections.Add(1)
		w.Header().Set("Content-Type", "text/event-stream")
		serve(w, r, w.(http.Flusher).Flush)
	}))
	t.Cleanup(server.Close)
	return New(server.URL, "key"), &connections
}

const tickEvent = "event:tick\ndata:{\"tick\":1,\"phase\":\"PLAYING\"}\n\n"

func TestSilentStreamReconnects(t *testing.T) {
	c, connections := sseServer(t, func(w http.ResponseWriter, r *http.Request, flush func()) {
		fmt.Fprint(w, tickEvent)
		flush()
		<-r.Context().Done() // dead connection: open, but nothing more arrives
	})
	c.idleTimeout = 200 * time.Millisecond
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	events := c.StreamEvents(ctx)
	for i := range 2 {
		select {
		case ev := <-events:
			if ev.Tick == nil {
				t.Fatalf("event %d: %+v", i, ev)
			}
		case <-ctx.Done():
			t.Fatalf("no second connection; connections: %d", connections.Load())
		}
	}
}

func TestHeartbeatKeepsStreamOpen(t *testing.T) {
	c, connections := sseServer(t, func(w http.ResponseWriter, r *http.Request, flush func()) {
		for r.Context().Err() == nil {
			fmt.Fprint(w, "event:heartbeat\ndata:{}\n\n")
			flush()
			time.Sleep(50 * time.Millisecond)
		}
	})
	c.idleTimeout = 400 * time.Millisecond
	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()
	for ev := range c.StreamEvents(ctx) {
		t.Errorf("a heartbeat is not a game event: %+v", ev)
	}
	if n := connections.Load(); n != 1 {
		t.Errorf("connections: %d", n)
	}
}

func TestDroppedEventsAreCounted(t *testing.T) {
	c, _ := sseServer(t, func(w http.ResponseWriter, r *http.Request, flush func()) {
		for range 300 {
			fmt.Fprint(w, tickEvent)
		}
		flush()
		<-r.Context().Done()
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	events := c.StreamEvents(ctx) // nobody reads
	for c.dropped.Load() < 300-int64(cap(events)) {
		if ctx.Err() != nil {
			t.Fatalf("dropped %d", c.dropped.Load())
		}
		time.Sleep(10 * time.Millisecond)
	}
}
