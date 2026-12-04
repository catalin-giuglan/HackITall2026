// Package strategy contains the bot's decision logic.
// The NaiveStrategy is intentionally simple — it's meant to be readable,
// not competitive. A smarter bot would extend or replace this.
package strategy

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/hackathon/playbot/internal/client"
	"github.com/hackathon/playbot/internal/game"
)

// Config holds the numeric knobs that control the bot's behavior.
// These are set from CLI flags in main.go.
type Config struct {
	BidMultiplier float64 // fraction of balance to bid in auctions
	MaxStores     int     // stop bidding after winning this many stores
	PriceMargin   float64 // markup over supplier cost (e.g. 1.2 = 20% above cost)
	ContractQty   int     // units per tick per supplier contract
	ContractDur   int     // duration in ticks per supplier contract
	MaxContracts  int     // max suppliers per store, one live contract with each
}

// Contract updates reach the bot after the tick that triggers the strategy, so a
// contract we just signed is missing from the next snapshot. For this many ticks
// we trust our own record instead of signing it a second time.
const confirmWindowTicks = 3

// supplyKey identifies the contract between one store and one supplier.
type supplyKey struct{ storeId, supplierId int64 }

// NaiveStrategy plays the game with simple fixed rules.
type NaiveStrategy struct {
	cfg    Config
	client *client.Client
	state  *game.State

	// lastBidRounds tracks round IDs we already placed a bid on this auction
	// phase to avoid spamming bids every tick for the same round.
	lastBidRounds map[int64]bool

	// pricedSlots tracks which (storeId, category, tier) combinations have
	// already been priced so we don't spam the server with repeat calls.
	// map key format: "storeId:productCategory:qualityTier"
	// This is intentionally never reset — prices don't change during a game.
	pricedSlots map[string]bool

	// submittedAt holds the tick of our last accepted contract per store and supplier.
	submittedAt map[supplyKey]int64
}

// New creates a NaiveStrategy.
func New(cfg Config, c *client.Client, s *game.State) *NaiveStrategy {
	return &NaiveStrategy{
		cfg:           cfg,
		client:        c,
		state:         s,
		lastBidRounds: make(map[int64]bool),
		pricedSlots:   make(map[string]bool),
		submittedAt:   make(map[supplyKey]int64),
	}
}

// OnTick is called once per game tick. It reads the current game state,
// decides what to do, and fires the appropriate REST calls.
func (n *NaiveStrategy) OnTick(ctx context.Context) {
	// Take a consistent snapshot — this copies the state so we don't need
	// to hold any lock while we do our decision logic.
	snap := n.state.Snapshot()

	slog.Debug("tick", "tick", snap.Tick, "phase", snap.Phase, "balance", snap.Balance,
		"stores", len(snap.MyStores), "contracts", len(snap.Contracts))

	switch snap.Phase {
	case "AUCTION":
		n.handleAuction(ctx, snap)
	case "PLAYING":
		n.handleContracts(ctx, snap)
		n.handlePricing(ctx, snap)
	case "FINISHED":
		n.logFinalPosition(snap)
	}
}

// handleAuction decides whether to bid and how much, iterating all open rounds.
func (n *NaiveStrategy) handleAuction(ctx context.Context, snap game.Snapshot) {
	var latestDeadline int64
	for _, auction := range snap.ActiveAuctions {
		latestDeadline = max(latestDeadline, auction.EndsAtEpochMs)
	}
	var candidates []*client.AuctionEvent
	for _, auction := range snap.ActiveAuctions {
		// All rounds in a parallel batch share a deadline. An older batch
		// can still be in the snapshot if its CLOSED events were missed.
		if auction.EndsAtEpochMs > 0 && auction.EndsAtEpochMs < latestDeadline {
			continue
		}
		if auction.CurrentLeader != snap.TeamName && !n.lastBidRounds[auction.RoundId] {
			candidates = append(candidates, auction)
		}
	}
	if len(candidates) == 0 {
		return
	}

	// CLOSED reports the highest bidder, even when the server awarded the
	// store to someone else. Read actual owners before applying our store cap.
	readCtx, cancel := context.WithTimeout(ctx, time.Second)
	world, err := n.client.GetGameState(readCtx)
	if err != nil && readCtx.Err() == nil {
		// An unchanged OPEN round may not emit another event to trigger a retry.
		world, err = n.client.GetGameState(readCtx)
	}
	cancel()
	if err != nil {
		slog.Warn("auction: could not read store owners", "err", err)
		return
	}
	if world.Phase != "AUCTION" {
		return
	}
	if world.Stores == nil {
		slog.Warn("auction: game state did not include store owners")
		return
	}
	owned := 0
	for _, store := range world.Stores {
		if store.Owner == snap.TeamName {
			owned++
		}
	}
	if owned >= n.cfg.MaxStores {
		slog.Debug("auction: sitting out, enough stores", "wonStores", owned)
		return
	}
	for _, auction := range candidates {
		n.handleSingleAuction(ctx, auction)
	}
}

// handleSingleAuction runs the bid logic for one open auction round.
func (n *NaiveStrategy) handleSingleAuction(ctx context.Context, auction *client.AuctionEvent) {
	// Ask the server for the live balance: no tick events arrive during the
	// auction, so the value in the snapshot is still the one from the lobby (0).
	me, err := n.client.GetMe(ctx)
	if err != nil {
		slog.Warn("auction: could not read balance", "err", err)
		return
	}

	// If another team reaches our budget limit, leave the store to them.
	amount := min(int64(float64(me.Balance)*n.cfg.BidMultiplier), me.Balance)
	if amount < 1 || amount <= auction.CurrentHighBid {
		slog.Debug("auction: passing", "store", auction.StoreName, "limit", amount, "currentHigh", auction.CurrentHighBid)
		return
	}

	slog.Info("auction: placing bid", "store", auction.StoreName, "amount", amount, "currentHigh", auction.CurrentHighBid)
	if err := n.client.PlaceBid(ctx, auction.RoundId, amount); err != nil {
		slog.Warn("auction: bid failed", "err", err)
		return
	}
	n.lastBidRounds[auction.RoundId] = true
}

// handleContracts keeps every store we own supplied.
func (n *NaiveStrategy) handleContracts(ctx context.Context, snap game.Snapshot) {
	// Contracts are paid upfront, so keep track of what is left to spend this tick.
	budget := snap.Balance
	for _, store := range snap.MyStores {
		budget = n.handleStoreContracts(ctx, snap, store.StoreId, budget)
	}
}

// handleStoreContracts spreads one store's supply over several suppliers: at most
// one live contract per supplier, cheapest suppliers first, up to the configured maximum.
// It returns what remains of the budget.
func (n *NaiveStrategy) handleStoreContracts(ctx context.Context, snap game.Snapshot, storeId, budget int64) int64 {
	// Suppliers this store already has a contract with (ACTIVE or QUEUED).
	covered := make(map[int64]bool)
	for _, c := range snap.Contracts {
		if c.StoreId == storeId && (c.Status == "ACTIVE" || c.Status == "QUEUED") {
			covered[c.SupplierId] = true
		}
	}
	// Plus those we signed so recently that the snapshot may not show them yet.
	for key, tick := range n.submittedAt {
		if key.storeId == storeId && snap.Tick-tick < confirmWindowTicks {
			covered[key.supplierId] = true
		}
	}

	// Sort a copy: the snapshot shares its supplier list with the game state.
	suppliers := slices.Clone(snap.Suppliers)
	slices.SortStableFunc(suppliers, func(a, b client.Supplier) int {
		return int(a.PricePerUnit - b.PricePerUnit)
	})

	for _, sup := range suppliers {
		if len(covered) >= n.cfg.MaxContracts {
			return budget // already at the limit
		}
		if covered[sup.Id] {
			continue
		}

		cost := sup.PricePerUnit * int64(n.cfg.ContractQty) * int64(n.cfg.ContractDur)
		if cost > budget {
			return budget // the remaining suppliers are not cheaper
		}

		req := client.ContractRequest{
			SupplierId:      sup.Id,
			StoreId:         storeId,
			QuantityPerTick: n.cfg.ContractQty,
			OfferedPrice:    sup.PricePerUnit, // offer exactly cost; server sorts by offered price DESC
			DurationTicks:   n.cfg.ContractDur,
		}
		slog.Info("contracts: submitting", "supplier", sup.Name, "storeId", storeId, "price", sup.PricePerUnit)
		if err := n.client.SubmitContract(ctx, req); err != nil {
			slog.Warn("contracts: submit failed", "supplier", sup.Name, "err", err)
			continue
		}
		covered[sup.Id] = true
		n.submittedAt[supplyKey{storeId, sup.Id}] = snap.Tick
		budget -= cost
	}
	return budget
}

// handlePricing sets shelf prices for products we have active contracts for.
func (n *NaiveStrategy) handlePricing(ctx context.Context, snap game.Snapshot) {
	if len(snap.MyStores) == 0 {
		return
	}

	// Build a lookup from supplierId → Supplier so we know the cost price.
	supplierById := make(map[int64]client.Supplier, len(snap.Suppliers))
	for _, s := range snap.Suppliers {
		supplierById[s.Id] = s
	}

	for _, store := range snap.MyStores {
		for _, contract := range snap.Contracts {
			if contract.Status != "ACTIVE" && contract.Status != "QUEUED" {
				continue
			}
			if contract.StoreId != store.StoreId {
				continue
			}

			sup, ok := supplierById[contract.SupplierId]
			if !ok {
				continue
			}

			// Have we already set a price for this slot?
			slotKey := fmt.Sprintf("%d:%s:%s", store.StoreId, sup.ProductCategory, sup.QualityTier)
			if n.pricedSlots[slotKey] {
				continue
			}

			// The store mixes suppliers, so mark up the dearest one for this product:
			// then no batch is sold below cost when the margin is at least 1.
			cost := sup.PricePerUnit
			for _, other := range snap.Suppliers {
				if other.ProductCategory == sup.ProductCategory && other.QualityTier == sup.QualityTier {
					cost = max(cost, other.PricePerUnit)
				}
			}
			price := int64(float64(cost) * n.cfg.PriceMargin)
			if price <= 0 {
				slog.Warn("pricing: computed price is zero or negative, skipping (check --price-margin)", "slotKey", slotKey)
				continue
			}
			req := client.PricingRequest{
				ProductCategory: sup.ProductCategory,
				QualityTier:     sup.QualityTier,
				Price:           price,
			}
			slog.Info("pricing: setting price", "store", store.StoreName,
				"category", sup.ProductCategory, "tier", sup.QualityTier, "price", price)
			if err := n.client.SetPricing(ctx, store.StoreId, req); err != nil {
				slog.Warn("pricing: set failed", "err", err)
				continue
			}
			n.pricedSlots[slotKey] = true
		}
	}
}

// logFinalPosition prints the bot's final leaderboard position.
func (n *NaiveStrategy) logFinalPosition(snap game.Snapshot) {
	for i, e := range snap.Leaderboard {
		if e.TeamName == snap.TeamName {
			slog.Info("game finished", "position", i+1, "team", e.TeamName,
				"score", e.Score, "balance", e.Balance, "totalRevenue", e.TotalRevenue)
			return
		}
	}
	slog.Info("game finished — could not find team in leaderboard",
		"teamName", snap.TeamName, "leaderboard_size", len(snap.Leaderboard))
}
