package brain

import (
	"context"
	"log/slog"
	"math"
	"time"

	"github.com/hackathon/playbot/internal/client"
)

// Licitația văzută din Runner. Deciziile sunt în auction.go; aici strângem
// datele pentru ele și trimitem ofertele.

// onAuctionEvent primește deschiderea și închiderea rundelor.
func (r *Runner) onAuctionEvent(ctx context.Context, a client.AuctionEvent) {
	if a.Status == "CLOSED" {
		r.onRoundClosed(ctx, a)
		return
	}
	if a.RoundId != r.seenRound { // același eveniment poate veni de mai multe ori
		r.onRoundOpened(ctx, a)
	}
}

func (r *Runner) onRoundClosed(ctx context.Context, a client.AuctionEvent) {
	slog.Info("runda închisă", "avanpost", a.StoreName, "castigator", a.CurrentLeader,
		"suma", a.CurrentHighBid, "rezultat", a.WinOutcome)
	r.observeRoundClosed(a)
	r.market.close(a, r.World.Map.Settings.MinBid)
	r.syncOwners(ctx)
	r.refreshMoney(ctx)
}

// onRoundOpened pregătește o rundă nouă și scrie în log cât am da.
func (r *Runner) onRoundOpened(ctx context.Context, a client.AuctionEvent) {
	// Rundele se deschid în ordinea numerelor: un salt înseamnă runde pierdute.
	if r.seenRound != 0 && a.RoundId > r.seenRound+1 {
		r.blind = true
	}
	r.seenRound = a.RoundId
	r.rounds++
	r.luck = DrawLuck(r.Config.Seed, r.rounds, r.Config.Variation)
	r.calibrate(a)
	// Un eveniment de închidere pierdut ne-ar lăsa cu proprietari vechi.
	r.syncOwners(ctx)
	r.refreshMoney(ctx)

	in := r.auctionInput(a)
	r.observeRoundOpen(a, in)
	r.market.open(a.RoundId, in)
	slog.Info("runda deschisă", "avanpost", a.StoreName, "calitate", math.Round(in.Estimate.Quality*100)/100,
		"limita", BidLimit(in), "marja", in.Margin, "obligatoriu", in.MustBid, "asteptam", in.MustBid && waiting(in), "piata", math.Round(in.Market*100)/100, "avem", in.MyStores,
		"mai_bune", in.Pool.Better, "ramase", in.Pool.Remaining, "runde_pierdute", r.blind)
}

// calibrate estimează diferența dintre ceasul nostru și al serverului. Termenul
// e dat în ceasul serverului: runda s-a deschis la termen − durată. Orice
// observație dă o margine de sus, deci păstrăm minimul. Doar prima rundă văzută
// cu oferte e sărită: probabil am intrat la mijlocul ei.
func (r *Runner) calibrate(a client.AuctionEvent) {
	duration := time.Duration(r.World.Map.Settings.RoundDurationSeconds) * time.Second
	if duration <= 0 || (r.rounds <= 1 && a.CurrentHighBid != 0) {
		return
	}
	offset := time.Since(time.UnixMilli(a.EndsAtEpochMs).Add(-duration))
	if !r.haveOffset || offset < r.clockOffset {
		r.clockOffset, r.haveOffset = offset, true
	}
}

// bidPause este cât așteptăm între două încercări de ofertă.
func bidPause(settings AuctionSettings) time.Duration {
	cooldown := time.Duration(settings.BidCooldownMs) * time.Millisecond
	if cooldown <= 0 {
		cooldown = defaultCooldown
	}
	return cooldown + cooldownMargin
}

// auctionInput strânge tot ce îi trebuie lui DecideBid pentru runda deschisă.
func (r *Runner) auctionInput(a client.AuctionEvent) AuctionInput {
	m := r.World.Map
	mine := r.World.myStores()
	ticks := r.Config.PlayingTicks
	if ticks <= 0 {
		ticks = 600
	}
	params := ValuationParams{ContractDuration: r.maxDuration, PlayingTicks: ticks}
	estimate := EstimateOutpost(m, a.StoreName, params)
	var pool Pool
	if !r.Config.IgnorePool {
		pool = RemainingPool(m, estimate, params)
	}
	return AuctionInput{
		Round:       a,
		Estimate:    estimate,
		Pool:        pool,
		Luck:        r.luck,
		TimeLeft:    time.Until(time.UnixMilli(a.EndsAtEpochMs).Add(r.clockOffset)),
		MyName:      r.World.MyName,
		Cash:        r.World.Cash,
		MyStores:    mine,
		RoundsLeft:  r.World.roundsLeft(a.StoreName),
		TotalStores: len(m.Outposts),
		Margin:      SafetyMargin(m, a.StoreName, mine),
		MustBid:     MustBid(m, a.StoreName, mine) || (r.blind && mine == 0),
		Blind:       r.blind,
		Market:      r.market.factor(),
		Rivals:      r.World.rivals(),
		Settings:    m.Settings,
	}
}

// onAuction rulează cât timp o rundă este deschisă și trimite oferta.
func (r *Runner) onAuction(ctx context.Context) {
	round := r.World.Round
	if round == nil || r.World.Phase != "AUCTION" || time.Since(r.lastBid) < bidPause(r.World.Map.Settings) {
		return
	}
	started := time.Now()
	in := r.auctionInput(*round)
	amount, ok := DecideBid(in)
	r.Config.Metrics.Duration("decision.auction", time.Since(started))
	if !ok {
		return
	}
	r.lastBid = time.Now()
	c, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	err := r.Client.PlaceBid(c, round.RoundId, amount)
	// Cât durează dus-întors și cât mai era la trimitere: pe rețeaua de la
	// concurs arată cât de târziu putem licita.
	took, left := time.Since(r.lastBid).Milliseconds(), in.TimeLeft.Milliseconds()
	r.observeBid(err)
	r.Config.Metrics.Sample("auction.time_left_ms", float64(left))
	if err != nil {
		slog.Warn("ofertă respinsă", "avanpost", round.StoreName, "suma", amount,
			"dus_intors_ms", took, "ramas_ms", left, "err", err)
		return
	}
	slog.Info("ofertă", "avanpost", round.StoreName, "suma", amount, "dus_intors_ms", took, "ramas_ms", left)
	// Până vine evenimentul, ținem minte că noi conducem.
	round.CurrentHighBid, round.CurrentLeader = amount, r.World.MyName
}

// syncOwners ia câștigătorii de la server (nu din cine conducea) și pune imediat
// un preț pe avanposturile noastre: fără preț marfa se dă gratis.
func (r *Runner) syncOwners(ctx context.Context) {
	c, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	state, err := r.Client.GetGameState(c)
	if err != nil {
		slog.Warn("nu am putut citi proprietarii", "err", err)
		return
	}
	for _, s := range state.Stores {
		o := r.World.Map.Outposts[s.Name]
		if o == nil || s.Owner == "" {
			continue
		}
		o.Owner, o.Auctioned = s.Owner, true
		if s.Owner == r.World.MyName && r.stores[s.Id] == nil {
			memory := r.memory(s.Id)
			for _, k := range skus(r.World.Suppliers) {
				r.setPrice(ctx, s.Id, memory, k, emptyShelfPrice(r.World.Suppliers, k))
			}
		}
	}
}

// refreshMoney aduce la zi soldurile, al nostru și ale rivalilor.
func (r *Runner) refreshMoney(ctx context.Context) {
	c, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	board, err := r.Client.GetLeaderboard(c)
	if err != nil {
		slog.Warn("nu am putut citi clasamentul", "err", err)
		return
	}
	r.World.setLeaderboard(board)
	if me, err := r.Client.GetMe(c); err == nil {
		r.World.Cash = me.Balance
	}
}
