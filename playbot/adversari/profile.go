package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"
)

//go:embed profiles/*.json profiles/puternici/*.json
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
	Quality       bool    `json:"calitate"`        // limita crește cu nota avanpostului
	MinQuality    float64 `json:"calitateMinima"`  // sub nota asta nu oferă, decât în ultima treime

	// Opționale (strategii.go). Gol = comportamentul de mai sus.
	Strategy    string `json:"strategie"` // "allin", "plafon", "valoare", "pereche", "premium" sau "profet"
	SnipeMs     int    `json:"lunetaMs"`  // o singură ofertă cu atâtea ms înainte de final (200–500)
	PreferZones bool   `json:"zoneMari"`  // preferă zonele mari, mai ales pe ale lui
	Monopoly    bool   `json:"monopol"`   // dă mai mult unde sunt puțini rivali

	SecureSecond bool `json:"alDoileaSigur"` // spre final ia al doilea avanpost, oricare ar fi
}

type PriceProfile struct {
	Markup   float64 `json:"adaos"`    // peste costul marfii
	Adaptive bool    `json:"adaptiv"`  // urcă la raft gol, coboară la stoc mare
	Optimal  bool    `json:"optim"`    // preț de profit maxim, calculat din cerere
	Discount float64 `json:"reducere"` // cu cât coboară sub prețul de profit

	Undercut float64 `json:"subcotare"` // înmulțitorul prețului de profit cât își face reputația; 0 = nu
}

type SupplyProfile struct {
	UnitsPerTick int  `json:"unitatiPeTick"` // pentru fiecare avanpost
	Duration     int  `json:"durata"`        // a unui contract, în tick-uri
	Adaptive     bool `json:"adaptiv"`       // ajustează cantitatea după stoc
	FromDemand   bool `json:"dupaCerere"`    // comandă cât crede că vinde

	// Opționale (strategii.go).
	Strategy string `json:"strategie"`      // "comuna", "continua" sau "expert"
	Observed bool   `json:"cererObservata"` // corectează cererea după vânzări
	NoWaste  bool   `json:"faraRisipa"`     // nu cumpără ce n-ar apuca să vândă
}

func (p Profile) validate() error {
	switch {
	case p.Auction.Fraction <= 0 || p.Auction.Fraction > 1:
		return fmt.Errorf("fractiune trebuie să fie între 0 și 1")
	case p.Auction.MaxStores < 1:
		return fmt.Errorf("maxAvanposturi trebuie să fie cel puțin 1")
	case !p.Price.Optimal && p.Price.Markup <= 0:
		return fmt.Errorf("adaos trebuie să fie pozitiv")
	case p.Price.Discount < 0 || p.Price.Discount >= 1:
		return fmt.Errorf("reducere trebuie să fie între 0 și 1")
	case !p.Supply.FromDemand && p.Supply.UnitsPerTick < 1 || p.Supply.Duration < 2:
		return fmt.Errorf("unitatiPeTick >= 1 și durata >= 2")
	case p.Price.Optimal != p.Supply.FromDemand:
		return fmt.Errorf("optim și dupaCerere merg împreună")
	case !slices.Contains([]string{"", "allin", "plafon", "valoare", "pereche", "premium", "profet"}, p.Auction.Strategy):
		return fmt.Errorf("licitatie.strategie este allin, plafon, valoare, pereche, premium sau profet")
	case !slices.Contains([]string{"", "comuna", "continua", "expert"}, p.Supply.Strategy):
		return fmt.Errorf("marfa.strategie este comuna, continua sau expert")
	case p.Auction.SnipeMs != 0 && (p.Auction.Strategy == "" || p.Auction.SnipeMs < 200 || p.Auction.SnipeMs > 500):
		return fmt.Errorf("lunetaMs cere o strategie și este între 200 și 500")
	case p.Supply.Strategy != "" && !p.Supply.FromDemand:
		return fmt.Errorf("marfa.strategie cere optim și dupaCerere")
	case p.Price.Undercut < 0 || p.Price.Undercut > 1 || p.Price.Undercut > 0 && p.Supply.Strategy == "":
		return fmt.Errorf("subcotare este între 0 și 1 și cere marfa.strategie")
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
		if raw, err = builtin.ReadFile("profiles/" + name + ".json"); err != nil {
			raw, err = builtin.ReadFile("profiles/puternici/" + name + ".json")
		}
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

// profileNames sunt profilurile care ocupă implicit locurile dintr-un meci. Cele
// din puternici/ se cer pe nume, ca meciurile obișnuite să rămână la fel.
func profileNames() []string {
	files, _ := fs.Glob(builtin, "profiles/*.json")
	names := make([]string, len(files))
	for i, f := range files {
		names[i] = strings.TrimSuffix(strings.TrimPrefix(f, "profiles/"), ".json")
	}
	return names
}
