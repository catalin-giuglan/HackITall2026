package brain

import (
	"context"

	"github.com/hackathon/playbot/internal/client"
)

// Runner leagă lumea de funcțiile de decizie și trimite cererile. Parte comună.
type Runner struct {
	Client *client.Client
	World  *World
}

// Run consumă evenimentele până la finalul meciului sau până la anularea ctx.
func (r *Runner) Run(ctx context.Context) error {
	// TODO: citește starea inițială (și din nou după fiecare reconectare).
	// TODO: în PLAYING, decide după evenimentul "contracts" (ultimul din tick).
	// TODO: în AUCTION, decide la fiecare eveniment și la un cronometru de circa 200 ms.
	return nil
}

// onPlayingTick rulează o dată pe tick în PLAYING.
func (r *Runner) onPlayingTick(ctx context.Context) {
	// TODO: 1. calculează M pentru fiecare avanpost.
	// TODO: 2. Adapt, apoi Price; trimite prețul doar dacă s-a schimbat.
	// TODO: 3. PlanContracts; trimite cererile și ține minte ce ai trimis.
	// TODO: 4. logTick.
}

// onAuction rulează cât timp o rundă este deschisă.
func (r *Runner) onAuction(ctx context.Context) {
	// TODO: corectează diferența dintre ceasul nostru și al serverului.
	// TODO: construiește AuctionInput, apelează DecideBid, trimite oferta.
	// TODO: confirmă câștigătorul din /game/state, nu din cine conducea.
	// TODO: la câștig, pune imediat prețul de raft gol (R rotunjit în sus).
}

// logTick scrie o linie CSV pe tick și avanpost, pentru analiză și pitch.
func (r *Runner) logTick() {
	// TODO: tick, cash, avere, stoc, cumpărat, vândut, preț, reputație, M, a, α.
}
