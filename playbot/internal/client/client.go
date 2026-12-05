// Package client handles all HTTP communication with the game server.
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync/atomic"
	"time"
)

// Client sends REST requests to the game server on behalf of one team.
type Client struct {
	baseURL string
	apiKey  string
	http    *http.Client // reuse one HTTP client for connection pooling

	idleTimeout time.Duration // silence after which the stream reconnects; 0 = default
	dropped     atomic.Int64  // stream events discarded because the reader was behind
	latestTick  atomic.Int64  // highest gameplay tick read, even while the consumer is behind

	// OnStream, when set, is told when the stream connects and when it is lost.
	// It runs on the stream goroutine. Set it before StreamEvents.
	OnStream func(connected bool)
}

// SetTransport replaces the HTTP transport, so requests can be measured.
func (c *Client) SetTransport(rt http.RoundTripper) { c.http.Transport = rt }

// Dropped is how many stream events were discarded so far.
func (c *Client) Dropped() int64 { return c.dropped.Load() }

// LatestGameplayTick is the newest playing or finished tick read from SSE.
func (c *Client) LatestGameplayTick() int64 { return c.latestTick.Load() }

// New creates a Client for the given server URL and team API key.
func New(baseURL, apiKey string) *Client {
	return &Client{
		baseURL: baseURL,
		apiKey:  apiKey,
		http:    &http.Client{},
	}
}

// GetSuppliers fetches the full supplier list from GET /suppliers.
// Called once at startup — the supplier list never changes during a game.
func (c *Client) GetSuppliers(ctx context.Context) ([]Supplier, error) {
	var suppliers []Supplier
	if err := c.get(ctx, "/suppliers", &suppliers); err != nil {
		return nil, err
	}
	return suppliers, nil
}

// GetMyTeamName resolves the real team name for this bot's API key via GET /teams/me.
// Called once at startup so the state can match leaderboard entries by name.
func (c *Client) GetMyTeamName(ctx context.Context) (string, error) {
	me, err := c.GetMe(ctx)
	if err != nil {
		return "", err
	}
	return me.TeamName, nil
}

// GetMe fetches the team name and current balance via GET /teams/me.
func (c *Client) GetMe(ctx context.Context) (*TeamInfo, error) {
	var result TeamInfo
	if err := c.get(ctx, "/teams/me", &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetGameState fetches the current phase and tick via GET /game/state.
func (c *Client) GetGameState(ctx context.Context) (*GameStateInfo, error) {
	var result GameStateInfo
	if err := c.get(ctx, "/game/state", &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetStore fetches the public details of one store via GET /stores/{id}.
func (c *Client) GetStore(ctx context.Context, id int64) (*StoreDetail, error) {
	var result StoreDetail
	if err := c.get(ctx, fmt.Sprintf("/stores/%d", id), &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetMap fetches the map geometry via GET /game/map.
func (c *Client) GetMap(ctx context.Context) (*MapInfo, error) {
	var result MapInfo
	if err := c.get(ctx, "/game/map", &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetLeaderboard fetches every team's public standing via GET /leaderboard.
func (c *Client) GetLeaderboard(ctx context.Context) ([]LeaderboardEntry, error) {
	var result []LeaderboardEntry
	if err := c.get(ctx, "/leaderboard", &result); err != nil {
		return nil, err
	}
	return result, nil
}

// PlaceBid submits a bid for the current auction round via POST /auction/bid.
func (c *Client) PlaceBid(ctx context.Context, roundId, amount int64) error {
	return c.post(ctx, "/auction/bid", BidRequest{RoundId: roundId, Amount: amount})
}

// SubmitContract submits a supplier contract via POST /contracts.
func (c *Client) SubmitContract(ctx context.Context, req ContractRequest) error {
	return c.post(ctx, "/contracts", req)
}

// SetPricing sets the shelf price for one product/quality slot via PUT /stores/{id}/pricing.
func (c *Client) SetPricing(ctx context.Context, storeId int64, req PricingRequest) error {
	return c.put(ctx, fmt.Sprintf("/stores/%d/pricing", storeId), req)
}

// CancelContract cancels one contract via DELETE /contracts/{id}.
func (c *Client) CancelContract(ctx context.Context, id int64) error {
	return c.sendJSON(ctx, http.MethodDelete, fmt.Sprintf("/contracts/%d", id), nil)
}

// --- internal helpers ---

// httpError keeps the server's message, which explains why a request was refused.
func httpError(method, path string, resp *http.Response) error {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 300))
	return fmt.Errorf("%s %s: HTTP %d %s", method, path, resp.StatusCode, bytes.TrimSpace(body))
}

func (c *Client) get(ctx context.Context, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("X-Api-Key", c.apiKey)
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return httpError(http.MethodGet, path, resp)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func (c *Client) post(ctx context.Context, path string, body any) error {
	return c.sendJSON(ctx, http.MethodPost, path, body)
}

func (c *Client) put(ctx context.Context, path string, body any) error {
	return c.sendJSON(ctx, http.MethodPut, path, body)
}

func (c *Client) sendJSON(ctx context.Context, method, path string, body any) error {
	b, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("X-Api-Key", c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return httpError(method, path, resp)
	}
	return nil
}
