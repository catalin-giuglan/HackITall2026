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
var auctionNumbers = map[string]struct {
	value *float64
	max   float64
}{
	"firstFraction":     {&firstFraction, 1},
	"secondFraction":    {&secondFraction, 1},
	"desperateFraction": {&desperateFraction, 1},
	"maxQuality":        {&maxQuality, 0},
	"qualityExponent":   {&qualityExponent, 0},
	"firstMinQuality":   {&firstMinQuality, 0},
	"secondMinQuality":  {&secondMinQuality, 0},
	"openingShare":      {&openingShare, 1},
	"raiseShare":        {&raiseShare, 1},
	"poolSwing":         {&poolSwing, 1},
	"secondMaxBetter":   {&secondMaxBetter, 1},
}

// AuctionParamNames întoarce numele acceptate de SetAuctionParam.
func AuctionParamNames() []string {
	names := []string{"bidWindow"}
	for name := range auctionNumbers {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

// SetAuctionParam schimbă o valoare a licitației dintr-un text "nume=valoare".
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
