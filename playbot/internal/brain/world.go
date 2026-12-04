package brain

import "github.com/hackathon/playbot/internal/client"

// World este ce știm despre joc. Parte comună. E folosit dintr-o singură
// gorutină (bucla din Runner), deci nu are nevoie de mutex.
type World struct {
	// Fix pe durata unui joc.
	MyName    string
	Map       *MapModel
	Suppliers []client.Supplier

	// Se schimbă la fiecare tick.
	Phase       string
	Tick        int64
	Cash        int64
	Leaderboard []client.LeaderboardEntry
	Zones       []client.ZoneStat      // populație, reputații, proprietari
	Stores      []client.StoreState    // doar avanposturile noastre
	Contracts   []client.ContractState // doar contractele noastre

	// Licitație.
	Round *client.AuctionEvent // runda deschisă, nil dacă nu există
}

// Apply actualizează lumea cu un eveniment de pe fluxul SSE.
func (w *World) Apply(ev client.Event) {
	switch {
	case ev.Tick != nil:
		w.Phase, w.Tick = ev.Tick.Phase, ev.Tick.Tick
		w.setLeaderboard(ev.Tick.Leaderboard)
	case ev.ZoneStats != nil:
		w.Zones = ev.ZoneStats.Zones
		w.Map.ObserveZoneStats(*ev.ZoneStats)
	case ev.Market != nil:
		w.Stores = ev.Market.Stores
	case ev.Contracts != nil:
		w.Contracts = ev.Contracts.Contracts
	case ev.Auction != nil:
		a := *ev.Auction
		w.Phase = "AUCTION"
		w.Map.ObserveAuction(a)
		if a.Status == "OPEN" {
			w.Round = &a
		} else if w.Round != nil && w.Round.RoundId == a.RoundId {
			w.Round = nil
		}
	}
}

func (w *World) setLeaderboard(entries []client.LeaderboardEntry) {
	w.Leaderboard = entries
	for _, e := range entries {
		if e.TeamName == w.MyName {
			w.Cash = e.Balance
		}
	}
}

// myStores numără avanposturile câștigate de noi.
func (w *World) myStores() int {
	n := 0
	for _, o := range w.Map.Outposts {
		if o.Owner == w.MyName {
			n++
		}
	}
	return n
}

// rivals întoarce soldul și avanposturile celorlalte echipe.
func (w *World) rivals() []Rival {
	stores := make(map[string]int)
	for _, o := range w.Map.Outposts {
		stores[o.Owner]++
	}
	var rivals []Rival
	for _, e := range w.Leaderboard {
		if e.TeamName != w.MyName {
			rivals = append(rivals, Rival{Name: e.TeamName, Cash: e.Balance, Stores: stores[e.TeamName]})
		}
	}
	return rivals
}

// roundsLeft numără rundele rămase, cu tot cu cea curentă.
func (w *World) roundsLeft(current string) int {
	n := 0
	for name, o := range w.Map.Outposts {
		if name == current || (!o.Offered && !o.Auctioned) {
			n++
		}
	}
	return n
}
