package brain

import "github.com/hackathon/playbot/internal/client"

// World este ce știm despre joc. Parte comună.
//
// TODO: de completat în internal/client (vezi PLAN_MODULE.md, secțiunea 2.1):
//   - zoneNames în AuctionEvent
//   - auctionSettings, zone și proprietari în GameStateInfo
//   - citirea clasamentului și anularea unui contract
//   - mesajul de eroare și Retry-After la cererile respinse
//   - canal de evenimente mai mare și pauză la reconectare
type World struct {
	// Fix pe durata unei runde.
	MyName    string
	Settings  AuctionSettings
	Suppliers []client.Supplier

	// Se schimbă la fiecare tick.
	Phase       string
	Tick        int64
	Leaderboard []client.LeaderboardEntry
	Zones       []client.ZoneStat      // populație, reputații, proprietari
	Stores      []client.StoreState    // doar avanposturile noastre
	Contracts   []client.ContractState // doar contractele noastre

	// Licitație.
	Round      *client.AuctionEvent // runda deschisă, nil dacă nu există
	RoundsSeen int
	StoresWon  map[string]int // echipă -> avanposturi câștigate
}

// Apply actualizează lumea cu un eveniment de pe fluxul SSE.
func (w *World) Apply(ev client.Event) {
	// TODO: tick, zone-stats, market, contracts, auction.
	// TODO: protejează accesul concurent (mutex), ca în internal/game.
}
