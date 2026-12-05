package brain

import (
	"math"

	"github.com/hackathon/playbot/internal/client"
)

// Cererea. Calcule comune pentru preț, contracte și evaluare, ca să nu se
// contrazică.

// Valorile implicite ale serverului; API-ul nu le expune.
const (
	demandPerCustomer = 1.5
	demandElasticityK = 3.0
)

// ReservationPrice întoarce R: 3 × media prețurilor forajelor.
// Presupune un singur produs, ca pe harta locală.
func ReservationPrice(suppliers []client.Supplier) float64 {
	if len(suppliers) == 0 {
		return 0
	}
	var sum float64
	for _, s := range suppliers {
		sum += float64(s.PricePerUnit)
	}
	return demandElasticityK * sum / float64(len(suppliers))
}

// MaxDemand întoarce M pentru un avanpost în PLAYING: suma, pe zonele lui, din
// rotunjit(rotunjit(populație × reputația lui / reputațiile deținute) × 1,5).
func MaxDemand(storeID int64, zones []client.ZoneStat) float64 {
	var total float64
	for _, z := range zones {
		var mine, owned float64
		for _, s := range z.Stores {
			if s.StoreId == storeID {
				mine = s.Rating
				owned += s.Rating
			} else if s.OwnerTeam != "" {
				owned += s.Rating
			}
		}
		if mine > 0 {
			customers := math.Round(float64(z.Population) * mine / owned)
			total += math.Round(customers * demandPerCustomer)
		}
	}
	return total
}

// DemandAt întoarce cererea la un preț: M × max(0, 1 − preț / R).
func DemandAt(price, r, maxDemand float64) float64 {
	if r <= 0 {
		return 0
	}
	return maxDemand * math.Max(0, 1-price/r)
}
