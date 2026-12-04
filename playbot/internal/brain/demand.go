package brain

import "github.com/hackathon/playbot/internal/client"

// Calcule comune pentru preț și contracte, ca să nu se contrazică. Parte comună.

// ReservationPrice întoarce R: 3 × media prețurilor forajelor.
func ReservationPrice(suppliers []client.Supplier) float64 {
	// TODO
	return 0
}

// MaxDemand întoarce M pentru un avanpost: suma, pe zonele lui, din
// rotunjit(rotunjit(populație × reputația lui / reputațiile deținute) × 1,5).
func MaxDemand(storeID int64, zones []client.ZoneStat) float64 {
	// TODO
	return 0
}

// DemandAt întoarce cererea la un preț: M × max(0, 1 − preț / R).
func DemandAt(price, r, maxDemand float64) float64 {
	// TODO
	return 0
}
