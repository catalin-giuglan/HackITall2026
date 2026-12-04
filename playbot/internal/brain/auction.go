package brain

// Omul 3. Vezi PLAN_MODULE.md, secțiunea 5.

// DecideBid întoarce suma de oferit acum; ok = false înseamnă că nu oferim.
//
// Teste de trecut: conducem -> nu; avem deja maximul de avanposturi -> nu;
// mai sunt 8 s -> nu; oferta curentă peste limită -> nu;
// fără rivali eligibili -> oferta minimă.
//
// De reglat: fracțiunile din cash pentru primul și al doilea avanpost,
// K (câți împart o zonă, de pornire 3), pasul și momentul ofertei.
func DecideBid(in AuctionInput) (amount int64, ok bool) {
	// TODO: nu oferi dacă conduci sau ai deja numărul maxim de avanposturi
	// TODO: M estimat = Σ populația zonelor / K × 1,5, limitat de raft
	// TODO: limita = cash × fracțiune × calitate / calitatea medie
	// TODO: fără niciun avanpost și puține runde rămase -> crește mult fracțiunea
	// TODO: rivali eligibili: niciunul -> oferta minimă; nu depăși soldul lor maxim + 1
	// TODO: așteaptă până TimeLeft scade sub circa 1,5 s
	// TODO: oferta curentă + un pas, doar dacă e sub limită
	return 0, false
}
