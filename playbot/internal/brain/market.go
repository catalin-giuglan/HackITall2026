package brain

import (
	"slices"

	"github.com/hackathon/playbot/internal/client"
)

// Adaptarea la cât plătesc ceilalți. Comparăm prețul de închidere al
// avanposturilor bune cu un reper fix (cât am da pe ele cu banii de la început)
// și, dacă piața e scumpă, ridicăm limita pe cele bune.

var (
	marketCap        = 0.0 // cu cât putem ridica cel mult limita; 0 = oprit
	marketMinQuality = 1.5 // ridicăm doar pe avanposturile de la calitatea asta în sus
)

const (
	marketQuality = 1.0 // la vânzările de la calitatea asta în sus ne uităm
	marketWindow  = 5   // ultimele vânzări: prețurile scad pe parcursul licitației
	marketSamples = 3   // sub atât nu tragem concluzii
	// Peste atât din cash nu urcăm: altfel nu mai rămâne pentru al doilea.
	marketCashShare = 0.5
)

// market ține minte raporturile preț/reper din licitația curentă.
type market struct {
	cash   int64             // cash-ul de la început: cel mai mare văzut
	refs   map[int64]float64 // runda deschisă -> reperul ei
	ratios []float64
}

// open reține reperul rundei care s-a deschis.
func (m *market) open(roundID int64, in AuctionInput) {
	m.cash = max(m.cash, in.Cash)
	for _, rival := range in.Rivals {
		m.cash = max(m.cash, rival.Cash)
	}
	quality := min(in.Estimate.Quality, maxQuality)
	if quality < marketQuality || m.cash <= 0 {
		return
	}
	ref := float64(m.cash) * firstFraction * quality
	if in.Pool.Remaining > 0 {
		ref *= 1 + poolSwing*(1-2*in.Pool.BetterShare())
	}
	if m.refs == nil {
		m.refs = make(map[int64]float64)
	}
	m.refs[roundID] = ref
}

// close adaugă vânzarea. Rundele nevândute sau luate pe minim nu spun nimic
// despre cât sunt dispuși ceilalți să dea. Un eveniment repetat nu se numără.
func (m *market) close(a client.AuctionEvent, minBid int64) {
	ref, ok := m.refs[a.RoundId]
	if !ok {
		return
	}
	delete(m.refs, a.RoundId)
	if a.CurrentHighBid <= max(minBid, 1) || ref <= 0 {
		return
	}
	m.ratios = append(m.ratios, float64(a.CurrentHighBid)/ref)
	if len(m.ratios) > marketWindow {
		m.ratios = m.ratios[len(m.ratios)-marketWindow:]
	}
}

// factor este cu cât ridicăm limita: mediana ultimelor raporturi, între 1 și
// marketCap. Nu coborâm limita când piața e ieftină: oferim oricum în pași.
func (m *market) factor() float64 {
	if marketCap <= 1 || len(m.ratios) < marketSamples {
		return 1
	}
	sorted := slices.Clone(m.ratios)
	slices.Sort(sorted)
	n := len(sorted)
	median := (sorted[(n-1)/2] + sorted[n/2]) / 2
	return max(1, min(median, marketCap))
}

// marketLimit ridică limita pe un avanpost foarte bun după factorul pieței, fără
// să treacă prin asta de marketCashShare din cash.
func marketLimit(in AuctionInput, quality float64, limit int64) int64 {
	if marketCap <= 1 || in.Market <= 1 || quality < marketMinQuality {
		return limit
	}
	raised := int64(float64(limit) * min(in.Market, marketCap))
	return max(limit, min(raised, int64(float64(in.Cash)*marketCashShare)))
}
