package brain

// Experiment OPRIT în toate variantele de concurs (mustMinQuality = 0, vezi
// settings.go). Ideea: dacă n-avem niciun avanpost, să așteptăm unul mai bun în
// loc să cumpărăm de siguranță unul slab. Testele n-au arătat un câștig. Cât e
// oprit, patient, holdDesperation și waiting întorc mereu false.

// patient spune dacă, fără niciun avanpost, ne permitem să așteptăm unul mai
// bun. Cât e true nu luptăm disperat și nu oferim minimul pe avanposturi slabe.
// Renunțăm la garanția din safety.go în schimbul calității. Un bot care a
// pierdut runde nu știe câte au rămas și nu așteaptă.
func patient(in AuctionInput) bool {
	return mustMinQuality > 0 && in.MyStores == 0 && !in.Blind && in.TotalStores > 0 &&
		float64(in.RoundsLeft) > mustLastShare*float64(in.TotalStores)
}

// holdDesperation amână oferta disperată când răbdarea e pornită. La sfârșitul
// răbdării marja e deja negativă, iar fără amânare am deschide cu jumătate din
// desperateFraction pe primul avanpost apărut, oricât de slab. Până atunci
// rămâne oferta minimă din MustBid. Se folosește doar fără niciun avanpost.
func holdDesperation(in AuctionInput) bool {
	if patient(in) {
		return true
	}
	return mustMinQuality > 0 && !in.Blind && in.TotalStores > 0 &&
		float64(in.RoundsLeft) > desperateLastShare*float64(in.TotalStores)
}

// waiting spune că lăsăm runda asta să treacă, deși siguranța ar cere o ofertă.
func waiting(in AuctionInput) bool {
	return patient(in) && in.Estimate.Quality < mustMinQuality
}
