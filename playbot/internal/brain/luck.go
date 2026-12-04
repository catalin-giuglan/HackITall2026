package brain

import "math/rand/v2"

// Puțină întâmplare în licitație, ca sumele și momentul ofertei să nu poată fi
// ghicite și să nu cadă fix peste ale unei echipe cu o logică asemănătoare.
//
// Se trage o singură dată pe rundă: DecideBid e chemat de mai multe ori în
// aceeași rundă și trebuie să dea același răspuns. Limita (BidLimit) și regula
// anti-descalificare nu depind de ea.

// maxWindowCut este cât din fereastra de ofertare putem tăia, cel mult.
const maxWindowCut = 0.4

// Luck sunt abaterile unei runde. Valoarea zero înseamnă fără variație.
type Luck struct {
	Amount float64 // abatere relativă a sumelor: -0,1 = cu 10% mai puțin
	Window float64 // cât din fereastră tăiem (ofertăm mai târziu), 0..maxWindowCut
}

// DrawLuck întoarce abaterile rundei cu numărul round. Același seed dă aceleași
// valori.
func DrawLuck(seed uint64, round int, variation float64) Luck {
	if variation <= 0 {
		return Luck{}
	}
	rng := rand.New(rand.NewPCG(seed, uint64(round)))
	return Luck{
		Amount: variation * (2*rng.Float64() - 1),
		Window: min(maxWindowCut, 2*variation*rng.Float64()),
	}
}
