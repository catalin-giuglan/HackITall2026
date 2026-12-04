package brain

// Regula anti-descalificare. Parte comună; o folosește DecideBid.
//
// Fără niciun avanpost suntem descalificați. Celelalte echipe pot câștiga doar
// atâtea runde câte locuri libere au. Dacă runde rămase sunt mai multe, restul
// nu ni le poate lua nimeni, cu condiția să nu treacă fără ofertă.

// SafetyMargin întoarce câte dintre rundele rămase, inclusiv cea curentă, nu ne
// pot fi luate de ceilalți. current este avanpostul scos acum la licitație,
// myStores câte avanposturi avem (din GET /teams/me).
//
// Marja scade cu 1 la fiecare avanpost rămas nevândut. O rundă câștigată de
// altcineva n-o schimbă. La 0 sau sub 0 nu mai avem nicio garanție.
//
// Apartenența rundelor trecute vine din ObserveAuction; un bot pornit în mijlocul
// licitației nu știe ce a rămas nevândut și supraestimează marja.
func SafetyMargin(m *MapModel, current string, myStores int) int {
	if m.Teams <= 0 || m.Settings.MaxStoresPerTeam <= 0 {
		return 0 // nu știm regulile: presupunem ce e mai rău
	}
	remaining, owned := 0, 0
	for name, o := range m.Outposts {
		if name == current || (!o.Offered && !o.Auctioned) {
			remaining++
		}
		if o.Owner != "" && name != current {
			owned++
		}
	}
	othersFree := (m.Teams-1)*m.Settings.MaxStoresPerTeam - max(owned-myStores, 0)
	return remaining - max(othersFree, 0)
}

// MustBid spune dacă runda curentă nu are voie să se încheie fără ofertă de la
// noi sau de la altcineva. Când e true:
//   - dacă nu a oferit nimeni, oferim cel puțin minimul;
//   - dacă oferă deja altcineva, nu suntem obligați să-l depășim;
//   - cu marja 0 sau mai mică, merită să luptăm pentru orice rundă.
//
// E nevoie de ea doar cât timp n-avem niciun avanpost. Cu marja 1, a lăsa runda
// să treacă nevândută ne-ar lăsa fără rezervă.
func MustBid(m *MapModel, current string, myStores int) bool {
	return myStores == 0 && SafetyMargin(m, current, myStores) <= 1
}
