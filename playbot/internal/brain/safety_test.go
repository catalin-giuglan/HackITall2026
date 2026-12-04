package brain

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/hackathon/playbot/internal/client"
)

// contest construiește o licitație cu atâtea avanposturi și echipe, maxim 2 de echipă.
func contest(outposts, teams int) (*MapModel, []string) {
	state := &client.GameStateInfo{
		Phase:            "AUCTION",
		AuctionSettings:  client.AuctionSettings{MaxStoresPerTeam: 2},
		TeamDisplayNames: map[string]string{},
	}
	for i := range teams {
		state.TeamDisplayNames[fmt.Sprint(i)] = ""
	}
	names := make([]string, outposts)
	for i := range names {
		names[i] = fmt.Sprintf("avanpost %02d", i)
		state.Stores = append(state.Stores, client.PublicStore{Name: names[i]})
	}
	return NewMapModel(state, nil), names
}

func open(m *MapModel, name string) {
	m.ObserveAuction(client.AuctionEvent{StoreName: name, Status: "OPEN"})
}

// closeRound închide runda; winner gol = nimeni n-a oferit.
func closeRound(m *MapModel, name, winner string) {
	ev := client.AuctionEvent{StoreName: name, Status: "CLOSED", WinOutcome: "NO_BIDS"}
	if winner != "" {
		ev.CurrentLeader, ev.WinOutcome = winner, "HIGH_BIDDER"
	}
	m.ObserveAuction(ev)
}

func checkMargin(t *testing.T, m *MapModel, current string, myStores, margin int, must bool) {
	t.Helper()
	if got := SafetyMargin(m, current, myStores); got != margin {
		t.Errorf("%s: marjă %d, așteptat %d", current, got, margin)
	}
	if got := MustBid(m, current, myStores); got != must {
		t.Errorf("%s: MustBid %v, așteptat %v", current, got, must)
	}
}

func TestOneUnsoldOutpostIsAllowed(t *testing.T) {
	m, names := contest(40, 20)
	open(m, names[0])
	checkMargin(t, m, names[0], 0, 2, false)

	closeRound(m, names[0], "") // primul nevândut
	open(m, names[1])
	checkMargin(t, m, names[1], 0, 1, true)

	closeRound(m, names[1], "rival") // vândut altcuiva: marja nu se schimbă
	open(m, names[2])
	checkMargin(t, m, names[2], 0, 1, true)

	closeRound(m, names[2], "")
	open(m, names[3])
	checkMargin(t, m, names[3], 0, 0, true)

	closeRound(m, names[3], "noi")
	open(m, names[4])
	if MustBid(m, names[4], 1) {
		t.Error("cu un avanpost regula nu se mai aplică")
	}
}

func TestMissedCloseEventDoesNotInflateMargin(t *testing.T) {
	m, names := contest(40, 20)
	open(m, names[0]) // închiderea se pierde
	open(m, names[1])
	checkMargin(t, m, names[1], 0, 1, true)
}

func TestFewerOutpostsThanSlotsForcesBidding(t *testing.T) {
	m, names := contest(24, 20)
	open(m, names[0])
	checkMargin(t, m, names[0], 0, -14, true)
}

func TestUnknownRulesForceBidding(t *testing.T) {
	m, names := contest(40, 0)
	open(m, names[0])
	checkMargin(t, m, names[0], 0, 0, true)
}

// Oricum ar licita ceilalți, dacă oferim doar când MustBid cere și nu mai
// licitează nimeni, terminăm cu cel puțin un avanpost.
func TestRuleAlwaysLeavesUsWithAnOutpost(t *testing.T) {
	for seed := range uint64(5000) {
		rng := rand.New(rand.NewPCG(seed, 1))
		m, names := contest(40, 20)
		appetite := rng.Float64() // șansa ca un rival să vrea un avanpost
		var stores [19]int
		mine := 0
		for _, name := range names {
			open(m, name)
			var free []int
			for r, n := range stores {
				if n < 2 {
					free = append(free, r)
				}
			}
			switch {
			case len(free) > 0 && rng.Float64() < appetite:
				r := free[rng.IntN(len(free))]
				stores[r]++
				closeRound(m, name, fmt.Sprint("rival ", r))
			case MustBid(m, name, mine):
				mine++
				closeRound(m, name, "noi")
			default:
				closeRound(m, name, "")
			}
		}
		if mine == 0 {
			t.Fatalf("seed %d (apetit %.2f): am rămas fără avanpost", seed, appetite)
		}
	}
}
