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
	Premiums    map[int64]int64 // foraj -> cât oferim peste prețul de listă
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
	Estimate    Estimate      // evaluarea avanpostului (valuation.go)
	TimeLeft    time.Duration // deja corectat cu ceasul serverului
	MyName      string
	Cash        int64
	MyStores    int
	RoundsLeft  int // cu tot cu cea curentă
	TotalStores int
	Margin      int  // SafetyMargin (safety.go)
	MustBid     bool // runda nu are voie să rămână fără ofertă
	Blind       bool // am pierdut runde: RoundsLeft și Margin nu sunt de încredere
	Rivals      []Rival
	Settings    AuctionSettings
	Pool        Pool // ce urmează la licitație (pool.go)
	Luck        Luck // abaterea aleatoare a rundei (luck.go)

	SecondMarginalValue      float64 // profitul suplimentar estimat pe meci
	SecondMarginalValueKnown bool
}

// Rival este ce știm despre altă echipă.
type Rival struct {
	Name   string
	Cash   int64
	Stores int
}

// AuctionSettings sunt regulile licitației, din GET /game/state.
type AuctionSettings = client.AuctionSettings
