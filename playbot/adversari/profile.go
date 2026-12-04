package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"strings"
)

//go:embed profiles/*.json
var builtin embed.FS

// Profile descrie cum joacă un adversar. Fișierele sunt în profiles/.
type Profile struct {
	Description string         `json:"descriere"`
	Auction     AuctionProfile `json:"licitatie"`
	Price       PriceProfile   `json:"pret"`
	Supply      SupplyProfile  `json:"marfa"`
}

type AuctionProfile struct {
	Fraction      float64 `json:"fractiune"`       // din cash, cel mult, pe un avanpost
	MaxStores     int     `json:"maxAvanposturi"`  // câte cumpără
	SecondsBefore float64 `json:"secundeInainte"`  // 0 = oferă imediat; altfel doar pe final
	AllAtOnce     bool    `json:"totDintrOData"`   // oferă direct limita
	WaitRounds    int     `json:"rundeDeAsteptat"` // câte runde de la început ignoră
}

type PriceProfile struct {
	Markup   float64 `json:"adaos"`   // peste costul marfii
	Adaptive bool    `json:"adaptiv"` // urcă la raft gol, coboară la stoc mare
}

type SupplyProfile struct {
	UnitsPerTick int  `json:"unitatiPeTick"` // pentru fiecare avanpost
	Duration     int  `json:"durata"`        // a unui contract, în tick-uri
	Adaptive     bool `json:"adaptiv"`       // ajustează cantitatea după stoc
}

func (p Profile) validate() error {
	switch {
	case p.Auction.Fraction <= 0 || p.Auction.Fraction > 1:
		return fmt.Errorf("fractiune trebuie să fie între 0 și 1")
	case p.Auction.MaxStores < 1:
		return fmt.Errorf("maxAvanposturi trebuie să fie cel puțin 1")
	case p.Price.Markup <= 0:
		return fmt.Errorf("adaos trebuie să fie pozitiv")
	case p.Supply.UnitsPerTick < 1 || p.Supply.Duration < 2:
		return fmt.Errorf("unitatiPeTick >= 1 și durata >= 2")
	}
	return nil
}

// loadProfile caută un profil după nume (din profiles/) sau după calea unui fișier .json.
func loadProfile(name string) (Profile, error) {
	var p Profile
	var raw []byte
	var err error
	if strings.HasSuffix(name, ".json") {
		raw, err = os.ReadFile(name)
	} else {
		raw, err = builtin.ReadFile("profiles/" + name + ".json")
	}
	if err != nil {
		return p, fmt.Errorf("profil %q (există: %s): %w", name, strings.Join(profileNames(), ", "), err)
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields() // o cheie scrisă greșit nu trece neobservată
	if err := decoder.Decode(&p); err != nil {
		return p, fmt.Errorf("profil %q: %w", name, err)
	}
	if err := p.validate(); err != nil {
		return p, fmt.Errorf("profil %q: %w", name, err)
	}
	return p, nil
}

func profileNames() []string {
	files, _ := fs.Glob(builtin, "profiles/*.json")
	names := make([]string, len(files))
	for i, f := range files {
		names[i] = strings.TrimSuffix(strings.TrimPrefix(f, "profiles/"), ".json")
	}
	return names
}
