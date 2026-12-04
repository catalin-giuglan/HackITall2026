// Pregătirea unui meci la scara concursului pe un server local: hartă, echipe,
// joc publicat și pornirea licitației. Folosește API-ul de administrare.
package main

import (
	"archive/zip"
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"
)

const opponentPrefix = "Adversar "

// ourGame recunoaște jocurile create de programul acesta.
var ourGame = regexp.MustCompile(`^Concurs \d+ echipe$`)

// matchConfig este ce alege omul din linia de comandă.
type matchConfig struct {
	teams      int    // cu tot cu echipa noastră
	outposts   int    // avanposturi pe hartă
	myTeam     string // echipa pe care o joacă botul nostru
	ticks      int
	tickMs     int
	roundSec   int
	startMoney int
	reserved   int // echipe lăsate boților porniți separat, pe lângă a noastră
}

type admin struct {
	server, secret string
	http           *http.Client
}

func newAdmin(server, secret string) *admin {
	return &admin{strings.TrimRight(server, "/"), secret, &http.Client{Timeout: 30 * time.Second}}
}

func (a *admin) call(ctx context.Context, method, path, contentType string, body io.Reader, out any) error {
	req, err := http.NewRequestWithContext(ctx, method, a.server+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("X-Admin-Secret", a.secret)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := a.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		text, _ := io.ReadAll(io.LimitReader(resp.Body, 500))
		return fmt.Errorf("%s %s: %s: %s", method, path, resp.Status, text)
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func (a *admin) get(ctx context.Context, path string, out any) error {
	return a.call(ctx, http.MethodGet, path, "", nil, out)
}

func (a *admin) post(ctx context.Context, path string, in, out any) error {
	if in == nil {
		return a.call(ctx, http.MethodPost, path, "", nil, out)
	}
	data, err := json.Marshal(in)
	if err != nil {
		return err
	}
	return a.call(ctx, http.MethodPost, path, "application/json", bytes.NewReader(data), out)
}

type team struct {
	Id     int64  `json:"id"`
	Name   string `json:"name"`
	ApiKey string `json:"apiKey"`
}

// match este un joc publicat, care așteaptă echipele în lobby.
type match struct {
	id        int64
	mine      string
	teamIds   []int64
	opponents []entry
	reserved  []team // cu chei noi, fără adversar
}

// prepare creează tot ce trebuie și publică jocul. Nu atinge un meci în curs.
func (a *admin) prepare(ctx context.Context, cfg matchConfig, profiles []string) (*match, error) {
	var status struct {
		Phase string `json:"phase"`
	}
	if err := a.get(ctx, "/admin/status", &status); err != nil {
		return nil, err
	}
	if status.Phase == "AUCTION" || status.Phase == "PLAYING" {
		return nil, fmt.Errorf("pe server rulează un meci (faza %s); așteptați să se termine sau anulați-l din admin", status.Phase)
	}

	if err := a.cancelAbandoned(ctx); err != nil {
		return nil, err
	}
	mapID, err := a.ensureMap(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("harta: %w", err)
	}
	mine, opponents, err := a.ensureTeams(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("echipele: %w", err)
	}

	m := &match{mine: cfg.myTeam, teamIds: []int64{mine}}
	for i, t := range opponents {
		m.teamIds = append(m.teamIds, t.Id)
		if i < cfg.reserved {
			m.reserved = append(m.reserved, t)
			continue
		}
		i -= cfg.reserved
		m.opponents = append(m.opponents, entry{profiles[i%len(profiles)], t.ApiKey})
	}

	var created struct {
		GameId int64 `json:"gameId"`
	}
	err = a.post(ctx, "/admin/game/init", map[string]any{
		"name":                        fmt.Sprintf("Concurs %d echipe", cfg.teams),
		"tickIntervalMs":              cfg.tickMs,
		"playingTicks":                cfg.ticks,
		"auctionRoundDurationSeconds": cfg.roundSec,
		"startingBalance":             cfg.startMoney,
		"participatingTeamIds":        m.teamIds,
		"mapId":                       mapID,
	}, &created)
	if err != nil {
		return nil, fmt.Errorf("creare joc: %w", err)
	}
	m.id = created.GameId
	if err := a.post(ctx, fmt.Sprintf("/admin/game/%d/publish", m.id), nil, nil); err != nil {
		return nil, fmt.Errorf("publicare: %w", err)
	}
	return m, nil
}

// cancelAbandoned anulează un joc de-al nostru rămas în lobby de la o rulare
// oprită înainte de licitație; altfel serverul nu acceptă altul. Pe ale altcuiva
// nu le atinge.
func (a *admin) cancelAbandoned(ctx context.Context) error {
	var games []struct {
		GameId   int64  `json:"gameId"`
		GameName string `json:"gameName"`
		Status   string `json:"status"`
	}
	if err := a.get(ctx, "/admin/games", &games); err != nil {
		return err
	}
	for _, g := range games {
		if g.Status != "CREATED" || !ourGame.MatchString(g.GameName) {
			continue
		}
		slog.Info("anulez jocul rămas în lobby", "joc", g.GameId, "nume", g.GameName)
		if err := a.post(ctx, fmt.Sprintf("/admin/game/%d/cancel", g.GameId), nil, nil); err != nil {
			return fmt.Errorf("anulare joc %d: %w", g.GameId, err)
		}
	}
	return nil
}

// ensureTeams întoarce id-ul echipei noastre și echipele adverse cu chei noi.
// Serverul arată o cheie o singură dată, deci pe cele existente le resetăm.
func (a *admin) ensureTeams(ctx context.Context, cfg matchConfig) (int64, []team, error) {
	var all []team
	if err := a.get(ctx, "/admin/teams", &all); err != nil {
		return 0, nil, err
	}
	byName := make(map[string]int64, len(all))
	for _, t := range all {
		byName[t.Name] = t.Id
	}
	mine, ok := byName[cfg.myTeam]
	if !ok {
		return 0, nil, fmt.Errorf("nu există echipa %q", cfg.myTeam)
	}

	var opponents []team
	var missing []string
	for i := 1; i < cfg.teams; i++ {
		name := fmt.Sprintf("%s%02d", opponentPrefix, i)
		id, ok := byName[name]
		if !ok {
			missing = append(missing, name)
			continue
		}
		var t team
		if err := a.post(ctx, fmt.Sprintf("/admin/teams/%d/reset-key", id), nil, &t); err != nil {
			return 0, nil, err
		}
		opponents = append(opponents, t)
	}
	if len(missing) > 0 {
		var created []team
		if err := a.post(ctx, "/admin/teams/named-bulk", map[string]any{"names": missing}, &created); err != nil {
			return 0, nil, err
		}
		opponents = append(opponents, created...)
	}
	slices.SortFunc(opponents, func(x, y team) int { return cmp.Compare(x.Name, y.Name) })
	return mine, opponents, nil
}

// ensureMap încarcă harta de test dacă nu există deja.
func (a *admin) ensureMap(ctx context.Context, cfg matchConfig) (int64, error) {
	name := fmt.Sprintf("Concurs %d-%d", cfg.outposts, cfg.teams)
	var maps []struct {
		Id   int64  `json:"id"`
		Name string `json:"name"`
	}
	if err := a.get(ctx, "/admin/maps", &maps); err != nil {
		return 0, err
	}
	for _, m := range maps {
		if m.Name == name {
			return m.Id, nil
		}
	}

	archive, err := buildMap(name, cfg.outposts, cfg.teams)
	if err != nil {
		return 0, err
	}
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreateFormFile("file", "harta.zip")
	if err != nil {
		return 0, err
	}
	if _, err := part.Write(archive); err != nil {
		return 0, err
	}
	if err := form.Close(); err != nil {
		return 0, err
	}
	var uploaded struct {
		MapId int64 `json:"mapId"`
	}
	err = a.call(ctx, http.MethodPost, "/admin/map/upload", form.FormDataContentType(), &body, &uploaded)
	return uploaded.MapId, err
}

type mapStore struct {
	Name          string `json:"name"`
	ShelfCapacity int    `json:"shelfCapacity"`
}

type mapZone struct {
	Name       string   `json:"name"`
	Population int      `json:"population"`
	Stores     []string `json:"stores"`
}

type mapSupplier struct {
	Name            string `json:"name"`
	ProductCategory string `json:"productCategory"`
	QualityTier     string `json:"qualityTier"`
	PricePerUnit    int    `json:"pricePerUnit"`
	CapacityPerTick int    `json:"capacityPerTick"`
}

type world struct {
	stores    []mapStore
	zones     []mapZone
	suppliers []mapSupplier
}

// buildWorld inventează o hartă cu proporțiile hărții locale: cam 4 avanposturi
// pe zonă, unul din cinci în două zone, 335 de locuitori de echipă și 7 foraje
// care acoperă împreună de 1,875 ori populația. Fără geometrie și fără hazard.
func buildWorld(outposts, teams int) world {
	var w world
	for i := range outposts {
		w.stores = append(w.stores, mapStore{fmt.Sprintf("Avanpost %02d", i+1), 310 + 40*(i*7%6)})
	}

	zones := max(1, (outposts*6+10)/20)
	population := 335 * teams
	total := 0
	for z := range zones {
		// între 70% și 130% din medie
		people := population / zones * (70 + 10*(z*5%7)) / 100
		total += people
		w.zones = append(w.zones, mapZone{Name: fmt.Sprintf("Zona %02d", z+1), Population: people})
	}
	for i, s := range w.stores {
		w.zones[i%zones].Stores = append(w.zones[i%zones].Stores, s.Name)
		if zones > 1 && i%5 == 0 {
			other := (i + 1) % zones
			w.zones[other].Stores = append(w.zones[other].Stores, s.Name)
		}
	}

	prices := []int{18, 19, 22, 23, 23, 23, 24}
	sum := 0
	for _, p := range prices {
		sum += p
	}
	for i, p := range prices {
		w.suppliers = append(w.suppliers, mapSupplier{
			Name: fmt.Sprintf("Foraj %d", i+1), ProductCategory: "PRODUCE", QualityTier: "STANDARD",
			PricePerUnit: p, CapacityPerTick: total * 1875 / 1000 * p / sum,
		})
	}
	return w
}

// buildMap împachetează harta în arhiva cerută de server. JSON este YAML valid.
func buildMap(name string, outposts, teams int) ([]byte, error) {
	w := buildWorld(outposts, teams)
	files := []struct {
		name string
		data any
	}{
		{"map.yaml", map[string]string{"name": name, "description": "Hartă de test la scara concursului"}},
		{"stores.yaml", map[string]any{"stores": w.stores}},
		{"zones.yaml", map[string]any{"zones": w.zones}},
		{"suppliers.yaml", map[string]any{"suppliers": w.suppliers}},
	}
	var out bytes.Buffer
	archive := zip.NewWriter(&out)
	for _, f := range files {
		entry, err := archive.Create(f.name)
		if err != nil {
			return nil, err
		}
		if err := json.NewEncoder(entry).Encode(f.data); err != nil {
			return nil, err
		}
	}
	if err := archive.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// startWhenReady pornește licitația după ce toate echipele au fluxul deschis.
func (a *admin) startWhenReady(ctx context.Context, m *match) error {
	last := ""
	for {
		var lobby struct {
			Teams []struct {
				Id        int64  `json:"id"`
				Name      string `json:"name"`
				Connected bool   `json:"connected"`
			} `json:"teams"`
		}
		if err := a.get(ctx, "/admin/lobby", &lobby); err != nil {
			return err
		}
		connected := 0
		var waiting []string
		for _, t := range lobby.Teams {
			switch {
			case !slices.Contains(m.teamIds, t.Id):
			case t.Connected:
				connected++
			default:
				waiting = append(waiting, t.Name)
			}
		}
		if connected == len(m.teamIds) {
			break
		}
		if line := strings.Join(waiting, ", "); line != last {
			last = line
			slog.Info("aștept echipele; porniți botul vostru în alt terminal", "echipa", m.mine, "lipsesc", line)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
	slog.Info("toate echipele sunt conectate, pornește licitația", "echipe", len(m.teamIds), "joc", m.id)
	return a.post(ctx, fmt.Sprintf("/admin/game/%d/start-auction", m.id), nil, nil)
}
