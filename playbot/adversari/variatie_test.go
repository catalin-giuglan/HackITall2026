package main

import "testing"

func TestVary(t *testing.T) {
	base, err := loadProfile("lunetist")
	if err != nil {
		t.Fatal(err)
	}
	if vary(base, 0, 7, 1) != base || varyRound(base.Auction, 0, 7, 1, 3) != base.Auction {
		t.Error("variație 0 trebuie să lase profilul neschimbat")
	}
	if vary(base, 0.25, 7, 1) != vary(base, 0.25, 7, 1) {
		t.Error("același seed trebuie să dea aceleași valori")
	}
	if vary(base, 0.25, 7, 1) == vary(base, 0.25, 7, 2) {
		t.Error("două copii ale profilului trebuie să difere")
	}
	if vary(base, 0.25, 7, 1) == vary(base, 0.25, 8, 1) {
		t.Error("alt seed trebuie să dea alte valori")
	}
	for i := range 200 {
		p := vary(base, 0.25, uint64(i), 1)
		if err := p.validate(); err != nil {
			t.Fatalf("seed %d: %v", i, err)
		}
		if f := p.Auction.Fraction / base.Auction.Fraction; f < 0.75 || f > 1.25 {
			t.Fatalf("seed %d: limită în afara intervalului: %.2f", i, f)
		}
	}
}
