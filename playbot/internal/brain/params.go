package brain

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Reglaje pentru probe, fără cod nou: --param nume=valoare la cmd/mybot.
// Implicitele sunt în auction.go. Se schimbă doar la pornire, înainte de Run.

// auctionNumbers leagă numele din --param de valorile din auction.go.
// max = 0 înseamnă fără limită de sus.
var procurementMode int // 0: baseline, 1: observed free capacity, 2: bounded queue probes

var auctionNumbers = map[string]struct {
	value *float64
	max   float64
}{
	"firstFraction":      {&firstFraction, 1},
	"secondFraction":     {&secondFraction, 1},
	"desperateFraction":  {&desperateFraction, 1},
	"maxQuality":         {&maxQuality, 0},
	"qualityExponent":    {&qualityExponent, 0},
	"firstMinQuality":    {&firstMinQuality, 0},
	"secondMinQuality":   {&secondMinQuality, 0},
	"openingShare":       {&openingShare, 1},
	"secondOpeningShare": {&secondOpeningShare, 1},
	"secondProfitShare":  {&secondProfitShare, 1},
	"raiseShare":         {&raiseShare, 1},
	"poolSwing":          {&poolSwing, 1},
	"secondMaxBetter":    {&secondMaxBetter, 1},
	"mustMinQuality":     {&mustMinQuality, 0},
	"mustLastShare":      {&mustLastShare, 1},
	"desperateLastShare": {&desperateLastShare, 1},
}

// tradeNumbers sunt reglajele de prețuri (pricing.go).
var tradeNumbers = map[string]struct {
	value    *float64
	min, max float64
}{
	"maxDiscount":  {&maxDiscount, 0, 1},
	"discountStep": {&discountStep, 0, 1},
	"learnRate":    {&learnRate, 0, 1},
	"topUpShare":   {&topUpShare, 0, 1},
	"priceFactor":  {&priceFactor, 0.1, 10},
}

// tradeCounts sunt reglajele întregi de contracte (supply.go, runner.go).
var tradeCounts = map[string]struct {
	value *int64
	min   int64
}{
	"maxPremium":        {&maxPremium, 0},
	"premiumDecayTicks": {&premiumDecayTicks, 1},
	"shortContract":     {&shortContract, 1},
	"minContractTicks":  {&minContractTicks, 2}, // costul pe unitate împarte la d-1
	"stuckQueueTicks":   {&stuckQueueTicks, 1},
}

// setTradeParam schimbă un reglaj de contracte sau prețuri; found = numele există.
func setTradeParam(name, text string) (found bool, err error) {
	bad := fmt.Errorf("valoare greșită pentru %s: %q", name, text)
	if name == "procurementMode" {
		mode, err := strconv.Atoi(text)
		if err != nil || mode < 0 || mode > 2 {
			return true, bad
		}
		procurementMode = mode
		return true, nil
	}
	if p, ok := tradeNumbers[name]; ok {
		v, err := strconv.ParseFloat(text, 64)
		if err != nil || !(v >= p.min && v <= p.max) {
			return true, bad
		}
		*p.value = v
		return true, nil
	}
	if p, ok := tradeCounts[name]; ok {
		v, err := strconv.ParseInt(text, 10, 64)
		if err != nil || v < p.min || v > 1e9 {
			return true, bad
		}
		*p.value = v
		return true, nil
	}
	return false, nil
}

// AuctionParamNames întoarce numele acceptate de SetAuctionParam: licitație,
// contracte și prețuri.
func AuctionParamNames() []string {
	names := []string{"bidWindow", "procurementMode"}
	for name := range auctionNumbers {
		names = append(names, name)
	}
	for name := range tradeNumbers {
		names = append(names, name)
	}
	for name := range tradeCounts {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

// SetAuctionParam schimbă un reglaj dintr-un text "nume=valoare".
func SetAuctionParam(spec string) error {
	name, text, ok := strings.Cut(spec, "=")
	if !ok {
		return fmt.Errorf("se scrie nume=valoare")
	}
	if name == "bidWindow" {
		d, err := time.ParseDuration(text)
		if err != nil || d <= 0 {
			return fmt.Errorf("bidWindow este o durată pozitivă, de ex. 1s sau 1500ms")
		}
		bidWindow = d
		return nil
	}
	if found, err := setTradeParam(name, text); found {
		return err
	}
	p, ok := auctionNumbers[name]
	if !ok {
		return fmt.Errorf("parametru necunoscut %q; există: %s", name, strings.Join(AuctionParamNames(), ", "))
	}
	v, err := strconv.ParseFloat(text, 64)
	// Comparația scrisă așa respinge și NaN.
	if err != nil || !(v >= 0 && v <= 1e9) || (p.max > 0 && v > p.max) {
		return fmt.Errorf("valoare greșită pentru %s: %q", name, text)
	}
	*p.value = v
	return nil
}
