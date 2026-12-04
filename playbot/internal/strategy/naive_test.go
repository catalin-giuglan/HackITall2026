package strategy

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync/atomic"
	"testing"

	"github.com/hackathon/playbot/internal/client"
	"github.com/hackathon/playbot/internal/game"
)

func TestAuctionUsesAssignedOwners(t *testing.T) {
	tests := []struct {
		name          string
		closedLeaders []string
		world         string
		worldStatus   int
		retrySucceeds bool
		wantBid       bool
	}{
		{
			name:          "highest bidder lost one award",
			closedLeaders: []string{"Team Alpha", "Team Alpha"},
			world:         `{"phase":"AUCTION","stores":[{"owner":"Team Alpha"},{"owner":"Team Beta"},{"owner":null}]}`,
			wantBid:       true,
		},
		{
			name:          "fallback winner already at cap",
			closedLeaders: []string{"Team Alpha", "Team Beta"},
			world:         `{"phase":"AUCTION","stores":[{"owner":"Team Alpha"},{"owner":"Team Alpha"},{"owner":null}]}`,
		},
		{
			name:  "missed closed events",
			world: `{"phase":"AUCTION","stores":[{"owner":"Team Alpha"},{"owner":"Team Alpha"},{"owner":null}]}`,
		},
		{
			name:          "leading bid resulted in no award",
			closedLeaders: []string{"Team Alpha", "Team Alpha"},
			world:         `{"phase":"AUCTION","stores":[{"owner":null},{"owner":null},{"owner":null}]}`,
			wantBid:       true,
		},
		{
			name:        "ownership lookup failed",
			worldStatus: http.StatusServiceUnavailable,
		},
		{
			name:          "transient lookup failure during a quiet round",
			world:         `{"phase":"AUCTION","stores":[{"owner":"Team Alpha"},{"owner":null}]}`,
			worldStatus:   http.StatusServiceUnavailable,
			retrySucceeds: true,
			wantBid:       true,
		},
		{
			name:  "response missing ownership",
			world: `{"phase":"AUCTION"}`,
		},
		{
			name:  "server already entered playing",
			world: `{"phase":"PLAYING","stores":[{"owner":"Team Alpha"}]}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requests := make(chan string, 16)
			var storeReads atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests <- r.Method + " " + r.URL.Path
				switch r.Method + " " + r.URL.Path {
				case "GET /game/state":
					if read := storeReads.Add(1); tt.worldStatus != 0 && (read == 1 || !tt.retrySucceeds) {
						w.WriteHeader(tt.worldStatus)
						return
					}
					_, _ = w.Write([]byte(tt.world))
				case "GET /teams/me":
					_, _ = w.Write([]byte(`{"teamName":"Team Alpha","balance":70000}`))
				case "POST /auction/bid":
					var bid client.BidRequest
					if err := json.NewDecoder(r.Body).Decode(&bid); err != nil {
						t.Errorf("decode bid: %v", err)
						w.WriteHeader(http.StatusBadRequest)
						return
					}
					if bid.RoundId != 3 || bid.Amount != 21000 {
						t.Errorf("bid = %+v, want round 3 and 21000 from the live balance", bid)
					}
				default:
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
					w.WriteHeader(http.StatusNotFound)
				}
			}))
			defer server.Close()

			state := game.New("Team Alpha", 100000, nil)
			for i, leader := range tt.closedLeaders {
				state.Apply(client.Event{Auction: &client.AuctionEvent{
					RoundId: int64(i + 1), Status: "CLOSED", CurrentLeader: leader,
				}})
			}
			state.Apply(client.Event{Auction: &client.AuctionEvent{
				RoundId: 3, Status: "OPEN", CurrentHighBid: 10000, CurrentLeader: "Team Beta",
			}})
			strategy := New(Config{BidMultiplier: 0.3, MaxStores: 2}, client.New(server.URL, ""), state)
			strategy.OnTick(context.Background())
			expected := []string{"GET /game/state"}
			if tt.worldStatus != 0 {
				expected = append(expected, "GET /game/state")
			}
			if tt.wantBid {
				expected = append(expected, "GET /teams/me", "POST /auction/bid")
				// Seeing the same OPEN event again cannot prompt a second offer.
				strategy.OnTick(context.Background())
			}

			close(requests)
			var actual []string
			for request := range requests {
				actual = append(actual, request)
			}
			if !slices.Equal(actual, expected) {
				t.Fatalf("requests = %v, want %v", actual, expected)
			}
		})
	}
}
