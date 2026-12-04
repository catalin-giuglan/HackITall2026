package brain

import (
	"testing"
	"time"
)

func TestDrawLuck(t *testing.T) {
	if DrawLuck(1, 1, 0) != (Luck{}) {
		t.Error("variație 0 nu trebuie să dea abatere")
	}
	if DrawLuck(7, 3, 0.15) != DrawLuck(7, 3, 0.15) {
		t.Error("același seed și aceeași rundă trebuie să dea aceeași abatere")
	}
	if DrawLuck(7, 3, 0.15) == DrawLuck(7, 4, 0.15) || DrawLuck(7, 3, 0.15) == DrawLuck(8, 3, 0.15) {
		t.Error("altă rundă sau alt seed trebuie să dea altă abatere")
	}
	for i := range 500 {
		l := DrawLuck(uint64(i), 1, 0.5)
		if l.Amount < -0.5 || l.Amount > 0.5 || l.Window < 0 || l.Window > maxWindowCut {
			t.Fatalf("seed %d: %+v", i, l)
		}
	}
}

func TestLuckStaysWithinLimit(t *testing.T) {
	for i := range 500 {
		in := round()
		in.Luck = DrawLuck(uint64(i), 1, 0.5)
		in.TimeLeft = time.Second // sub fereastra cea mai îngustă (2 s × 0,6)
		for _, high := range []int64{0, 10000, 29000} {
			in.Round.CurrentHighBid, in.Round.CurrentLeader = high, ""
			amount, ok := DecideBid(in)
			if !ok || amount > BidLimit(in) || amount <= high {
				t.Fatalf("seed %d, oferta %d: %d (%v), limită %d", i, high, amount, ok, BidLimit(in))
			}
		}
	}
}

func TestLuckKeepsMustBid(t *testing.T) {
	in := round()
	in.Estimate.Quality, in.MustBid, in.Margin = 0.3, true, 1
	in.Luck = Luck{Amount: -0.5, Window: maxWindowCut}
	if amount, ok := DecideBid(in); !ok || amount != 1 {
		t.Errorf("oferta obligatorie: %d (%v)", amount, ok)
	}
}
