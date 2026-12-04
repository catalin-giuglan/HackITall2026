// Package brain conține botul echipei.
//
// Funcțiile Price, PlanContracts și DecideBid doar calculează: nu fac cereri la
// server, nu citesc ceasul și nu țin stare ascunsă. Primesc totul ca parametru.
//
// Structurile din acest fișier sunt înțelegerea dintre cei trei: le schimbăm
// doar dacă suntem toți de acord.
package brain

import (
	"time"

	"github.com/hackathon/playbot/internal/client"
)

// PriceInput este tot ce primește Price pentru un avanpost.
type PriceInput struct {
	R         float64 // prețul la care cererea e zero
	UnitCost  float64 // cost pe unitate livrată
	Stock     int     // pe raft acum
	Incoming  int     // livrare sigură în tick-ul următor
	Capacity  int     // capacitatea raftului
	MaxDemand float64 // M, cererea la preț zero
	State     PriceState
}

// PriceState sunt corecțiile pe care le învățăm în timpul meciului, per avanpost.
type PriceState struct {
	Discount     float64 // a, reducerea pentru concurență
	DemandFactor float64 // α, corecția cererii prognozate
}

// Observation este ce s-a întâmplat într-un avanpost în tick-ul trecut.
type Observation struct {
	PrevStock     int
	Delivered     int
	Stock         int
	ForecastSales float64 // câte unități prognozasem că vindem
	Rating        float64
	ZoneAvgRating float64
	HasRivals     bool // alte avanposturi deținute în zonele noastre
}

// SupplyInput este tot ce primește PlanContracts.
type SupplyInput struct {
	Tick        int64
	TicksLeft   int64 // din parametru, până aflăm altfel
	MaxDuration int
	Cash        int64
	Stores      []StoreSupply
	Suppliers   []client.Supplier
}

// StoreSupply este un avanpost de aprovizionat.
type StoreSupply struct {
	ID            int64
	Capacity      int
	Stock         int
	ExpectedSales float64                // cererea la prețul de profit, NU la prețul de moment
	Contracts     []client.ContractState // inclusiv cele abia trimise
}

// AuctionInput este tot ce primește DecideBid pentru runda deschisă.
type AuctionInput struct {
	Round       client.AuctionEvent
	ZoneNames   []string      // zonele avanpostului; TODO: client.AuctionEvent nu le citește încă
	TimeLeft    time.Duration // deja corectat cu ceasul serverului
	MyName      string
	Cash        int64
	MyStores    int
	RoundsLeft  int
	TotalStores int            // pentru calitatea medie a unui avanpost
	Zones       map[string]int // numele zonei -> populația
	Rivals      []Rival
	Settings    AuctionSettings
}

// Rival este ce știm despre altă echipă.
type Rival struct {
	Name   string
	Cash   int64
	Stores int
}

// AuctionSettings reflectă auctionSettings din GET /game/state.
type AuctionSettings struct {
	StartingBalance      int64 `json:"startingBalance"`
	RoundDurationSeconds int   `json:"roundDurationSeconds"`
	PollIntervalMs       int64 `json:"pollIntervalMs"`
	BidCooldownMs        int64 `json:"bidCooldownMs"`
	MaxStoresPerTeam     int   `json:"maxStoresPerTeam"`
	MinBid               int64 `json:"minBid"`
	MaxBid               int64 `json:"maxBid"`
}
