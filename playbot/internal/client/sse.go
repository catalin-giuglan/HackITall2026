package client

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync/atomic"
	"time"
)

// Event is a discriminated union of all possible SSE event types.
// Only one field will be non-nil per event.
// Using a struct with pointer fields is idiomatic Go for sum types.
type Event struct {
	Tick      *TickEvent
	Auction   *AuctionEvent
	Market    *MarketEvent
	Contracts *ContractsEvent
	ZoneStats *ZoneStatsEvent

	Received time.Time // when the stream goroutine read it
}

// StreamEvents opens GET /stream and sends parsed events to the returned channel.
// It reconnects automatically if the connection drops.
// The channel is closed when ctx is cancelled.
func (c *Client) StreamEvents(ctx context.Context) <-chan Event {
	c.latestTick.Store(0)
	// Make a buffered channel so the SSE goroutine never blocks on send
	ch := make(chan Event, 256)

	// 'go' starts a goroutine — a lightweight concurrent function.
	// This goroutine runs concurrently with the caller.
	go func() {
		defer close(ch)
		for {
			// Check if the caller has cancelled (e.g. on shutdown)
			select {
			case <-ctx.Done():
				return
			default:
			}

			if err := c.readStream(ctx, ch); err != nil {
				if ctx.Err() != nil {
					return // context cancelled, stop cleanly
				}
				slog.Warn("SSE stream error, reconnecting in 2s", "err", err)
			}
			// Also pause after a clean close: reconnects are rate limited.
			select {
			case <-ctx.Done():
				return
			case <-time.After(2 * time.Second):
			}
		}
	}()

	return ch
}

// The server sends a heartbeat every 15 s, so a longer silence means the
// connection is dead even if no error was reported (typical on Wi-Fi).
const defaultIdleTimeout = 40 * time.Second

// readStream opens one SSE connection and reads events until an error occurs
// or nothing at all arrives for the idle timeout.
func (c *Client) readStream(parent context.Context, ch chan<- Event) error {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	idle := c.idleTimeout
	if idle <= 0 {
		idle = defaultIdleTimeout
	}
	var silent atomic.Bool
	watchdog := time.AfterFunc(idle, func() {
		silent.Store(true)
		cancel() // unblocks both the request and the body read
	})
	defer watchdog.Stop()
	silence := func(err error) error {
		if silent.Load() {
			return fmt.Errorf("stream: nothing received for %v", idle)
		}
		return err
	}

	url := fmt.Sprintf("%s/stream", c.baseURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	// SSE uses Accept: text/event-stream
	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("X-Api-Key", c.apiKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return silence(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("stream: HTTP %d", resp.StatusCode)
	}

	slog.Info("SSE stream connected")
	if c.OnStream != nil {
		c.OnStream(true)
		defer c.OnStream(false)
	}

	// SSE wire format:
	//   event: tick
	//   data: {"tick":1,...}
	//   (blank line = end of event)
	var eventName string
	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		watchdog.Reset(idle)
		line := scanner.Text()

		if line == "" {
			// Blank line resets for the next event
			eventName = ""
			continue
		}

		if strings.HasPrefix(line, "event:") {
			eventName = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
			continue
		}

		if strings.HasPrefix(line, "data:") {
			data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			if eventName == "heartbeat" {
				continue
			}
			ev, err := parseEvent(eventName, data)
			if err != nil {
				slog.Debug("failed to parse event", "name", eventName, "err", err)
				continue
			}
			ev.Received = time.Now()
			if tick := ev.Tick; tick != nil && (tick.Phase == "PLAYING" || tick.Phase == "FINISHED") && tick.Tick > c.latestTick.Load() {
				c.latestTick.Store(tick.Tick)
			}
			// Non-blocking send: if the channel is full, drop the event.
			// This prevents the SSE goroutine from backing up if strategy is slow.
			select {
			case ch <- ev:
			default:
				// Log the first and then every 100th, so a backlog is visible
				// without flooding the log.
				if n := c.dropped.Add(1); n == 1 || n%100 == 0 {
					slog.Warn("event channel full, dropping events", "name", eventName, "dropped", n)
				}
			}
		}
	}

	return silence(scanner.Err())
}

// parseEvent decodes a raw SSE data string into a typed Event.
func parseEvent(name, data string) (Event, error) {
	switch name {
	case "tick":
		var e TickEvent
		return Event{Tick: &e}, json.Unmarshal([]byte(data), &e)
	case "auction":
		var e AuctionEvent
		return Event{Auction: &e}, json.Unmarshal([]byte(data), &e)
	case "market":
		var e MarketEvent
		return Event{Market: &e}, json.Unmarshal([]byte(data), &e)
	case "contracts":
		var e ContractsEvent
		return Event{Contracts: &e}, json.Unmarshal([]byte(data), &e)
	case "zone-stats":
		var e ZoneStatsEvent
		return Event{ZoneStats: &e}, json.Unmarshal([]byte(data), &e)
	default:
		return Event{}, fmt.Errorf("unknown event: %q", name)
	}
}
