package brain

import (
	"testing"
	"time"
)

// restoreParams pune la loc valorile după un test care le schimbă.
func restoreParams(t *testing.T) {
	t.Helper()
	window := bidWindow
	saved := make(map[string]float64, len(auctionNumbers))
	for name, p := range auctionNumbers {
		saved[name] = *p.value
	}
	t.Cleanup(func() {
		bidWindow = window
		for name, p := range auctionNumbers {
			*p.value = saved[name]
		}
	})
}

// Implicitele sunt cele din bot-v1; dacă se schimbă una, să fie cu intenție.
func TestAuctionParamDefaults(t *testing.T) {
	want := map[string]float64{
		"firstFraction": 0.30, "secondFraction": 0.25, "desperateFraction": 0.60,
		"maxQuality": 2, "qualityExponent": 1, "firstMinQuality": 0.7, "secondMinQuality": 0.9,
		"openingShare": 0.5, "secondOpeningShare": 0, "raiseShare": 1.0 / 6, "poolSwing": 0.25, "secondMaxBetter": 0.4,
		"secondProfitShare": 0,
		"mustMinQuality":    0, "mustLastShare": 0.5, "desperateLastShare": 0.2,
	}
	if len(want) != len(auctionNumbers) || bidWindow != 2*time.Second {
		t.Fatalf("parametri: %d, fereastră %v", len(auctionNumbers), bidWindow)
	}
	for name, value := range want {
		if got := *auctionNumbers[name].value; got != value {
			t.Errorf("%s = %v, așteptat %v", name, got, value)
		}
	}
}

func TestSetAuctionParam(t *testing.T) {
	restoreParams(t)
	for _, spec := range []string{"firstMinQuality=1.0", "bidWindow=1500ms"} {
		if err := SetAuctionParam(spec); err != nil {
			t.Fatalf("%s: %v", spec, err)
		}
	}
	if firstMinQuality != 1 || bidWindow != 1500*time.Millisecond {
		t.Errorf("firstMinQuality %v, bidWindow %v", firstMinQuality, bidWindow)
	}
	for _, spec := range []string{"firstFraction", "nuexista=1", "firstFraction=1.5",
		"firstFraction=-0.1", "firstFraction=NaN", "maxQuality=+Inf", "bidWindow=0s", "bidWindow=2",
		"secondOpeningShare=-0.01", "secondOpeningShare=1.01",
		"secondProfitShare=-0.01", "secondProfitShare=1.01", "secondProfitShare=NaN"} {
		if err := SetAuctionParam(spec); err == nil {
			t.Errorf("%q ar fi trebuit respins", spec)
		}
	}
	if firstFraction != 0.30 {
		t.Errorf("o valoare respinsă nu are voie să schimbe nimic: %v", firstFraction)
	}
}

// Exponentul lasă avanpostul mediu la fel, ridică limita pe cele bune și o
// coboară pe cele slabe.
func TestQualityExponent(t *testing.T) {
	restoreParams(t)
	limit := func(quality float64) int64 {
		return BidLimit(AuctionInput{Cash: 100000, Margin: 5,
			Estimate: Estimate{Quality: quality, ContractCost: 1000}})
	}
	average, good, poor := limit(1), limit(1.5), limit(0.8)
	if err := SetAuctionParam("qualityExponent=1.5"); err != nil {
		t.Fatal(err)
	}
	if limit(1) != average || limit(1.5) <= good || limit(0.8) >= poor {
		t.Errorf("mediu %d->%d, bun %d->%d, slab %d->%d",
			average, limit(1), good, limit(1.5), poor, limit(0.8))
	}
}
