package brain

import "testing"

func TestRemainingPool(t *testing.T) {
	m := localMap(t, 20)
	best := EstimateOutpost(m, "Malachite Salt Shop", crowded)
	if pool := RemainingPool(m, best, crowded); pool.Remaining != 23 || pool.Better != 0 {
		t.Errorf("cel mai bun avanpost: %+v", pool)
	}
	poor := EstimateOutpost(m, "Duneshade Trade Depot", crowded)
	if pool := RemainingPool(m, poor, crowded); pool.BetterShare() < 0.6 {
		t.Errorf("un avanpost slab trebuie să aibă multe peste el: %+v", pool)
	}
	// Cele deja licitate nu mai intră în comparație.
	m.Outposts["Malachite Salt Shop"].Auctioned = true
	if pool := RemainingPool(m, poor, crowded); pool.Remaining != 22 {
		t.Errorf("rămase: %d", pool.Remaining)
	}
	// Fără zone pentru toate, nu comparăm.
	partial := noGeometry(t, 20)
	e := offer(partial, "Malachite Salt Shop", "Sandsong Ridge")
	if pool := RemainingPool(partial, e, crowded); pool != (Pool{}) {
		t.Errorf("cu zone lipsă comparația trebuie să fie goală: %+v", pool)
	}
}

func TestBidLimitComparesWithRemaining(t *testing.T) {
	base := BidLimit(round())
	best, worst := round(), round()
	best.Pool = Pool{Remaining: 20, Better: 0}
	worst.Pool = Pool{Remaining: 20, Better: 20}
	if BidLimit(best) <= base || BidLimit(worst) >= base {
		t.Errorf("limite: cel mai bun %d, fără comparație %d, cel mai slab %d", BidLimit(best), base, BidLimit(worst))
	}
	// Al doilea loc nu se ocupă când vin multe mai bune, decât spre final.
	second := worst
	second.MyStores = 1
	if got := BidLimit(second); got != 0 {
		t.Errorf("al doilea, cu multe mai bune în urmă: %d", got)
	}
	second.RoundsLeft = 5
	if got := BidLimit(second); got == 0 {
		t.Error("spre final acceptăm și al doilea mai slab")
	}
}
