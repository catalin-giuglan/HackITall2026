package brain

// Comparația cu ce urmează. Știm zonele tuturor avanposturilor de la început
// (GET /game/state), deci putem spune dacă cel scos acum la licitație e printre
// cele mai bune rămase sau urmează multe mai bune.

// betterMargin: un avanpost contează ca „mai bun” doar peste diferența asta.
const betterMargin = 1.02

// Pool rezumă ce a rămas de licitat. Valoarea zero înseamnă că nu comparăm.
type Pool struct {
	Remaining int // avanposturi care încă nu au fost licitate, fără cel curent
	Better    int // câte dintre ele sunt mai bune decât cel curent
}

// BetterShare este partea din cele rămase care e mai bună: 0 = acesta e cel
// mai bun, 1 = toate sunt mai bune.
func (p Pool) BetterShare() float64 {
	if p.Remaining <= 0 {
		return 0
	}
	return float64(p.Better) / float64(p.Remaining)
}

// RemainingPool compară avanpostul curent cu cele nelicitate. Dacă nu știm
// zonele cuiva, comparația n-ar fi dreaptă și întoarce valoarea zero.
func RemainingPool(m *MapModel, current Estimate, p ValuationParams) Pool {
	var pool Pool
	if current.Level != LevelZones {
		return pool
	}
	for name, o := range m.Outposts {
		if name == current.Name || o.Owner != "" || o.Auctioned {
			continue
		}
		e := EstimateOutpost(m, name, p)
		if e.Level != LevelZones {
			return Pool{}
		}
		pool.Remaining++
		if e.Quality > current.Quality*betterMargin {
			pool.Better++
		}
	}
	return pool
}
